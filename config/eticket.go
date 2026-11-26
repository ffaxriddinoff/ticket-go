package config

import "ticket-backend/app/facades"

func init() {
	config := facades.Config()

	config.Add("eticket", map[string]any{
		"base_url":      config.Env("ETICKET_BASE_URL", "https://eticket.uzrailpass.uz/api/v3"),
		"auth_base_url": config.Env("ETICKET_AUTH_BASE_URL", "https://eticket.uzrailpass.uz/api/v1"),
		"timeout":       config.Env("ETICKET_TIMEOUT", 10),
	})
}
