package config

import "ticket-backend/app/facades"

func init() {
	config := facades.Config()
	config.Add("watch_monitor", map[string]any{
		"enabled":       config.Env("WATCH_MONITOR_ENABLED", false),
		"workers":       config.Env("WATCH_MONITOR_WORKERS", 4),
		"check_timeout": config.Env("WATCH_MONITOR_CHECK_TIMEOUT", 45),
	})
}
