package resources

import (
	"strings"
	"ticket-backend/app/dto"
	"ticket-backend/app/models"
)

func NewUserResource(user models.User, plan models.Plan) *dto.ProfileResponse {
	response := &dto.ProfileResponse{
		ID:          user.ID,
		TelegramID:  user.TelegramID,
		DisplayName: user.DisplayName,
		IsAdmin:     user.IsAdmin,
		PlanID:      user.PlanID,
		Plan:        NewPlanResource(plan),
	}

	if user.Username != nil {
		response.Username = *user.Username
	}

	if user.CreatedAt != nil {
		response.CreatedAt = user.CreatedAt.StdTime().UTC()
	}

	if user.SubscriptionExpiresAt != nil {
		expiresAt := user.SubscriptionExpiresAt.StdTime().UTC()
		response.SubscriptionExpiresAt = &expiresAt
		response.HasActiveSubscription = !strings.EqualFold(plan.Code, "free")
	}

	return response
}
