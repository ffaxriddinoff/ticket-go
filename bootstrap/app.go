package bootstrap

import (
	contractsfoundation "github.com/goravel/framework/contracts/foundation"
	"github.com/goravel/framework/foundation"

	"ticket-backend/config"
	"ticket-backend/routes"
)

func Boot() contractsfoundation.Application {
	watchSchedule := &WatchSchedule{}
	return foundation.Setup().
		WithCommands(Commands).
		WithSchedule(watchSchedule.Events).
		WithRunners(watchSchedule.Runners).
		WithMigrations(Migrations).
		WithSeeders(Seeders).
		WithRouting(func() {
			routes.Web()
			routes.Grpc()
		}).
		WithProviders(Providers).
		WithConfig(config.Boot).
		Create()
}
