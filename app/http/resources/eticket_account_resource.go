package resources

import (
	"ticket-backend/app/models"
	"time"
)

type EticketAccountResource struct {
	Connected        bool       `json:"connected"`
	CanConnect       bool       `json:"can_connect"`
	Status           string     `json:"status"`
	LoginHint        *string    `json:"login_hint"`
	TokenExpiresAt   *time.Time `json:"token_expires_at"`
	RefreshExpiresAt *time.Time `json:"refresh_expires_at"`
}

func NewEticketAccountResource(account *models.EticketAccount) *EticketAccountResource {
	response := &EticketAccountResource{Status: "not_connected", CanConnect: true}
	if account == nil {
		return response
	}
	response.Status = "expired"
	response.LoginHint = &account.LoginHint
	if account.TokenExpiresAt != nil {
		expiry := account.TokenExpiresAt.StdTime().UTC()
		response.TokenExpiresAt = &expiry
		response.Connected = expiry.After(time.Now().Add(30 * time.Second))
		if response.Connected {
			response.Status = "connected"
		}
	}
	if account.RefreshExpiresAt != nil {
		expiry := account.RefreshExpiresAt.StdTime().UTC()
		response.RefreshExpiresAt = &expiry
	}
	return response
}
