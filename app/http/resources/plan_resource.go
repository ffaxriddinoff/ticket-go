package resources

import (
	"strings"
	"ticket-backend/app/dto"
	"ticket-backend/app/models"
)

func NewPlanResource(plan models.Plan) dto.PlanResponseDto {
	interval := 5
	if strings.EqualFold(plan.Code, "free") {
		interval = 60
	}
	resource := dto.PlanResponseDto{
		Code: plan.Code, Name: plan.Name, DurationDays: plan.DurationDays,
		MaxWatches: max(0, plan.MaxWatches), PriceUZS: plan.PriceUZS,
		PriceStars: plan.PriceStars, CheckIntervalSeconds: interval,
	}
	if plan.ID != 0 {
		resource.ID = &plan.ID
	}
	return resource
}
