package controllers

import (
	"context"
	"errors"
	"strconv"
	"ticket-backend/app/dto"
	"ticket-backend/app/facades"
	"ticket-backend/app/http/middleware"
	"ticket-backend/app/http/requests"
	"ticket-backend/app/http/resources"
	"ticket-backend/app/models"
	"ticket-backend/app/services"

	"github.com/goravel/framework/contracts/http"
)

type WatchController struct {
	userService  *services.UserService
	watchService *services.WatchService
}

func NewWatchController() *WatchController {
	return &WatchController{userService: services.NewUserService(), watchService: services.NewWatchService()}
}

func (c *WatchController) Index(ctx http.Context) http.Response {
	user, response := c.owner(ctx)
	if response != nil {
		return response
	}
	watches, err := c.watchService.List(ctx.Context(), user.ID)
	if err != nil {
		return c.failure(ctx, "List watches", err)
	}
	return ctx.Response().Json(http.StatusOK, http.Json{"data": resources.NewWatchCollection(watches)})
}

func (c *WatchController) Show(ctx http.Context) http.Response {
	user, response := c.owner(ctx)
	if response != nil {
		return response
	}
	id, response := watchID(ctx)
	if response != nil {
		return response
	}
	watch, err := c.watchService.Find(ctx.Context(), user.ID, id)
	if err != nil {
		return c.failure(ctx, "Load watch", err)
	}
	return ctx.Response().Json(http.StatusOK, http.Json{"data": resources.NewWatchResource(*watch)})
}

func (c *WatchController) Store(ctx http.Context) http.Response {
	user, response := c.owner(ctx)
	if response != nil {
		return response
	}
	input, response := watchInput(ctx)
	if response != nil {
		return response
	}
	watch, err := c.watchService.Create(ctx.Context(), user.ID, input)
	if err != nil {
		return c.failure(ctx, "Create watch", err)
	}
	return ctx.Response().Json(http.StatusCreated, http.Json{"data": resources.NewWatchResource(*watch)})
}

func (c *WatchController) Update(ctx http.Context) http.Response {
	user, response := c.owner(ctx)
	if response != nil {
		return response
	}
	id, response := watchID(ctx)
	if response != nil {
		return response
	}
	input, response := watchInput(ctx)
	if response != nil {
		return response
	}
	watch, err := c.watchService.Update(ctx.Context(), user.ID, id, input)
	if err != nil {
		return c.failure(ctx, "Update watch", err)
	}
	return ctx.Response().Json(http.StatusOK, http.Json{"data": resources.NewWatchResource(*watch)})
}

func (c *WatchController) Pause(ctx http.Context) http.Response {
	return c.change(ctx, "Pause watch", c.watchService.Pause)
}
func (c *WatchController) Resume(ctx http.Context) http.Response {
	return c.change(ctx, "Resume watch", c.watchService.Resume)
}
func (c *WatchController) Destroy(ctx http.Context) http.Response {
	return c.change(ctx, "Delete watch", c.watchService.Delete)
}

func (c *WatchController) change(ctx http.Context, operation string, action func(context.Context, uint, uint) error) http.Response {
	user, response := c.owner(ctx)
	if response != nil {
		return response
	}
	id, response := watchID(ctx)
	if response != nil {
		return response
	}
	if err := action(ctx.Context(), user.ID, id); err != nil {
		return c.failure(ctx, operation, err)
	}
	return ctx.Response().NoContent(http.StatusNoContent)
}

func (c *WatchController) owner(ctx http.Context) (*models.User, http.Response) {
	identity, ok := middleware.TelegramIdentityFromContext(ctx)
	if !ok {
		return nil, watchError(ctx, http.StatusUnauthorized, "unauthorized", "Telegram authentication is required.")
	}
	user, err := c.userService.Profile(ctx.Context(), identity)
	if errors.Is(err, services.ErrInvalidIdentity) {
		return nil, watchError(ctx, http.StatusUnauthorized, "unauthorized", "Invalid Telegram identity.")
	}
	if err != nil {
		return nil, c.failure(ctx, "Resolve watch owner", err)
	}
	return user, nil
}

func watchID(ctx http.Context) (uint, http.Response) {
	id, err := strconv.ParseUint(ctx.Request().Route("id"), 10, strconv.IntSize)
	if err != nil || id == 0 {
		return 0, watchError(ctx, http.StatusBadRequest, "invalid_watch_id", "Invalid watch ID.")
	}
	return uint(id), nil
}

func watchInput(ctx http.Context) (dto.CreateWatchDTO, http.Response) {
	var request requests.CreateWatchRequest
	fields, err := ctx.Request().ValidateRequest(&request)
	if err != nil {
		return dto.CreateWatchDTO{}, watchError(ctx, http.StatusBadRequest, "invalid_request", "Could not read request data.")
	}
	if fields != nil {
		return dto.CreateWatchDTO{}, ctx.Response().Json(http.StatusUnprocessableEntity, http.Json{"error": http.Json{
			"code": "validation_failed", "message": "Please check the submitted fields.", "fields": fields.All(),
		}})
	}
	return dto.CreateWatchDTO{From: request.From, To: request.To, TripDate: request.TripDate, Filters: request.Filters}, nil
}

func (c *WatchController) failure(ctx http.Context, operation string, err error) http.Response {
	switch {
	case errors.Is(err, services.ErrWatchNotFound):
		return watchError(ctx, http.StatusNotFound, "watch_not_found", "Watch not found.")
	case errors.Is(err, services.ErrInvalidTripDate):
		return watchError(ctx, http.StatusUnprocessableEntity, "invalid_trip_date", "Select a valid trip date.")
	case errors.Is(err, services.ErrInvalidTrainRoute):
		return watchError(ctx, http.StatusUnprocessableEntity, "invalid_route", "Select different valid stations.")
	case errors.Is(err, services.ErrInvalidWatchFilters):
		return watchError(ctx, http.StatusUnprocessableEntity, "invalid_filters", "Invalid watch filters.")
	case errors.Is(err, services.ErrWatchLimitReached):
		return watchError(ctx, http.StatusUnprocessableEntity, "watch_limit_reached", "Active watch limit reached.")
	default:
		facades.Log().WithContext(ctx.Context()).Errorf("%s: %v", operation, err)
		return watchError(ctx, http.StatusInternalServerError, "internal_error", "Could not complete the watch request.")
	}
}

func watchError(ctx http.Context, status int, code, message string) http.Response {
	return ctx.Response().Json(status, http.Json{"error": http.Json{"code": code, "message": message}})
}
