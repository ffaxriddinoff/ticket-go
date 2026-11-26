package bootstrap

import (
	"ticket-backend/database/seeders"

	"github.com/goravel/framework/contracts/database/seeder"
)

func Seeders() []seeder.Seeder {
	return []seeder.Seeder{
		&seeders.PlanSeeder{},
	}
}
