// Package telegram talks to Telegram: a bot sends the reminders.
package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

// BotAPI is the address of the Bot API.
const BotAPI = "https://api.telegram.org"

const botTimeout = 10 * time.Second

// Bot sends messages through the Bot API.
type Bot struct {
	address string
	client  *http.Client
}

// NewBot returns the bot of a token; api is BotAPI outside tests.
func NewBot(api, token string) *Bot {
	return &Bot{address: api + "/bot" + token + "/sendMessage", client: &http.Client{Timeout: botTimeout}}
}

// Send sends a plain text to a chat. Its errors never hold the address: the token is in it.
func (b *Bot) Send(ctx context.Context, chatID, text string) error {
	body, err := json.Marshal(map[string]string{"chat_id": chatID, "text": text})
	if err != nil {
		return fmt.Errorf("encode a message: %w", err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, b.address, bytes.NewReader(body))
	if err != nil {
		return errors.New("the token of the Telegram bot does not fit into an address")
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := b.client.Do(request)
	if err != nil {
		var withAddress *url.Error
		if errors.As(err, &withAddress) {
			err = withAddress.Err
		}
		return fmt.Errorf("reach the Telegram API: %w", err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("the Telegram API answered HTTP %d", response.StatusCode)
	}
	return nil
}
