package services

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"ticket-backend/app/facades"
	"ticket-backend/app/models"

	"github.com/goravel/framework/support/carbon"
)

func watchTierMatches(user models.User, tier string) bool {
	switch tier {
	case "premium":
		return user.HasActiveSubscription()
	case "free":
		return !user.HasActiveSubscription()
	default:
		return true
	}
}

// CheckActiveWatches pages IDs and uses a bounded pool instead of starting one
// goroutine per watch. Both scheduled tiers share the monitor's concurrency limit.
func (s *WatchMonitorService) CheckActiveWatches(ctx context.Context, options ...CheckOptions) error {
	s.purgeSearchCache()
	option := CheckOptions{Tier: "all"}
	if len(options) > 0 {
		option = options[0]
	}
	if option.Tier != "" && option.Tier != "all" && option.Tier != "premium" && option.Tier != "free" {
		return fmt.Errorf("unknown watch tier %q", option.Tier)
	}
	if option.Tier != "premium" {
		if _, err := facades.Orm().WithContext(ctx).Query().Model(&models.Watch{}).Where("is_active", true).
			Where("trip_date < ?", carbon.Now().ToDateString()).Update(map[string]any{"is_active": false, "check_token": nil, "check_expires_at": nil}); err != nil {
			return err
		}
		if err := reconcileWatchLimits(ctx); err != nil {
			return err
		}
	}
	var lastID uint
	var failures []error
	for {
		watches := make([]models.Watch, 0)
		query := facades.Orm().WithContext(ctx).Query().Select("id").Where("id > ?", lastID).
			Where("is_active", true).Where("trip_date >= ?", carbon.Now().ToDateString()).OrderBy("id").Limit(100)
		premiumSQL := `EXISTS (SELECT 1 FROM users JOIN plans ON plans.id = users.plan_id
   WHERE users.id = watches.user_id AND plans.is_active = true AND LOWER(plans.code) <> 'free'
   AND users.subscription_expires_at > ?)`
		switch option.Tier {
		case "premium":
			query = query.Where(premiumSQL, carbon.NewDateTime(carbon.Now()))
		case "free":
			query = query.Where("NOT "+premiumSQL, carbon.NewDateTime(carbon.Now()))
		}
		if err := query.Find(&watches); err != nil {
			return errors.Join(append(failures, err)...)
		}
		if len(watches) == 0 {
			break
		}
		if err := s.checkWatchesConcurrently(ctx, watches, option); err != nil {
			failures = append(failures, err)
		}
		if ctx.Err() != nil {
			return errors.Join(append(failures, ctx.Err())...)
		}
		lastID = watches[len(watches)-1].ID
	}
	return errors.Join(failures...)
}

func (s *WatchMonitorService) checkWatchesConcurrently(ctx context.Context, watches []models.Watch, option CheckOptions) error {
	jobs := make(chan uint)
	var wg sync.WaitGroup
	var mu sync.Mutex
	var firstError error
	failed := 0
	for i := 0; i < min(s.workers, len(watches)); i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for id := range jobs {
				if ctx.Err() != nil {
					return
				}
				if err := s.CheckWatch(ctx, id, option); err != nil {
					if errors.Is(context.Cause(ctx), ErrMonitoringPaused) {
						return
					}
					facades.Log().WithContext(ctx).Errorf("watch check failed: watch_id=%d error=%v", id, err)
					mu.Lock()
					failed++
					if firstError == nil {
						firstError = err
					}
					mu.Unlock()
				}
			}
		}()
	}
sendLoop:
	for _, watch := range watches {
		select {
		case <-ctx.Done():
			break sendLoop
		case jobs <- watch.ID:
		}
	}
	close(jobs)
	wg.Wait()
	if failed > 0 {
		return fmt.Errorf("%d watch checks failed: %w", failed, firstError)
	}
	return ctx.Err()
}
