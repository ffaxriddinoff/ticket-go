package dto

import "time"

type MonitoringStatusDto struct {
	Enabled          bool       `json:"enabled"`
	SchedulerEnabled bool       `json:"scheduler_enabled"`
	Revision         uint64     `json:"revision"`
	UpdatedAt        *time.Time `json:"updated_at"`
}
