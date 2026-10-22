package eticket

import (
	"net/http"
	"strings"
	"ticket-backend/app/facades"
	"time"
)

type Client struct {
	baseUrl    string
	httpClient *http.Client
}

func NewClient() *Client {
	config := facades.Config()

	baseUrl := config.GetString("eticket.base_url")

	timeout := min(30, max(1, config.GetInt("eticket.timeout", 10)))

	return &Client{
		baseUrl: strings.TrimRight(baseUrl, "/"),
		httpClient: &http.Client{
			Timeout:       time.Duration(timeout) * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
}
