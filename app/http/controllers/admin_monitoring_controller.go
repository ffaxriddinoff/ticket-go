package controllers

import (
	"errors"
	"ticket-backend/app/facades"
	"ticket-backend/app/http/middleware"
	"ticket-backend/app/services"

	"github.com/goravel/framework/contracts/http"
)

type AdminMonitoringController struct {
	monitoring *services.MonitoringControlService
}

func NewAdminMonitoringController() *AdminMonitoringController {
	return &AdminMonitoringController{monitoring: services.NewMonitoringControlService()}
}

func (c *AdminMonitoringController) Show(ctx http.Context) http.Response {
	ctx.Response().Header("Cache-Control", "no-store")
	status, err := c.monitoring.Status(ctx.Context())
	if err != nil {
		return adminFailure(ctx, err)
	}
	return ctx.Response().Json(http.StatusOK, http.Json{"data": status})
}

func (c *AdminMonitoringController) Update(ctx http.Context) http.Response {
	ctx.Response().Header("Cache-Control", "no-store")
	var input struct {
		Enabled *bool `json:"enabled"`
	}
	if err := ctx.Request().Bind(&input); err != nil {
		return adminInvalidRequest(ctx)
	}
	if input.Enabled == nil {
		return adminError(ctx, http.StatusUnprocessableEntity, "invalid_monitoring_state", "The enabled field must be a boolean.")
	}
	adminID := middleware.AdminIDFromContext(ctx)
	status, err := c.monitoring.SetEnabled(ctx.Context(), *input.Enabled, adminID)
	if errors.Is(err, services.ErrMonitoringSchedulerOff) {
		return adminError(ctx, http.StatusConflict, "monitoring_scheduler_disabled", "Set WATCH_MONITOR_ENABLED=true and restart the server before enabling scheduled monitoring.")
	}
	if err != nil {
		return adminFailure(ctx, err)
	}
	facades.Log().WithContext(ctx.Context()).Infof("admin monitoring changed: admin_id=%d enabled=%t revision=%d", adminID, status.Enabled, status.Revision)
	return ctx.Response().Json(http.StatusOK, http.Json{"data": status})
}
