package services

import (
	"context"
	"errors"
	"slices"
	"strings"
	"ticket-backend/app/dto"
	"ticket-backend/app/facades"
	"ticket-backend/app/models"

	"github.com/goravel/framework/contracts/database/orm"
	"github.com/goravel/framework/support/carbon"
)

var ErrWatchNotFound = errors.New("watch not found")
var ErrInvalidTripDate = errors.New("invalid trip date")
var ErrInvalidWatchFilters = errors.New("invalid watch filters")

type WatchService struct{}

func NewWatchService() *WatchService { return &WatchService{} }

func (s *WatchService) Create(ctx context.Context, userID uint, input dto.CreateWatchDTO) (*models.Watch, error) {
	if err := s.validateInput(&input); err != nil {
		return nil, err
	}
	watch := models.Watch{UserID: userID, From: input.From, To: input.To,
		TripDate: models.NewDate(carbon.ParseByFormat(input.TripDate, "Y-m-d")),
		Filters:  input.Filters, IsActive: true, Revision: 1}
	if err := facades.Orm().WithContext(ctx).Transaction(func(tx orm.Query) error {
		user, err := lockWatchOwner(tx, userID)
		if err != nil {
			return err
		}
		if err := ensureWatchSlot(tx, user); err != nil {
			return err
		}
		return tx.Create(&watch)
	}); err != nil {
		return nil, err
	}
	return &watch, nil
}

func (s *WatchService) List(ctx context.Context, userID uint) ([]models.Watch, error) {
	watches := make([]models.Watch, 0)
	err := facades.Orm().WithContext(ctx).Query().Where("user_id", userID).OrderByDesc("id").Find(&watches)
	return watches, err
}

func (s *WatchService) Find(ctx context.Context, userID, watchID uint) (*models.Watch, error) {
	var watch models.Watch
	err := facades.Orm().WithContext(ctx).Query().Where("user_id", userID).Where("id", watchID).First(&watch)
	if err != nil {
		return nil, err
	}
	if watch.ID == 0 {
		return nil, ErrWatchNotFound
	}
	return &watch, nil
}

// Update replaces editable settings and preserves the active/paused state.
func (s *WatchService) Update(ctx context.Context, userID, watchID uint, input dto.CreateWatchDTO) (*models.Watch, error) {
	if err := s.validateInput(&input); err != nil {
		return nil, err
	}
	return s.mutate(ctx, userID, watchID, func(watch *models.Watch) error {
		watch.From, watch.To = input.From, input.To
		watch.TripDate = models.NewDate(carbon.ParseByFormat(input.TripDate, "Y-m-d"))
		watch.Filters = input.Filters
		watch.NotificationFingerprint = ""
		watch.NotificationRetryAt = nil
		watch.LastCheckError = nil
		return nil
	})
}

func (s *WatchService) Delete(ctx context.Context, userID, watchID uint) error {
	return facades.Orm().WithContext(ctx).Transaction(func(tx orm.Query) error {
		if _, err := lockWatchOwner(tx, userID); err != nil {
			return err
		}
		result, err := tx.Where("user_id", userID).Where("id", watchID).Delete(&models.Watch{})
		if err != nil {
			return err
		}
		if result.RowsAffected == 0 {
			return ErrWatchNotFound
		}
		return nil
	})
}

func (s *WatchService) Pause(ctx context.Context, userID, watchID uint) error {
	_, err := s.mutate(ctx, userID, watchID, func(watch *models.Watch) error { watch.IsActive = false; return nil })
	return err
}

func (s *WatchService) Resume(ctx context.Context, userID, watchID uint) error {
	_, err := s.mutate(ctx, userID, watchID, func(watch *models.Watch) error {
		if watch.TripDate == nil || watch.TripDate.ToDateString() < carbon.Now().ToDateString() {
			return ErrInvalidTripDate
		}
		if !watch.IsActive {
			watch.NotificationFingerprint = ""
			watch.NotificationRetryAt = nil
		}
		watch.IsActive = true
		return nil
	})
	return err
}

func (s *WatchService) mutate(ctx context.Context, userID, watchID uint, change func(*models.Watch) error) (*models.Watch, error) {
	var watch models.Watch
	err := facades.Orm().WithContext(ctx).Transaction(func(tx orm.Query) error {
		user, err := lockWatchOwner(tx, userID)
		if err != nil {
			return err
		}
		if err := tx.Where("user_id", userID).Where("id", watchID).LockForUpdate().First(&watch); err != nil {
			return err
		}
		if watch.ID == 0 {
			return ErrWatchNotFound
		}
		wasActive := consumesWatchSlot(watch)
		if err := change(&watch); err != nil {
			return err
		}
		if !wasActive && consumesWatchSlot(watch) {
			if err := ensureWatchSlot(tx, user); err != nil {
				return err
			}
		}
		watch.Revision++
		watch.CheckToken = nil
		watch.CheckExpiresAt = nil
		return tx.Omit("User").Save(&watch)
	})
	if err != nil {
		return nil, err
	}
	return &watch, nil
}

func (s *WatchService) validateInput(input *dto.CreateWatchDTO) error {
	input.From = strings.TrimSpace(input.From)
	input.To = strings.TrimSpace(input.To)
	input.TripDate = strings.TrimSpace(input.TripDate)
	if input.From == input.To || !stationCodeExists(input.From) || !stationCodeExists(input.To) {
		return ErrInvalidTrainRoute
	}
	date := carbon.ParseByFormat(input.TripDate, "Y-m-d")
	if !date.IsValid() || date.ToDateString() != input.TripDate || date.Lt(carbon.Now().StartOfDay()) {
		return ErrInvalidTripDate
	}
	if input.Filters.Position == "" {
		input.Filters.Position = dto.PositionAll
	}
	if input.Filters.Zone == "" {
		input.Filters.Zone = dto.ZoneAll
	}
	if !slices.Contains([]dto.Position{dto.PositionAll, dto.PositionLower, dto.PositionUpper}, input.Filters.Position) ||
		!slices.Contains([]dto.Zone{dto.ZoneAll, dto.ZoneNoSide}, input.Filters.Zone) {
		return ErrInvalidWatchFilters
	}
	// Only the two wagon types currently offered by the form are accepted for new settings.
	for _, kind := range input.Filters.WagonTypes {
		if kind != dto.WagonTypePlatzkart && kind != dto.WagonTypeCoupe {
			return ErrInvalidWatchFilters
		}
	}
	for _, class := range input.Filters.Classes {
		if !slices.Contains([]string{"economy", "business", "vip"}, class) {
			return ErrInvalidWatchFilters
		}
	}
	for _, number := range input.Filters.Trains {
		if strings.TrimSpace(number) == "" {
			return ErrInvalidWatchFilters
		}
	}
	if input.Filters.Trains == nil {
		input.Filters.Trains = []string{}
	}
	if input.Filters.Classes == nil {
		input.Filters.Classes = []string{}
	}
	if input.Filters.WagonTypes == nil {
		input.Filters.WagonTypes = []dto.WagonType{}
	}
	return nil
}
