package services

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"runtime/debug"
	"strings"
	"sync"
	"ticket-backend/app/dto"
	"ticket-backend/app/facades"
	"ticket-backend/app/integrations/eticket"
	"ticket-backend/app/integrations/telegram"
	"ticket-backend/app/models"
	"time"

	"github.com/goravel/framework/contracts/database/orm"
	"github.com/goravel/framework/support/carbon"
	"golang.org/x/sync/singleflight"
)

type CheckOptions struct {
	Tier   string
	Notify bool
}
type cachedTrains struct {
	trains  []eticket.Train
	expires time.Time
}

type WatchMonitorService struct {
	trainService *TrainService
	matchService *MatchService
	telegram     *telegram.Client
	slots        chan struct{}
	workers      int
	checkTimeout time.Duration
	cacheMu      sync.Mutex
	cache        map[string]cachedTrains
	searches     singleflight.Group
}

func NewWatchMonitorService() *WatchMonitorService {
	workers := min(32, max(1, facades.Config().GetInt("watch_monitor.workers", 4)))
	timeout := time.Duration(min(120, max(15, facades.Config().GetInt("watch_monitor.check_timeout", 45)))) * time.Second
	return &WatchMonitorService{
		trainService: NewTrainService(),
		matchService: NewMatchService(),
		telegram:     telegram.NewClient(),
		slots:        make(chan struct{}, workers),
		workers:      workers,
		checkTimeout: timeout,
		cache:        make(map[string]cachedTrains),
	}
}

func (s *WatchMonitorService) CheckWatch(ctx context.Context, watchID uint, options ...CheckOptions) (err error) {
	option := CheckOptions{}
	if len(options) > 0 {
		option = options[0]
	}
	select {
	case s.slots <- struct{}{}:
	case <-ctx.Done():
		return ctx.Err()
	}
	defer func() { <-s.slots }()
	ctx, cancel := context.WithTimeout(ctx, s.checkTimeout)
	defer cancel()
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("watch %d: panic: %v", watchID, recovered)
			facades.Log().WithContext(ctx).Errorf("watch panic: watch_id=%d stack=%s", watchID, debug.Stack())
		}
	}()
	return s.checkWatch(ctx, watchID, option)
}

func (s *WatchMonitorService) checkWatch(ctx context.Context, watchID uint, option CheckOptions) (checkErr error) {
	tokenBytes := make([]byte, 16)
	if _, err := rand.Read(tokenBytes); err != nil {
		return err
	}
	token := hex.EncodeToString(tokenBytes)
	now := carbon.NewDateTime(carbon.Now())
	result, err := facades.Orm().WithContext(ctx).Query().Model(&models.Watch{}).
		Where("id", watchID).Where("is_active", true).Where("trip_date >= ?", carbon.Now().ToDateString()).
		Where("(check_expires_at IS NULL OR check_expires_at < ?)", now).
		Update(map[string]any{"check_token": token, "check_expires_at": time.Now().Add(s.checkTimeout + 15*time.Second)})
	if err != nil {
		return fmt.Errorf("watch %d: claim: %w", watchID, err)
	}
	if result.RowsAffected == 0 {
		return nil
	}
	var watch models.Watch
	attempted, recorded := false, false
	defer func() {
		if recovered := recover(); recovered != nil {
			checkErr = fmt.Errorf("watch %d: panic: %v", watchID, recovered)
			facades.Log().WithContext(ctx).Errorf("watch panic: watch_id=%d stack=%s", watchID, debug.Stack())
		}
		if recorded {
			return
		}
		if errors.Is(context.Cause(ctx), ErrMonitoringPaused) {
			// An administrative pause is not a failed check and must not change
			// last_checked_at, counters, or the user's last_check_error.
			checkErr = nil
			attempted = false
		}
		// Cleanup must still run if the request timed out. The token prevents an old
		// worker from releasing a newer worker's lease after a restart/edit.
		cleanup, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if attempted && checkErr != nil && !errors.Is(checkErr, context.Canceled) {
			if err := s.recordFailedCheck(cleanup, watch, token, option, checkErr); err != nil {
				facades.Log().Errorf("watch statistics failed: watch_id=%d error=%v", watchID, err)
				checkErr = errors.Join(checkErr, err)
			}
		}
		values := map[string]any{"check_token": nil, "check_expires_at": nil}
		if checkErr != nil {
			message := string([]rune(checkErr.Error())[:min(500, len([]rune(checkErr.Error())))])
			values["last_check_error"] = message
		}
		if _, err := facades.Orm().WithContext(cleanup).Query().Model(&models.Watch{}).
			Where("id", watchID).Where("check_token", token).Update(values); err != nil {
			facades.Log().Errorf("watch lease cleanup failed: watch_id=%d error=%v", watchID, err)
		}
	}()
	if err := facades.Orm().WithContext(ctx).Query().With("User.Plan").Where("id", watchID).Where("check_token", token).First(&watch); err != nil {
		return err
	}
	if watch.ID == 0 || watch.TripDate == nil || !watch.IsActive || watch.User == nil {
		return nil
	}
	if !watchTierMatches(*watch.User, option.Tier) {
		return nil
	}
	attempted = true
	trains, err := s.searchTrains(ctx, watch)
	if err != nil {
		return fmt.Errorf("watch %d: search: %w", watchID, err)
	}
	selected := s.matchService.Filter(trains, watch.Filters)
	selected = upcomingTrains(selected)
	fingerprint := availabilityFingerprint(selected)
	seats := 0
	for _, train := range selected {
		for _, car := range train.Cars {
			seats += car.FreeSeats
		}
	}
	facades.Log().WithContext(ctx).Infof("watch checked: watch_id=%d total=%d matched=%d seats=%d notify=%t", watchID, len(trains), len(selected), seats, option.Notify)
	if option.Notify && fingerprint != "" && fingerprint != watch.NotificationFingerprint &&
		(watch.NotificationRetryAt == nil || !watch.NotificationRetryAt.StdTime().After(time.Now())) {
		if err := s.telegram.WaitForTurn(ctx, watch.User.TelegramID); err != nil {
			return err
		}
	}
	recorded, checkErr = s.finishCheck(ctx, watch, token, selected, option)
	return checkErr
}

