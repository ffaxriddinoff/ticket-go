package migrations

import (
	"ticket-backend/app/facades"

	"github.com/goravel/framework/contracts/database/schema"
)

type M20261126000001CreateEticketAccountsTable struct{}

func (*M20261126000001CreateEticketAccountsTable) Signature() string {
	return "20261126000001_create_eticket_accounts_table"
}

func (*M20261126000001CreateEticketAccountsTable) Up() error {
	return facades.Schema().Create("eticket_accounts", func(table schema.Blueprint) {
		table.ID()
		table.BigInteger("user_id")
		table.Unique("user_id")
		table.Foreign("user_id").References("id").On("users").CascadeOnDelete()
		table.String("login_hint", 254)
		table.Text("encrypted_session")
		table.TimestampTz("token_expires_at")
		table.TimestampTz("refresh_expires_at")
		table.TimestampsTz()
	})
}

func (*M20261126000001CreateEticketAccountsTable) Down() error {
	return facades.Schema().DropIfExists("eticket_accounts")
}
