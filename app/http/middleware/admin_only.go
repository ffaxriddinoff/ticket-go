package middleware

import (
	"github.com/goravel/framework/contracts/http"
	"ticket-backend/app/facades"
	"ticket-backend/app/models"
)

type AdminOnly struct{}
type adminIDKey struct{}

func (m *AdminOnly) Signature() string { return "AdminOnly" }

func (m *AdminOnly) Handle(ctx http.Context) {
	identity, ok := TelegramIdentityFromContext(ctx)
	if !ok {
		adminAbort(ctx, http.StatusUnauthorized, "unauthorized", "Telegram authentication is required.")
		return
	}
	var user models.User
	if err := facades.Orm().WithContext(ctx.Context()).Query().Where("telegram_id", identity.TelegramID).First(&user); err != nil {
		facades.Log().WithContext(ctx.Context()).Errorf("Admin authorization failed: %v", err)
		adminAbort(ctx, http.StatusInternalServerError, "internal_error", "Could not verify administrator access.")
		return
	}
	if user.ID == 0 || !user.IsAdmin {
		adminAbort(ctx, http.StatusForbidden, "forbidden", "Administrator access is required.")
		return
	}
	ctx.WithValue(adminIDKey{}, user.ID)
	ctx.Request().Next()
}

func AdminIDFromContext(ctx http.Context) uint {
	id, _ := ctx.Value(adminIDKey{}).(uint)
	return id
}

func adminAbort(ctx http.Context, status int, code, message string) {
	_ = ctx.Response().Json(status, http.Json{"error": http.Json{"code": code, "message": message}}).Abort()
}
