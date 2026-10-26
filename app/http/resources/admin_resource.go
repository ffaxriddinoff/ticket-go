package resources

import (
	"github.com/goravel/framework/support/carbon"
	"ticket-backend/app/dto"
	"ticket-backend/app/models"
	"time"
)

type AdminPlanResource struct {
	ID           uint   `json:"id"`
	Code         string `json:"code"`
	Name         string `json:"name"`
	DurationDays int    `json:"duration_days"`
	MaxWatches   int    `json:"max_watches"`
	PriceUZS     *int64 `json:"price_uzs"`
	PriceStars   *int64 `json:"price_stars"`
	IsActive     bool   `json:"is_active"`
}

func NewAdminPlanResource(plan models.Plan) AdminPlanResource {
	return AdminPlanResource{ID: plan.ID, Code: plan.Code, Name: plan.Name, DurationDays: plan.DurationDays,
		MaxWatches: plan.MaxWatches, PriceUZS: plan.PriceUZS, PriceStars: plan.PriceStars, IsActive: plan.IsActive}
}

type AdminUserResource struct {
	ID                    uint               `json:"id"`
	TelegramID            int64              `json:"telegram_id"`
	Username              string             `json:"username"`
	DisplayName           string             `json:"display_name"`
	IsAdmin               bool               `json:"is_admin"`
	Plan                  *AdminPlanResource `json:"plan"`
	SubscriptionExpiresAt *time.Time         `json:"subscription_expires_at"`
	HasActiveSubscription bool               `json:"has_active_subscription"`
	CreatedAt             *time.Time         `json:"created_at"`
	dto.AdminWatchCountsDto
}

func NewAdminUserResource(user models.User, counts dto.AdminWatchCountsDto) AdminUserResource {
	result := AdminUserResource{ID: user.ID, TelegramID: user.TelegramID, DisplayName: user.DisplayName,
		IsAdmin: user.IsAdmin, HasActiveSubscription: user.HasActiveSubscription(), AdminWatchCountsDto: counts}
	if user.Username != nil {
		result.Username = *user.Username
	}
	if user.Plan != nil {
		plan := NewAdminPlanResource(*user.Plan)
		result.Plan = &plan
	}
	result.SubscriptionExpiresAt = adminTime(user.SubscriptionExpiresAt)
	result.CreatedAt = adminTime(user.CreatedAt)
	return result
}

func adminTime(value *carbon.DateTime) *time.Time {
	if value == nil {
		return nil
	}
	result := value.StdTime().UTC()
	return &result
}
