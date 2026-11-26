package controllers

import (
	"context"
	"ticket-backend/app/facades"
	"time"

	"github.com/goravel/framework/contracts/http"
)

type HealthController struct {
	// Dependent services
}

func NewHealthController() *HealthController {
	return &HealthController{
		// Inject services
	}
}

func (r *HealthController) Health(ctx http.Context) http.Response {
	return ctx.Response().Json(http.StatusOK, http.Json{
		"status": "ok",
	})
}

func (r *HealthController) Ready(ctx http.Context) http.Response {
	queryCtx, cancel := context.WithTimeout(ctx.Context(), 2*time.Second)
	defer cancel()

	var ready bool

	err := facades.Orm().WithContext(queryCtx).Query().
		Raw(`
            SELECT to_regclass('users') IS NOT NULL
                AND to_regclass('plans') IS NOT NULL
                AND to_regclass('watches') IS NOT NULL
                AND to_regclass('monitoring_stats') IS NOT NULL
                AND to_regclass('eticket_accounts') IS NOT NULL
                AND to_regclass('monitoring_settings') IS NOT NULL
                AND EXISTS (SELECT 1 FROM monitoring_settings WHERE id = 1)
                AND EXISTS (SELECT 1 FROM monitoring_stats WHERE id = 1)
                AND EXISTS (SELECT 1 FROM information_schema.columns
                    WHERE table_schema = current_schema() AND table_name = 'users'
                    AND column_name = 'is_admin')
                AND EXISTS (SELECT 1 FROM information_schema.columns
                    WHERE table_schema = current_schema() AND table_name = 'watches'
                    AND column_name = 'notification_fingerprint')
                AND (SELECT COUNT(*) FROM information_schema.columns
                    WHERE table_schema = current_schema() AND table_name = 'watches'
                    AND column_name IN ('success_count', 'fail_count')) = 2
        `).
		Scan(&ready)

	if err != nil || !ready {
		return ctx.Response().Json(http.StatusServiceUnavailable, http.Json{
			"status": "not_ready",
		})
	}

	return ctx.Response().Json(http.StatusOK, http.Json{
		"status": "ready",
	})
}
