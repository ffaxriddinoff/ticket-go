package controllers

import (
	"errors"
	"strconv"
	"strings"
	"ticket-backend/app/dto"
	"ticket-backend/app/facades"
	"ticket-backend/app/http/middleware"
	"ticket-backend/app/http/resources"
	"ticket-backend/app/models"
	"ticket-backend/app/services"
	"unicode/utf8"

	"github.com/goravel/framework/contracts/http"
)

type AdminController struct {
	admin         *services.AdminService
	plans         *services.PlanService
	subscriptions *services.SubscriptionService
}

func NewAdminController() *AdminController {
	return &AdminController{admin: services.NewAdminService(), plans: services.NewPlanService(), subscriptions: services.NewSubscriptionService()}
}

func (c *AdminController) Dashboard(ctx http.Context) http.Response {
	data, err := c.admin.Dashboard(ctx.Context())
	if err != nil {
		return adminFailure(ctx, err)
	}
	return ctx.Response().Json(http.StatusOK, http.Json{"data": data})
}

func (c *AdminController) Users(ctx http.Context) http.Response         { return c.users(ctx, false) }
func (c *AdminController) Subscriptions(ctx http.Context) http.Response { return c.users(ctx, true) }

func (c *AdminController) users(ctx http.Context, subscriptions bool) http.Response {
	filter, response := adminUserFilter(ctx)
	if response != nil {
		return response
	}
	filter.SubscriptionsOnly = subscriptions
	result, err := c.admin.Users(ctx.Context(), filter)
	if err != nil {
		return adminFailure(ctx, err)
	}
	users := make([]resources.AdminUserResource, 0, len(result.Users))
	for _, user := range result.Users {
		users = append(users, resources.NewAdminUserResource(user, result.Counts[user.ID]))
	}
	return ctx.Response().Json(http.StatusOK, http.Json{"data": users, "meta": adminPage(filter.Page, filter.PerPage, result.Total)})
}

func (c *AdminController) User(ctx http.Context) http.Response {
	id, response := adminID(ctx)
	if response != nil {
		return response
	}
	user, counts, err := c.admin.User(ctx.Context(), id)
	if err != nil {
		return adminFailure(ctx, err)
	}
	return ctx.Response().Json(http.StatusOK, http.Json{"data": resources.NewAdminUserResource(*user, counts)})
}

func (c *AdminController) UserWatches(ctx http.Context) http.Response {
	id, response := adminID(ctx)
	if response != nil {
		return response
	}
	filter, response := adminUserFilter(ctx)
	if response != nil {
		return response
	}
	watches, total, err := c.admin.UserWatches(ctx.Context(), id, filter.Page, filter.PerPage)
	if err != nil {
		return adminFailure(ctx, err)
	}
	return ctx.Response().Json(http.StatusOK, http.Json{"data": resources.NewWatchCollection(watches), "meta": adminPage(filter.Page, filter.PerPage, total)})
}

func (c *AdminController) Plans(ctx http.Context) http.Response {
	plans, err := c.plans.List(ctx.Context())
	if err != nil {
		return adminFailure(ctx, err)
	}
	data := make([]resources.AdminPlanResource, 0, len(plans))
	for _, plan := range plans {
		data = append(data, resources.NewAdminPlanResource(plan))
	}
	return ctx.Response().Json(http.StatusOK, http.Json{"data": data})
}

func (c *AdminController) CreatePlan(ctx http.Context) http.Response {
	var input dto.AdminPlanDto
	if err := ctx.Request().Bind(&input); err != nil {
		return adminInvalidRequest(ctx)
	}
	plan, err := c.plans.Create(ctx.Context(), input)
	if err != nil {
		return adminFailure(ctx, err)
	}
	c.logPlanChange(ctx, *plan, "created")
	return ctx.Response().Json(http.StatusCreated, http.Json{"data": resources.NewAdminPlanResource(*plan)})
}

func (c *AdminController) UpdatePlan(ctx http.Context) http.Response {
	id, response := adminID(ctx)
	if response != nil {
		return response
	}
	var input dto.AdminPlanDto
	if err := ctx.Request().Bind(&input); err != nil {
		return adminInvalidRequest(ctx)
	}
	plan, err := c.plans.Update(ctx.Context(), id, input)
	if err != nil {
		return adminFailure(ctx, err)
	}
	c.logPlanChange(ctx, *plan, "updated")
	return ctx.Response().Json(http.StatusOK, http.Json{"data": resources.NewAdminPlanResource(*plan)})
}

func (c *AdminController) GrantSubscription(ctx http.Context) http.Response {
	return c.changeSubscription(ctx, "grant")
}
func (c *AdminController) ExtendSubscription(ctx http.Context) http.Response {
	return c.changeSubscription(ctx, "extend")
}
func (c *AdminController) CancelSubscription(ctx http.Context) http.Response {
	return c.changeSubscription(ctx, "cancel")
}

