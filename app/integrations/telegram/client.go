package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"ticket-backend/app/facades"
	"time"
)

type APIError struct {
	Code       int
	RetryAfter int
}

func (e *APIError) Error() string {
	return fmt.Sprintf("telegram: API status %d (retry_after=%d)", e.Code, e.RetryAfter)
}

type Client struct {
	token      string
	baseURL    string
	httpClient *http.Client
	mu         sync.Mutex
	nextGlobal time.Time
	nextChat   map[int64]time.Time
}

func NewClient() *Client {
	timeout := min(30, max(1, facades.Config().GetInt("telegram.timeout", 10)))
	return &Client{token: strings.TrimSpace(facades.Config().GetString("telegram.bot_token")),
		baseURL: strings.TrimRight(facades.Config().GetString("telegram.api_url", "https://api.telegram.org"), "/"),
		httpClient: &http.Client{Timeout: time.Duration(timeout) * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
		nextChat: make(map[int64]time.Time)}
}

// WaitForTurn reserves a rate-limit slot before the caller takes a database row lock.
func (c *Client) WaitForTurn(ctx context.Context, chatID int64) error {
	if c.token == "" {
		return errors.New("telegram: bot token is not configured")
	}
	if chatID <= 0 {
		return errors.New("telegram: invalid chat ID")
	}
	c.mu.Lock()
	now := time.Now()
	at := now
	if c.nextGlobal.After(at) {
		at = c.nextGlobal
	}
	if c.nextChat[chatID].After(at) {
		at = c.nextChat[chatID]
	}
	// At most 20 requests/s per process, and one request per chat per 1.1 seconds.
	c.nextGlobal = at.Add(50 * time.Millisecond)
	c.nextChat[chatID] = at.Add(1100 * time.Millisecond)
	for id, next := range c.nextChat {
		if next.Before(now) {
			delete(c.nextChat, id)
		}
	}
	c.mu.Unlock()
	timer := time.NewTimer(time.Until(at))
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func (c *Client) SendMessage(ctx context.Context, chatID int64, text string) error {
	if c.token == "" {
		return errors.New("telegram: bot token is not configured")
	}
	body, err := json.Marshal(map[string]any{
		"chat_id": chatID, "text": text,
		"reply_markup": map[string]any{"inline_keyboard": [][]map[string]string{{{"text": "E-ticket’da ko‘rish", "url": "https://eticket.uzrailpass.uz/uz/home"}}}},
	})
	if err != nil {
		return errors.New("telegram: encode message failed")
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/bot"+c.token+"/sendMessage", bytes.NewReader(body))
	if err != nil {
		return errors.New("telegram: invalid request configuration")
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := c.httpClient.Do(request)
	if err != nil {
		// net/http errors include the URL, which contains the bot token. Never log it.
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return errors.New("telegram: network request failed or timed out")
	}
	defer response.Body.Close()
	var result struct {
		OK         bool `json:"ok"`
		Code       int  `json:"error_code"`
		Parameters struct {
			RetryAfter int `json:"retry_after"`
		} `json:"parameters"`
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&result); err != nil {
		return errors.New("telegram: invalid response")
	}
	if response.StatusCode != http.StatusOK || !result.OK {
		code := result.Code
		if code == 0 {
			code = response.StatusCode
		}
		return &APIError{Code: code, RetryAfter: max(0, result.Parameters.RetryAfter)}
	}
	return nil
}
