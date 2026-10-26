package dto

import "time"

type AdminWatchCountsDto struct {
	UserID           uint   `json:"-"`
	WatchCount       int64  `json:"watch_count"`
	ActiveWatchCount int64  `json:"active_watch_count"`
	SuccessCount     uint64 `json:"success_count"`
	FailCount        uint64 `json:"fail_count"`
}

type AdminDashboardDto struct {
	UsersTotal          int64      `json:"users_total"`
	ActiveSubscriptions int64      `json:"active_subscriptions"`
	WatchesTotal        int64      `json:"watches_total"`
	ActiveWatches       int64      `json:"active_watches"`
	PlansTotal          int64      `json:"plans_total"`
	SuccessCount        uint64     `json:"success_count"`
	FailCount           uint64     `json:"fail_count"`
	TotalChecks         uint64     `json:"total_checks"`
	StatsSince          *time.Time `json:"stats_since"`
}

// IsActive is a pointer so a missing boolean is distinct from false.
type AdminPlanDto struct {
	Code         string `json:"code"`
	Name         string `json:"name"`
	DurationDays int    `json:"duration_days"`
	MaxWatches   int    `json:"max_watches"`
	PriceUZS     *int64 `json:"price_uzs"`
	PriceStars   *int64 `json:"price_stars"`
	IsActive     *bool  `json:"is_active"`
}

type AdminSubscriptionDto struct {
	PlanID uint `json:"plan_id"`
	Days   int  `json:"days"`
}

type AdminUserFilter struct {
	Search            string
	Page              int
	PerPage           int
	SubscriptionsOnly bool
	Status            string
}
