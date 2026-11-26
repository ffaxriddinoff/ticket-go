package middleware

import (
	"strings"
	"ticket-backend/app/facades"

	"github.com/goravel/framework/contracts/http"
)

// The default recovery dumps request bodies and headers. Account linking carries
// credentials, so never attach its request, context, or panic value to a log.
func RecoverRequest(ctx http.Context, err any) {
	if strings.TrimRight(ctx.Request().Path(), "/") == "/api/v1/eticket-account" {
		facades.Log().Error("E-ticket account request panicked; sensitive request omitted")
		_ = ctx.Response().Json(http.StatusInternalServerError, http.Json{
			"error": http.Json{"code": "eticket_internal_error", "message": "Could not complete the E-ticket account request."},
		}).Abort()
		return
	}
	facades.Log().WithContext(ctx).Request(ctx.Request()).Error(err)
	ctx.Request().Abort(http.StatusInternalServerError)
}
