package controllers

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/mail"
	"regexp"
	"strings"
	"ticket-backend/app/facades"
	"ticket-backend/app/http/middleware"
	"ticket-backend/app/http/resources"
	"ticket-backend/app/integrations/eticket"
	"ticket-backend/app/models"
	"ticket-backend/app/services"

	"github.com/goravel/framework/contracts/http"
)

type EticketAccountController struct {
	userService    *services.UserService
	accountService *services.EticketAccountService
}

func NewEticketAccountController() *EticketAccountController {
	return &EticketAccountController{
		userService:    services.NewUserService(),
		accountService: services.NewEticketAccountService(),
	}
}

func (c *EticketAccountController) Show(ctx http.Context) http.Response {
	user, response := c.owner(ctx)
	if response != nil {
		return response
	}
	account, err := c.accountService.Find(ctx.Context(), user.ID)
	if err != nil {
		return c.failure(ctx, err)
	}
	return ctx.Response().Json(http.StatusOK, http.Json{"data": resources.NewEticketAccountResource(account)})
}

func (c *EticketAccountController) Store(ctx http.Context) http.Response {
	user, response := c.owner(ctx)
	if response != nil {
		return response
	}
	input, response := eticketLoginInput(ctx)
	if response != nil {
		return response
	}
	account, err := c.accountService.Connect(ctx.Context(), user.ID, input)
	if err != nil {
		return c.failure(ctx, err)
	}
	return ctx.Response().Json(http.StatusOK, http.Json{"data": resources.NewEticketAccountResource(account)})
}

func (c *EticketAccountController) Destroy(ctx http.Context) http.Response {
	user, response := c.owner(ctx)
	if response != nil {
		return response
	}
	if err := c.accountService.Disconnect(ctx.Context(), user.ID); err != nil {
		return c.failure(ctx, err)
	}
	return ctx.Response().NoContent(http.StatusNoContent)
}

func (c *EticketAccountController) owner(ctx http.Context) (*models.User, http.Response) {
	identity, ok := middleware.TelegramIdentityFromContext(ctx)
	if !ok {
		return nil, eticketAccountError(ctx, http.StatusUnauthorized, "unauthorized", "Telegram authentication is required.")
	}
	user, err := c.userService.Profile(ctx.Context(), identity)
	if errors.Is(err, services.ErrInvalidIdentity) {
		return nil, eticketAccountError(ctx, http.StatusUnauthorized, "unauthorized", "Invalid Telegram identity.")
	}
	if err != nil {
		return nil, c.failure(ctx, err)
	}
	return user, nil
}

var eticketPhone = regexp.MustCompile(`^\+?[0-9]{9,15}$`)

func eticketLoginInput(ctx http.Context) (eticket.LoginDto, http.Response) {
	var input struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	contentType, _, err := mime.ParseMediaType(ctx.Request().Header("Content-Type"))
	if err != nil || contentType != "application/json" {
		return eticket.LoginDto{}, eticketAccountError(ctx, http.StatusUnsupportedMediaType, "invalid_request", "Send a JSON request.")
	}
	// Bind a bounded JSON body only; do not accept credentials in query strings.
	body, err := io.ReadAll(io.LimitReader(ctx.Request().Origin().Body, (32<<10)+1))
	defer clear(body)
	if err != nil || len(body) > 32<<10 || json.Unmarshal(body, &input) != nil {
		return eticket.LoginDto{}, eticketAccountError(ctx, http.StatusBadRequest, "invalid_request", "Could not read the login request.")
	}
	input.Username = strings.TrimSpace(input.Username)
	validUsername := len(input.Username) > 0 && len(input.Username) <= 254
	if strings.Contains(input.Username, "@") {
		address, err := mail.ParseAddress(input.Username)
		validUsername = validUsername && err == nil && address.Address == input.Username
	} else {
		validUsername = validUsername && eticketPhone.MatchString(input.Username)
		input.Username = strings.TrimPrefix(input.Username, "+")
	}
	if !validUsername || len(input.Password) == 0 || len(input.Password) > 1024 {
		return eticket.LoginDto{}, eticketAccountError(ctx, http.StatusUnprocessableEntity, "eticket_invalid_input", "Enter a valid email or phone and password.")
	}
	return eticket.LoginDto{Username: input.Username, Password: input.Password}, nil
}

func (*EticketAccountController) failure(ctx http.Context, err error) http.Response {
	switch {
	case errors.Is(err, eticket.ErrInvalidCredentials):
		return eticketAccountError(ctx, http.StatusUnprocessableEntity, "eticket_invalid_credentials", "E-ticket rejected the login details.")
	case errors.Is(err, eticket.ErrLoginRejected):
		return eticketAccountError(ctx, http.StatusUnprocessableEntity, "eticket_login_rejected", "E-ticket did not accept the login request.")
	case errors.Is(err, eticket.ErrLoginRateLimited):
		return eticketAccountError(ctx, http.StatusTooManyRequests, "eticket_rate_limited", "Too many login attempts. Try again later.")
	case errors.Is(err, eticket.ErrLoginTimeout):
		return eticketAccountError(ctx, http.StatusGatewayTimeout, "eticket_login_timeout", "E-ticket did not respond in time.")
	case errors.Is(err, eticket.ErrInvalidLoginResult), errors.Is(err, eticket.ErrLoginUnavailable):
		return eticketAccountError(ctx, http.StatusBadGateway, "eticket_unavailable", "Could not connect to E-ticket.")
	case errors.Is(err, services.ErrEticketStorageUnavailable):
		return eticketAccountError(ctx, http.StatusServiceUnavailable, "eticket_storage_unavailable", "E-ticket account linking is temporarily unavailable.")
	default:
		// No error/body/context values: they may contain credentials or upstream data.
		facades.Log().Error("Could not complete E-ticket account request; sensitive details omitted")
		return eticketAccountError(ctx, http.StatusInternalServerError, "eticket_internal_error", "Could not complete the E-ticket account request.")
	}
}

func eticketAccountError(ctx http.Context, status int, code, message string) http.Response {
	return ctx.Response().Json(status, http.Json{"error": http.Json{"code": code, "message": message}})
}
