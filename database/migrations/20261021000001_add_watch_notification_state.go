package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"
	"ticket-backend/app/facades"
)

type M20261021000001AddWatchNotificationState struct{}

func (r *M20261021000001AddWatchNotificationState) Signature() string {
	return "20261021000001_add_watch_notification_state"
}
func (r *M20261021000001AddWatchNotificationState) Up() error {
	return facades.Schema().Table("watches", func(table schema.Blueprint) {
		table.BigInteger("revision").Default(1)
		table.String("check_token", 64).Nullable()
		table.TimestampTz("check_expires_at").Nullable()
		table.String("notification_fingerprint", 64).Default("")
		table.TimestampTz("last_notified_at").Nullable()
		table.TimestampTz("notification_retry_at").Nullable()
		table.Text("last_check_error").Nullable()
		table.Index("is_active", "trip_date", "id").Name("watches_monitor_idx")
	})
}
func (r *M20261021000001AddWatchNotificationState) Down() error {
	return facades.Schema().Table("watches", func(table schema.Blueprint) {
		table.DropIndexByName("watches_monitor_idx")
		table.DropColumn("revision", "check_token", "check_expires_at", "notification_fingerprint", "last_notified_at", "notification_retry_at", "last_check_error")
	})
}
