package migrations

import (
	"ticket-backend/app/facades"

	"github.com/goravel/framework/contracts/database/schema"
)

type M20261025000001AddMonitoringStats struct{}

func (r *M20261025000001AddMonitoringStats) Signature() string {
	return "20261025000001_add_monitoring_stats"
}

func (r *M20261025000001AddMonitoringStats) Up() error {
	if err := facades.Schema().Create("monitoring_stats", func(table schema.Blueprint) {
		table.ID()
		table.BigInteger("success_count").Default(0)
		table.BigInteger("fail_count").Default(0)
		table.TimestampsTz()
	}); err != nil {
		return err
	}
	if err := facades.Schema().Table("watches", func(table schema.Blueprint) {
		table.BigInteger("success_count").Default(0)
		table.BigInteger("fail_count").Default(0)
	}); err != nil {
		return err
	}

	// Schema.Sql uses the same migration transaction as the table definitions.
	return facades.Schema().Sql(`INSERT INTO monitoring_stats
		(id, success_count, fail_count, created_at, updated_at)
		VALUES (1, 0, 0, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`)
}

func (r *M20261025000001AddMonitoringStats) Down() error {
	if err := facades.Schema().Table("watches", func(table schema.Blueprint) {
		table.DropColumn("success_count", "fail_count")
	}); err != nil {
		return err
	}
	return facades.Schema().DropIfExists("monitoring_stats")
}
