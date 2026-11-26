package models

import "github.com/goravel/framework/database/orm"

type MonitoringSetting struct {
	orm.Model
	Enabled   bool
	Revision  uint64
	UpdatedBy *uint
}
