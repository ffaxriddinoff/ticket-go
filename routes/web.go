package routes

import (
	"strconv"
	"ticket-backend/app/http/middleware"

	"github.com/goravel/framework/contracts/http"
	"github.com/goravel/framework/contracts/route"
	"github.com/goravel/framework/http/limit"
	httpmiddleware "github.com/goravel/framework/http/middleware"
	"github.com/goravel/framework/support"

	"ticket-backend/app/facades"
	"ticket-backend/app/http/controllers"
)

func Web() {
	facades.Route().Recover(middleware.RecoverRequest)
	facades.RateLimiter().For("eticket-login", func(ctx http.Context) http.Limit {
		identity, _ := middleware.TelegramIdentityFromContext(ctx)
		return limit.PerMinute(5).By("eticket-login:" + strconv.FormatInt(identity.TelegramID, 10)).
			Response(func(ctx http.Context) {
				_ = ctx.Response().Json(http.StatusTooManyRequests, http.Json{
					"error": http.Json{"code": "eticket_rate_limited", "message": "Too many login attempts. Try again later."},
				}).Abort()
			})
	})
	Admin()
	facades.Route().Get("/", func(ctx http.Context) http.Response {
		return ctx.Response().View().Make("welcome.tmpl", map[string]any{
			"version": support.Version,
		})
	})

	facades.Route().Static("public", "./public")

	userController := controllers.NewUserController()
	trainController := controllers.NewTrainController()
	stationController := controllers.NewStationController()
	healthController := controllers.NewHealthController()
	watchController := controllers.NewWatchController()
	planController := controllers.NewPlanController()
	eticketAccountController := controllers.NewEticketAccountController()

	facades.Route().Get("/api/health", healthController.Health)
	facades.Route().Get("/api/ready", healthController.Ready)

	facades.Route().Middleware(&middleware.TelegramAuth{}).Prefix("/api/v1").Group(func(router route.Router) {
		router.Get("/me", userController.Me)
		router.Get("/plans", planController.Index)
		router.Get("/eticket-account", eticketAccountController.Show)
		router.Middleware(httpmiddleware.Throttle("eticket-login")).Post("/eticket-account", eticketAccountController.Store)
		router.Delete("/eticket-account", eticketAccountController.Destroy)

		router.Get("/stations", stationController.Index)
		router.Get("/trains", trainController.Index)

		router.Get("/watches", watchController.Index)
		router.Post("/watches", watchController.Store)
		router.Get("/watches/{id}", watchController.Show)
		router.Patch("/watches/{id}", watchController.Update)
		router.Patch("/watches/{id}/pause", watchController.Pause)
		router.Patch("/watches/{id}/resume", watchController.Resume)
		router.Delete("/watches/{id}", watchController.Destroy)
	})

}
