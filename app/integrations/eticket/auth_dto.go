package eticket

import "time"

type LoginDto struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginResponseDto struct {
	Token        string `json:"token"`
	RefreshToken string `json:"refreshToken"`
	UserID       string `json:"userId"`
}

// SessionDto stays on the backend. Neither tokens nor passwords are resources.
type SessionDto struct {
	OwnerID          uint      `json:"owner_id"`
	UserID           string    `json:"user_id"`
	Token            string    `json:"token"`
	RefreshToken     string    `json:"refresh_token"`
	TokenExpiresAt   time.Time `json:"token_expires_at"`
	RefreshExpiresAt time.Time `json:"refresh_expires_at"`
}

func (LoginDto) String() string         { return "[redacted E-ticket credentials]" }
func (LoginResponseDto) String() string { return "[redacted E-ticket login response]" }
func (SessionDto) String() string       { return "[redacted E-ticket session]" }
