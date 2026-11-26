package migrations

import (
	"ticket-backend/app/facades"

	"github.com/goravel/framework/contracts/database/schema"
)

type M20261126000002CreateMonitoringSettingsTable struct{}

func (*M20261126000002CreateMonitoringSettingsTable) Signature() string {
	return "20261126000002_create_monitoring_settings_table"
}

func (*M20261126000002CreateMonitoringSettingsTable) Up() error {
	if err := facades.Schema().Create("monitoring_settings", func(table schema.Blueprint) {
		table.ID()
		table.Boolean("enabled").Default(false)
		table.BigInteger("revision").Default(0)
		table.BigInteger("updated_by").Nullable()
		table.Foreign("updated_by").References("id").On("users").NullOnDelete()
		table.TimestampsTz()
	}); err != nil {
		return err
	}
	// Preserve the configured initial state; subsequent changes live in the DB.
	enabled := "FALSE"
	if facades.Config().GetBool("watch_monitor.enabled", false) {
		enabled = "TRUE"
	}
	return facades.Schema().Sql(`INSERT INTO monitoring_settings
		(id, enabled, revision, created_at, updated_at)
		VALUES (1, ` + enabled + `, 0, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`)
}

func (*M20261126000002CreateMonitoringSettingsTable) Down() error {
	return facades.Schema().DropIfExists("monitoring_settings")
}
