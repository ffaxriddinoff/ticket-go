package controllers

import "github.com/goravel/framework/contracts/http"

type EticketAccountController struct{}

func NewEticketAccountController() *EticketAccountController {
	return &EticketAccountController{}
}

func (c *EticketAccountController) Show(ctx http.Context) http.Response {
	// Account linking is unavailable until E-ticket provides an authorized
	// integration. Do not present an unverified account as connected.
	return ctx.Response().Json(http.StatusOK, http.Json{
		"data": http.Json{
			"connected":   false,
			"can_connect": false,
			"status":      "unavailable",
			"portal_url":  "https://eticket.uzrailpass.uz/uz/home",
		},
	})
}
