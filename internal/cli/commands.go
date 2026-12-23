package cli

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/bdumitrua/application-tracker-go/internal/account"
	"github.com/bdumitrua/application-tracker-go/internal/search"
	"github.com/bdumitrua/application-tracker-go/internal/telegram"
	"github.com/bdumitrua/application-tracker-go/internal/version"
)

// stopTimeout is how long running requests may finish after a stop signal; Docker kills a container after 10 s.
const stopTimeout = 8 * time.Second

const errMismatch account.Refusal = "Пароли не совпадают"

func (c *command) serve(ctx context.Context) error {
	instance, conn, err := c.open(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()

	var listen net.ListenConfig
	listener, err := listen.Listen(ctx, "tcp", c.listen)
	if err != nil {
		return fmt.Errorf("не удалось занять адрес %s: %w", c.listen, err)
	}
	server := &http.Server{
		Handler:           instance.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}

	ctx, stop := context.WithCancel(ctx)
	var background sync.WaitGroup
	background.Go(func() { instance.Run(ctx) })
	failed := make(chan error, 1)
	go func() { failed <- server.Serve(listener) }()
	slog.Info("tracker started", "address", listener.Addr().String(), "version", version.Version)

	select {
	case err = <-failed:
	case <-ctx.Done():
		grace, cancel := context.WithTimeout(context.WithoutCancel(ctx), stopTimeout)
		err = server.Shutdown(grace)
		cancel()
	}
	stop()
	background.Wait()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serve: %w", err)
	}
	return nil
}

func (c *command) user(ctx context.Context, action string, args []string) error {
	wanted, ok := map[string]int{"create": 1, "password": 1, "email": 2, "list": 0}[action]
	if !ok || len(args) != wanted {
		return errUsage
	}
	instance, conn, err := c.open(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()
	accounts := instance.Accounts

	switch action {
	case "create":
		password, err := c.newPassword()
		if err != nil {
			return err
		}
		user, err := accounts.Create(ctx, args[0], password)
		if err != nil {
			return err
		}
		c.done("Создан пользователь "+user.Email, password)
	case "password":
		user, err := accounts.ByEmail(ctx, args[0])
		if err != nil {
			return err
		}
		password, err := c.newPassword()
		if err != nil {
			return err
		}
		if err := accounts.SetPassword(ctx, user.Email, password); err != nil {
			return err
		}
		c.done("Пароль изменён", password)
	case "email":
		if err := accounts.SetEmail(ctx, args[0], args[1]); err != nil {
			return err
		}
		c.say(c.Err, "Email изменён\n")
	case "list":
		users, err := accounts.List(ctx)
		if err != nil {
			return err
		}
		for _, user := range users {
			c.say(c.Out, user.Email+"\n")
		}
	}
	return nil
}

// done reports a change; a generated password is the only line of the standard output, so a script can read it.
func (c *command) done(message, password string) {
	c.say(c.Err, message+"\n")
	if c.generate {
		c.say(c.Out, password+"\n")
	}
}

// newPassword generates a password or asks for it twice. It is never an argument: that would stay in the shell history.
func (c *command) newPassword() (string, error) {
	if c.generate {
		return rand.Text(), nil
	}
	password, err := c.secret("Пароль")
	if err != nil {
		return "", fmt.Errorf("не удалось прочитать пароль: %w", err)
	}
	again, err := c.secret("Пароль ещё раз")
	if err != nil {
		return "", fmt.Errorf("не удалось прочитать пароль: %w", err)
	}
	if password != again {
		return "", errMismatch
	}
	return password, nil
}

// telegram connects an account to a Telegram user, or disconnects it. A running server sees the change by itself.
func (c *command) telegram(ctx context.Context, action, email string) error {
	if action != "login" && action != "logout" {
		return errUsage
	}
	instance, conn, err := c.open(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()
	user, err := instance.Accounts.ByEmail(ctx, email)
	if err != nil {
		return err
	}
	users, err := c.telegramUsers()
	if err != nil {
		return err
	}
	if users == nil {
		return errors.New("задайте TRACKER_TELEGRAM_API_ID и TRACKER_TELEGRAM_API_HASH, их выдаёт my.telegram.org")
	}
	if action == "logout" {
		if err := users.Logout(ctx, user.ID); err != nil {
			return err
		}
		if err := instance.Mailings.Disconnect(ctx, user.ID); err != nil {
			return err
		}
		c.say(c.Err, "Аккаунт Telegram отключён\n")
		return nil
	}
	c.say(c.Err, "Подключаюсь к Telegram…\n")
	profile, err := users.Login(ctx, user.ID, telegram.Prompts{
		Phone: func() (string, error) { return c.ask("Номер телефона Telegram") },
		Code:  func() (string, error) { return c.secret("Код Telegram") },
		Password: func() (string, error) {
			return c.secret("Пароль двухфакторной аутентификации Telegram")
		},
	})
	if err != nil {
		return err
	}
	if err := instance.Mailings.Connect(ctx, user.ID, profile); err != nil {
		return err
	}
	c.say(c.Err, "Аккаунт Telegram подключён\n")
	return nil
}

func (c *command) healthcheck(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+c.localAddress()+"/api/health", nil)
	if err != nil {
		return fmt.Errorf("check: %w", err)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return fmt.Errorf("трекер не отвечает: %w", err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusNoContent {
		return fmt.Errorf("трекер ответил %s", response.Status)
	}
	return nil
}

func (c *command) version() error {
	c.say(c.Out, version.Version+"\n")
	return nil
}

func (c *command) reindex(ctx context.Context) error {
	_, conn, err := c.open(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()
	applications, companies, err := search.Rebuild(ctx, conn)
	if err != nil {
		return fmt.Errorf("не удалось построить индекс: %w", err)
	}
	_, err = fmt.Fprintf(c.Out, "В индексе: откликов %d, компаний %d\n", applications, companies)
	return err
}
