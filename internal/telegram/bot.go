// Package telegram talks to Telegram: a bot sends the reminders.
package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptrace"
	"net/url"
	"sync/atomic"
	"time"

	"github.com/bdumitrua/application-tracker-go/internal/settings"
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

// Send sends a plain text to a chat. Its errors never hold the address, the token is in it, and tell by
// settings.ErrUnanswered whether the message may have arrived.
func (b *Bot) Send(ctx context.Context, chatID, text string) error {
	body, err := json.Marshal(map[string]string{"chat_id": chatID, "text": text})
	if err != nil {
		return fmt.Errorf("encode a message: %w", err)
	}
	var written, answered atomic.Bool
	ctx = httptrace.WithClientTrace(ctx, &httptrace.ClientTrace{
		WroteRequest:         func(info httptrace.WroteRequestInfo) { written.Store(info.Err == nil) },
		GotFirstResponseByte: func() { answered.Store(true) },
	})
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, b.address, bytes.NewReader(body))
	if err != nil {
		return errors.New("the token of the Telegram bot does not fit into an address")
	}
	request.Header.Set("Content-Type", "application/json")
	// Messages are rare, and a connection kept since the last one may be dead: a message written into it is lost
	request.Close = true
	response, err := b.client.Do(request)
	if err != nil {
		var withAddress *url.Error
		if errors.As(err, &withAddress) {
			err = withAddress.Err
		}
		if written.Load() && !answered.Load() {
			err = fmt.Errorf("%w: %w", settings.ErrUnanswered, err)
		}
		return fmt.Errorf("reach the Telegram API: %w", err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("the Telegram API answered HTTP %d", response.StatusCode)
	}
	return nil
}
