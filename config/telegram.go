package config

import "ticket-backend/app/facades"

func init() {
	config := facades.Config()
	config.Add("telegram", map[string]any{
		"api_url":       config.Env("TELEGRAM_API_URL", "https://api.telegram.org"),
		"timeout":       config.Env("TELEGRAM_TIMEOUT", 10),
		"bot_token":     config.Env("TELEGRAM_BOT_TOKEN", ""),
		"init_data_ttl": config.Env("TELEGRAM_INIT_DATA_TTL", "1h"),
	})
}
