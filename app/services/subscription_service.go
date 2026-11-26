package services

import (
	"context"
	"errors"
	"strings"
	"ticket-backend/app/facades"
	"ticket-backend/app/models"
	"time"

	"github.com/goravel/framework/contracts/database/orm"
	"github.com/goravel/framework/support/carbon"
)

var ErrSubscriptionPlanInactive = errors.New("active paid plan is required")
var ErrSubscriptionMissing = errors.New("user has no paid subscription")

type SubscriptionService struct{}

func NewSubscriptionService() *SubscriptionService { return &SubscriptionService{} }

// Grant starts a new period from now. Extend preserves any unused time.
func (s *SubscriptionService) Grant(ctx context.Context, userID, planID uint, days int) (*models.User, error) {
	return s.change(ctx, userID, planID, days, "grant")
}
func (s *SubscriptionService) Extend(ctx context.Context, userID uint, days int) (*models.User, error) {
	return s.change(ctx, userID, 0, days, "extend")
}
func (s *SubscriptionService) Cancel(ctx context.Context, userID uint) (*models.User, error) {
	return s.change(ctx, userID, 0, 0, "cancel")
}

func (s *SubscriptionService) change(ctx context.Context, userID, planID uint, days int, action string) (*models.User, error) {
	if action == "grant" && planID == 0 {
		return nil, &AdminValidationError{Fields: map[string][]string{"plan_id": {"Select a paid plan."}}}
	}
	if action != "cancel" && (days < 1 || days > 3650) {
		return nil, &AdminValidationError{Fields: map[string][]string{"days": {"Use 1–3650 days."}}}
	}
	var user models.User
	err := facades.Orm().WithContext(ctx).Transaction(func(tx orm.Query) error {
		if err := tx.Where("id", userID).LockForUpdate().First(&user); err != nil {
			return err
		}
		if user.ID == 0 {
			return ErrAdminUserNotFound
		}
		if action != "grant" {
			if user.PlanID == nil {
				return ErrSubscriptionMissing
			}
			planID = *user.PlanID
		}
		var plan models.Plan
		if err := tx.Where("id", planID).LockForUpdate().First(&plan); err != nil {
			return err
		}
		if plan.ID == 0 {
			return ErrPlanNotFound
		}
		if strings.EqualFold(plan.Code, "free") {
			return ErrSubscriptionPlanInactive
		}
		if action != "cancel" && !plan.IsActive {
			return ErrSubscriptionPlanInactive
		}
		// The database stores whole seconds; cancellation must never round into the future.
		now := time.Now().Truncate(time.Second)
		if action == "cancel" {
			// Retain the plan and ended period so the administrator can find/renew it.
			if user.SubscriptionExpiresAt != nil && user.SubscriptionExpiresAt.StdTime().After(now) {
				user.SubscriptionExpiresAt = carbon.NewDateTime(carbon.FromStdTime(now))
			}
		} else {
			base := now
			if action == "extend" && user.SubscriptionExpiresAt != nil && user.SubscriptionExpiresAt.StdTime().After(base) {
				base = user.SubscriptionExpiresAt.StdTime()
			}
			user.PlanID = &plan.ID
			user.SubscriptionExpiresAt = carbon.NewDateTime(carbon.FromStdTime(base.AddDate(0, 0, days)))
		}
		if err := tx.Omit("Plan").Save(&user); err != nil {
			return err
		}
		user.Plan = &plan
		return pauseOverflowWatches(tx, user)
	})
	if err != nil {
		return nil, err
	}
	return &user, nil
}