func (s *WatchMonitorService) finishCheck(ctx context.Context, snapshot models.Watch, token string, trains []eticket.Train, option CheckOptions) (bool, error) {
	var sendErr error
	recorded := false
	err := facades.Orm().WithContext(ctx).Transaction(func(tx orm.Query) error {
		var current models.Watch
		if err := tx.Where("id", snapshot.ID).LockForUpdate().First(&current); err != nil {
			return err
		}
		if !canFinishWatchCheck(current, snapshot, token) {
			return nil
		}
		var user models.User
		if err := tx.With("Plan").Where("id", current.UserID).First(&user); err != nil {
			return err
		}
		if user.ID == 0 || !watchTierMatches(user, option.Tier) {
			return nil
		}
		// The departure may have passed while waiting for the Telegram rate limiter.
		trains = upcomingTrains(trains)
		fingerprint := availabilityFingerprint(trains)
		// Releasing the token in the same transaction as the counters also keeps
		// the failure cleanup from counting again if a commit response is lost.
		values := map[string]any{
			"last_checked_at": carbon.NewDateTime(carbon.Now()),
			"check_token":     nil, "check_expires_at": nil,
		}
		if current.NotificationRetryAt == nil {
			values["last_check_error"] = nil
		}
		if option.Notify {
			if fingerprint == "" {
				values["notification_fingerprint"] = ""
				values["notification_retry_at"] = nil
				values["last_check_error"] = nil
			}
			if fingerprint != "" && fingerprint != current.NotificationFingerprint &&
				(current.NotificationRetryAt == nil || !current.NotificationRetryAt.StdTime().After(time.Now())) {
				// Pause/edit/delete serialize against this short final section. E-ticket
				// requests and rate-limit waits happen outside the row lock.
				sendErr = s.telegram.SendMessage(ctx, user.TelegramID, watchNotification(current, trains))
				if sendErr == nil {
					values["notification_fingerprint"] = fingerprint
					values["last_notified_at"] = carbon.NewDateTime(carbon.Now())
					values["notification_retry_at"] = nil
					values["last_check_error"] = nil
					facades.Log().WithContext(ctx).Infof("watch notification sent: watch_id=%d matched=%d", current.ID, len(trains))
				} else {
					delay := 60 * time.Second
					var apiError *telegram.APIError
					if errors.As(sendErr, &apiError) {
						delay = time.Duration(max(60, apiError.RetryAfter)) * time.Second
						if apiError.Code == 400 || apiError.Code == 403 {
							delay = time.Hour
						}
					}
					values["notification_retry_at"] = time.Now().Add(delay)
					values["last_check_error"] = sendErr.Error()
				}
			}
		}
		if _, err := tx.Model(&models.Watch{}).Where("id", current.ID).Update(values); err != nil {
			return err
		}
		if err := incrementWatchCheckStats(tx, current.ID, sendErr == nil); err != nil {
			return err
		}
		recorded = true
		return nil
	})
	// A Telegram error is already counted inside the committed transaction; the
	// deferred failure handler must not count it a second time.
	return recorded && err == nil, errors.Join(err, sendErr)
}