func (c *AdminController) changeSubscription(ctx http.Context, action string) http.Response {
	id, response := adminID(ctx)
	if response != nil {
		return response
	}
	var input dto.AdminSubscriptionDto
	if action != "cancel" {
		if err := ctx.Request().Bind(&input); err != nil {
			return adminInvalidRequest(ctx)
		}
	}
	var user *models.User
	var err error
	switch action {
	case "grant":
		user, err = c.subscriptions.Grant(ctx.Context(), id, input.PlanID, input.Days)
	case "extend":
		user, err = c.subscriptions.Extend(ctx.Context(), id, input.Days)
	default:
		user, err = c.subscriptions.Cancel(ctx.Context(), id)
	}
	if err != nil {
		return adminFailure(ctx, err)
	}
	facades.Log().WithContext(ctx.Context()).Infof("admin subscription changed: admin_id=%d user_id=%d action=%s days=%d plan_id=%d",
		middleware.AdminIDFromContext(ctx), user.ID, action, input.Days, user.Plan.ID)
	// Read fresh watch aggregates without changing the user's watch state.
	current, counts, err := c.admin.User(ctx.Context(), id)
	if err != nil {
		return adminFailure(ctx, err)
	}
	return ctx.Response().Json(http.StatusOK, http.Json{"data": resources.NewAdminUserResource(*current, counts)})
}

func (c *AdminController) logPlanChange(ctx http.Context, plan models.Plan, action string) {
	facades.Log().WithContext(ctx.Context()).Infof("admin plan changed: admin_id=%d plan_id=%d action=%s active=%t", middleware.AdminIDFromContext(ctx), plan.ID, action, plan.IsActive)
}

func adminUserFilter(ctx http.Context) (dto.AdminUserFilter, http.Response) {
	page, err := strconv.Atoi(ctx.Request().Query("page", "1"))
	if err != nil || page < 1 || page > 1000000 {
		return dto.AdminUserFilter{}, adminError(ctx, http.StatusUnprocessableEntity, "invalid_pagination", "Invalid page.")
	}
	perPage, err := strconv.Atoi(ctx.Request().Query("per_page", "15"))
	if err != nil || perPage < 1 || perPage > 50 {
		return dto.AdminUserFilter{}, adminError(ctx, http.StatusUnprocessableEntity, "invalid_pagination", "Use 1–50 results per page.")
	}
	search := strings.TrimSpace(ctx.Request().Query("q"))
	status := ctx.Request().Query("status", "all")
	if utf8.RuneCountInString(search) > 100 || (status != "all" && status != "active" && status != "inactive") {
		return dto.AdminUserFilter{}, adminError(ctx, http.StatusUnprocessableEntity, "invalid_filter", "Invalid search or status.")
	}
	return dto.AdminUserFilter{Search: search, Page: page, PerPage: perPage, Status: status}, nil
}

func adminID(ctx http.Context) (uint, http.Response) {
	id, err := strconv.ParseUint(ctx.Request().Route("id"), 10, strconv.IntSize)
	if err != nil || id == 0 {
		return 0, adminError(ctx, http.StatusBadRequest, "invalid_id", "Invalid ID.")
	}
	return uint(id), nil
}

func adminPage(page, perPage int, total int64) http.Json {
	last := max(1, (total+int64(perPage)-1)/int64(perPage))
	return http.Json{"page": page, "per_page": perPage, "total": total, "last_page": last}
}

func adminInvalidRequest(ctx http.Context) http.Response {
	return adminError(ctx, http.StatusBadRequest, "invalid_request", "Could not read request data.")
}
func adminError(ctx http.Context, status int, code, message string) http.Response {
	return ctx.Response().Json(status, http.Json{"error": http.Json{"code": code, "message": message}})
}
func adminFailure(ctx http.Context, err error) http.Response {
	var validation *services.AdminValidationError
	if errors.As(err, &validation) {
		return ctx.Response().Json(http.StatusUnprocessableEntity, http.Json{"error": http.Json{"code": "validation_failed", "message": "Please check the submitted fields.", "fields": validation.Fields}})
	}
	switch {
	case errors.Is(err, services.ErrAdminUserNotFound):
		return adminError(ctx, http.StatusNotFound, "user_not_found", "User not found.")
	case errors.Is(err, services.ErrPlanNotFound):
		return adminError(ctx, http.StatusNotFound, "plan_not_found", "Plan not found.")
	case errors.Is(err, services.ErrPlanCodeExists):
		return adminError(ctx, http.StatusConflict, "plan_code_exists", "Plan code already exists.")
	case errors.Is(err, services.ErrSubscriptionPlanInactive):
		return adminError(ctx, http.StatusUnprocessableEntity, "inactive_plan", "An active paid plan is required.")
	case errors.Is(err, services.ErrSubscriptionMissing):
		return adminError(ctx, http.StatusUnprocessableEntity, "subscription_missing", "User has no paid subscription.")
	default:
		facades.Log().WithContext(ctx.Context()).Errorf("Admin request failed: %v", err)
		return adminError(ctx, http.StatusInternalServerError, "internal_error", "Could not complete the admin request.")
	}
}
