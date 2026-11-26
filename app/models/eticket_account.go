package models

import (
	"github.com/goravel/framework/database/orm"
	"github.com/goravel/framework/support/carbon"
)

type EticketAccount struct {
	orm.Model
	UserID           uint
	LoginHint        string
	EncryptedSession string `json:"-"`
	TokenExpiresAt   *carbon.DateTime
	RefreshExpiresAt *carbon.DateTime
}
