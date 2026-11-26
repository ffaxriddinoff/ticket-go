package routes

import (
	"github.com/goravel/framework/contracts/route"
	"ticket-backend/app/facades"
	"ticket-backend/app/http/controllers"
	"ticket-backend/app/http/middleware"
)

func Admin() {
	controller := controllers.NewAdminController()
	monitoring := controllers.NewAdminMonitoringController()
	facades.Route().Middleware(&middleware.TelegramAuth{}, &middleware.AdminOnly{}).Prefix("/api/v1/admin").Group(func(router route.Router) {
		router.Get("/dashboard", controller.Dashboard)
		router.Get("/monitoring", monitoring.Show)
		router.Patch("/monitoring", monitoring.Update)
		router.Get("/users", controller.Users)
		router.Get("/users/{id}", controller.User)
		router.Get("/users/{id}/watches", controller.UserWatches)
		router.Get("/plans", controller.Plans)
		router.Post("/plans", controller.CreatePlan)
		router.Patch("/plans/{id}", controller.UpdatePlan)
		router.Get("/subscriptions", controller.Subscriptions)
		router.Post("/subscriptions/{id}", controller.GrantSubscription)
		router.Patch("/subscriptions/{id}/extend", controller.ExtendSubscription)
		router.Delete("/subscriptions/{id}", controller.CancelSubscription)
	})
}
