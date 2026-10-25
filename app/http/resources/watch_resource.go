package resources

import (
	"ticket-backend/app/dto"
	"ticket-backend/app/models"
	"time"
)

type WatchResource struct {
	ID             uint                `json:"id"`
	UserID         uint                `json:"user_id"`
	From           string              `json:"from"`
	To             string              `json:"to"`
	TripDate       string              `json:"trip_date"`
	Filters        dto.WatchFiltersDTO `json:"filters"`
	IsActive       bool                `json:"is_active"`
	LastCheckedAt  *time.Time          `json:"last_checked_at"`
	LastNotifiedAt *time.Time          `json:"last_notified_at"`
	LastCheckError *string             `json:"last_check_error"`
	SuccessCount   uint64              `json:"success_count"`
	FailCount      uint64              `json:"fail_count"`
	TotalChecks    uint64              `json:"total_checks"`
	CreatedAt      time.Time           `json:"created_at"`
	UpdatedAt      time.Time           `json:"updated_at"`
}

func NewWatchResource(watch models.Watch) *WatchResource {
	response := &WatchResource{
		ID:             watch.ID,
		UserID:         watch.UserID,
		From:           watch.From,
		To:             watch.To,
		Filters:        watch.Filters,
		IsActive:       watch.IsActive,
		LastCheckError: watch.LastCheckError,
		SuccessCount:   watch.SuccessCount,
		FailCount:      watch.FailCount,
		TotalChecks:    watch.TotalChecks(),
	}

	if watch.LastCheckedAt != nil {
		value := watch.LastCheckedAt.StdTime().UTC()
		response.LastCheckedAt = &value
	}
	if watch.LastNotifiedAt != nil {
		value := watch.LastNotifiedAt.StdTime().UTC()
		response.LastNotifiedAt = &value
	}

	if watch.TripDate != nil {
		response.TripDate = watch.TripDate.ToDateString()
	}

	if watch.CreatedAt != nil {
		response.CreatedAt = watch.CreatedAt.StdTime().UTC()
	}

	if watch.UpdatedAt != nil {
		response.UpdatedAt = watch.UpdatedAt.StdTime().UTC()
	}

	return response
}

func NewWatchCollection(watches []models.Watch) []*WatchResource {
	response := make([]*WatchResource, len(watches))

	for i := range watches {
		response[i] = NewWatchResource(watches[i])
	}

	return response
}
