package models

import (
	"ticket-backend/app/dto"

	"github.com/goravel/framework/database/orm"
	"github.com/goravel/framework/support/carbon"
)

type Watch struct {
	orm.Model

	UserID                  uint
	From                    string
	To                      string
	TripDate                *Date               `gorm:"type:date"`
	Filters                 dto.WatchFiltersDTO `gorm:"type:jsonb;serializer:json"`
	IsActive                bool
	LastCheckedAt           *carbon.DateTime
	Revision                uint64
	CheckToken              *string
	CheckExpiresAt          *carbon.DateTime
	NotificationFingerprint string
	LastNotifiedAt          *carbon.DateTime
	NotificationRetryAt     *carbon.DateTime
	LastCheckError          *string
	SuccessCount            uint64
	FailCount               uint64

	User *User `gorm:"foreignKey:UserID"`
}

func (watch Watch) TotalChecks() uint64 {
	return watch.SuccessCount + watch.FailCount
}
