package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"
	"ticket-backend/app/facades"
)

type M20261026000001AddUserAdminRole struct{}

func (r *M20261026000001AddUserAdminRole) Signature() string {
	return "20261026000001_add_user_admin_role"
}

func (r *M20261026000001AddUserAdminRole) Up() error {
	return facades.Schema().Table("users", func(table schema.Blueprint) {
		table.Boolean("is_admin").Default(false)
	})
}

func (r *M20261026000001AddUserAdminRole) Down() error {
	return facades.Schema().Table("users", func(table schema.Blueprint) {
		table.DropColumn("is_admin")
	})
}
