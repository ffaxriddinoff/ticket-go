package controllers

import (
	"ticket-backend/app/dto"
	"ticket-backend/app/facades"
	"ticket-backend/app/http/resources"
	"ticket-backend/app/services"

	"github.com/goravel/framework/contracts/http"
)

type PlanController struct {
	planService *services.PlanService
}

func NewPlanController() *PlanController {
	return &PlanController{planService: services.NewPlanService()}
}

func (c *PlanController) Index(ctx http.Context) http.Response {
	plans, err := c.planService.Active(ctx.Context())
	if err != nil {
		facades.Log().WithContext(ctx.Context()).Errorf("Load active plans: %v", err)
		return ctx.Response().Json(http.StatusInternalServerError, http.Json{
			"error": http.Json{"code": "internal_error", "message": "Could not load plans."},
		})
	}
	data := make([]dto.PlanResponseDto, 0, len(plans))
	for _, plan := range plans {
		data = append(data, resources.NewPlanResource(plan))
	}
	return ctx.Response().Json(http.StatusOK, http.Json{"data": data})
}