func canFinishWatchCheck(current, snapshot models.Watch, token string) bool {
	return current.ID != 0 && current.IsActive && current.Revision == snapshot.Revision &&
		current.CheckToken != nil && *current.CheckToken == token && current.TripDate != nil &&
		current.TripDate.ToDateString() >= carbon.Now().ToDateString() && current.CheckExpiresAt != nil &&
		current.CheckExpiresAt.StdTime().After(time.Now())
}

// Search errors, timeouts and panics arrive here with a fresh context, because
// the original check context may have expired. Stale/paused/deleted checks skip
// both counters, just as they skip notifications.
func (s *WatchMonitorService) recordFailedCheck(ctx context.Context, snapshot models.Watch, token string, option CheckOptions, checkErr error) error {
	return facades.Orm().WithContext(ctx).Transaction(func(tx orm.Query) error {
		var current models.Watch
		if err := tx.Where("id", snapshot.ID).LockForUpdate().First(&current); err != nil {
			return err
		}
		if !canFinishWatchCheck(current, snapshot, token) {
			return nil
		}
		var user models.User
		if err := tx.With("Plan").Where("id", current.UserID).First(&user); err != nil {
			return err
		}
		if user.ID == 0 || !watchTierMatches(user, option.Tier) {
			return nil
		}
		message := []rune(checkErr.Error())
		if _, err := tx.Model(&models.Watch{}).Where("id", current.ID).Update(map[string]any{
			"check_token": nil, "check_expires_at": nil,
			"last_check_error": string(message[:min(500, len(message))]),
		}); err != nil {
			return err
		}
		return incrementWatchCheckStats(tx, current.ID, false)
	})
}

// A two-second cache coalesces identical searches within a batch, and expires
// before the next five-second premium tick. Errors are never cached.
func (s *WatchMonitorService) searchTrains(ctx context.Context, watch models.Watch) ([]eticket.Train, error) {
	key := strings.Join([]string{watch.From, watch.To, watch.TripDate.ToDateString()}, "|")
	cached := func() ([]eticket.Train, bool) {
		s.cacheMu.Lock()
		defer s.cacheMu.Unlock()
		entry, ok := s.cache[key]
		return entry.trains, ok && entry.expires.After(time.Now())
	}
	if trains, ok := cached(); ok {
		return trains, nil
	}
	result := s.searches.DoChan(key, func() (value any, searchErr error) {
		// DoChan runs the search in its own goroutine, outside CheckWatch's recover.
		defer func() {
			if recovered := recover(); recovered != nil {
				searchErr = fmt.Errorf("train search panic: %v", recovered)
				facades.Log().WithContext(ctx).Errorf("train search panic: stack=%s", debug.Stack())
			}
		}()
		if trains, ok := cached(); ok {
			return trains, nil
		}
		trains, err := s.trainService.Search(ctx, dto.SearchTrainsDTO{From: watch.From, To: watch.To, TripDate: watch.TripDate.ToDateString(), Lang: "uz"})
		if err != nil {
			return nil, err
		}
		s.cacheMu.Lock()
		for key, entry := range s.cache {
			if entry.expires.Before(time.Now()) {
				delete(s.cache, key)
			}
		}
		if len(s.cache) >= 64 {
			clear(s.cache)
		}
		s.cache[key] = cachedTrains{trains: trains, expires: time.Now().Add(2 * time.Second)}
		s.cacheMu.Unlock()
		return trains, nil
	})
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case result := <-result:
		if result.Err != nil {
			return nil, result.Err
		}
		return result.Val.([]eticket.Train), nil
	}
}

func (s *WatchMonitorService) purgeSearchCache() {
	s.cacheMu.Lock()
	defer s.cacheMu.Unlock()
	for key, entry := range s.cache {
		if entry.expires.Before(time.Now()) {
			delete(s.cache, key)
		}
	}
}

func upcomingTrains(trains []eticket.Train) []eticket.Train {
	result := make([]eticket.Train, 0, len(trains))
	for _, train := range trains {
		// E-ticket uses Uzbekistan local time even when the UI language is changed.
		departure := carbon.ParseByFormat(train.DepartureDate, "d.m.Y H:i", "Asia/Tashkent")
		if departure.IsValid() && departure.StdTime().After(time.Now()) {
			result = append(result, train)
		}
	}
	return result
}
