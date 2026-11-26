package eticket

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"ticket-backend/app/facades"
	"time"
)

var (
	ErrInvalidCredentials = errors.New("eticket credentials were rejected")
	ErrLoginRejected      = errors.New("eticket login was forbidden")
	ErrLoginRateLimited   = errors.New("eticket login rate limit reached")
	ErrLoginUnavailable   = errors.New("eticket login is unavailable")
	ErrLoginTimeout       = errors.New("eticket login timed out")
	ErrInvalidLoginResult = errors.New("eticket login response is invalid")
)

type AuthClient struct {
	baseURL string
	timeout time.Duration
}

func NewAuthClient() *AuthClient {
	config := facades.Config()
	return &AuthClient{
		baseURL: strings.TrimRight(config.GetString("eticket.auth_base_url"), "/"),
		timeout: time.Duration(min(30, max(1, config.GetInt("eticket.timeout", 10)))) * time.Second,
	}
}

func (c *AuthClient) Login(ctx context.Context, input LoginDto) (*SessionDto, error) {
	base, err := url.Parse(c.baseURL)
	if err != nil || base.Host == "" || base.User != nil || base.RawQuery != "" || base.Fragment != "" ||
		(base.Scheme != "https" && !(facades.Config().GetString("app.env") == "local" &&
			base.Scheme == "http" && (base.Hostname() == "127.0.0.1" || base.Hostname() == "localhost"))) {
		return nil, ErrLoginUnavailable
	}
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	client := &http.Client{
		Timeout:       c.timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	payload, err := json.Marshal(input)
	if err != nil {
		return nil, ErrLoginUnavailable
	}
	defer clear(payload)
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/auth/login", bytes.NewReader(payload))
	if err != nil {
		return nil, ErrLoginUnavailable
	}
	request.Header.Set("Accept", "application/json")
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept-Language", "uz")
	request.Header.Set("device-type", "BROWSER")
	response, err := client.Do(request)
	if err != nil {
		return nil, loginTransportError(ctx, err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		// Do not log or forward bodies: upstream errors may echo the submitted data.
		return nil, loginStatusError(response.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, (128<<10)+1))
	if err != nil {
		return nil, loginTransportError(ctx, err)
	}
	if len(body) > 128<<10 {
		return nil, ErrInvalidLoginResult
	}
	defer clear(body)
	var result LoginResponseDto
	if json.Unmarshal(body, &result) != nil || result.UserID == "" || len(result.UserID) > 100 {
		return nil, ErrInvalidLoginResult
	}
	accessExpiry, err := tokenExpiry(result.Token, result.UserID, "access")
	if err != nil {
		return nil, err
	}
	refreshExpiry, err := tokenExpiry(result.RefreshToken, result.UserID, "refresh")
	if err != nil || !refreshExpiry.After(accessExpiry) {
		return nil, ErrInvalidLoginResult
	}
	return &SessionDto{UserID: result.UserID, Token: result.Token, RefreshToken: result.RefreshToken,
		TokenExpiresAt: accessExpiry, RefreshExpiresAt: refreshExpiry}, nil
}

// Claims here are expiry hints from a response received directly from E-ticket.
// This does not verify a JWT signature or accept customer-supplied tokens as login.
func tokenExpiry(token, userID, kind string) (time.Time, error) {
	parts := strings.Split(token, ".")
	if len(token) > 32<<10 || len(parts) != 3 || parts[0] == "" || parts[2] == "" {
		return time.Time{}, ErrInvalidLoginResult
	}
	body, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return time.Time{}, ErrInvalidLoginResult
	}
	var claims struct {
		ID   string `json:"id"`
		Type string `json:"typ"`
		Exp  int64  `json:"exp"`
	}
	if json.Unmarshal(body, &claims) != nil || claims.ID != userID || claims.Type != kind || claims.Exp <= 0 {
		return time.Time{}, ErrInvalidLoginResult
	}
	expiresAt := time.Unix(claims.Exp, 0).UTC()
	if !expiresAt.After(time.Now()) || expiresAt.Year() > 9999 {
		return time.Time{}, ErrInvalidLoginResult
	}
	return expiresAt, nil
}

func loginTransportError(ctx context.Context, err error) error {
	if errors.Is(ctx.Err(), context.DeadlineExceeded) || errors.Is(err, context.DeadlineExceeded) {
		return ErrLoginTimeout
	}
	if errors.Is(ctx.Err(), context.Canceled) {
		return context.Canceled
	}
	return ErrLoginUnavailable
}

func loginStatusError(status int) error {
	switch status {
	case http.StatusUnauthorized:
		return ErrInvalidCredentials
	case http.StatusBadRequest, http.StatusForbidden, http.StatusUnprocessableEntity:
		return ErrLoginRejected
	case http.StatusTooManyRequests:
		return ErrLoginRateLimited
	default:
		return ErrLoginUnavailable
	}
}
