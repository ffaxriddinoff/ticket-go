package models

import "github.com/goravel/framework/database/orm"

// ID 1 stores the lifetime counters, including checks for deleted watches.
type MonitoringStat struct {
	orm.Model

	SuccessCount uint64
	FailCount    uint64
}

func (stat MonitoringStat) TotalChecks() uint64 {
	return stat.SuccessCount + stat.FailCount
}
