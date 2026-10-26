package models

import (
	"github.com/goravel/framework/database/orm"
	"github.com/goravel/framework/support/carbon"
	"strings"
	"time"
)

type User struct {
	orm.Model

	TelegramID            int64
	Username              *string
	DisplayName           string
	IsAdmin               bool
	PlanID                *uint
	SubscriptionExpiresAt *carbon.DateTime

	Plan *Plan `gorm:"foreignKey:PlanID"`
}

// A paid plan is active only while both the plan and subscription are active.
func (user User) HasActiveSubscription() bool {
	return user.PlanID != nil && user.Plan != nil && user.Plan.IsActive && strings.ToLower(user.Plan.Code) != "free" &&
		user.SubscriptionExpiresAt != nil && user.SubscriptionExpiresAt.StdTime().After(time.Now())
}
