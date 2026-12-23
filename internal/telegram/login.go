package telegram

import (
	"context"
	"errors"
	"os"
	"time"

	"github.com/gotd/td/session"
	"github.com/gotd/td/telegram/auth"
	"github.com/gotd/td/tg"

	"github.com/bdumitrua/application-tracker-go/internal/mailing"
)

// connectTimeout is how long Telegram may take to answer at all; the person then types without a limit.
const connectTimeout = 30 * time.Second

var (
	errOutOfReach = errors.New("telegram недоступен, попробуйте позже")
	errNoUser     = errors.New("на этом номере нет аккаунта Telegram")
)

// Prompts ask the person who signs in.
type Prompts struct{ Phone, Code, Password func() (string, error) }

// person answers the questions of a sign-in.
type person struct{ Prompts }

func (p person) Phone(context.Context) (string, error)                  { return p.Prompts.Phone() }
func (p person) Password(context.Context) (string, error)               { return p.Prompts.Password() }
func (p person) Code(context.Context, *tg.AuthSentCode) (string, error) { return p.Prompts.Code() }
func (p person) SignUp(context.Context) (auth.UserInfo, error)          { return auth.UserInfo{}, errNoUser }

func (p person) AcceptTermsOfService(context.Context, tg.HelpTermsOfService) error {
	return errNoUser
}

// Login signs an account in to Telegram and returns who it is. A session that is alive stays; otherwise the new one
// replaces the file only when the sign-in is complete.
func (u *Users) Login(ctx context.Context, userID int64, prompts Prompts) (*mailing.Profile, error) {
	limited, cancel := context.WithTimeout(ctx, connectTimeout)
	found, err := u.Profile(limited, userID)
	cancel()
	var refused *mailing.TelegramError
	if err == nil || !errors.As(err, &refused) || !refused.IsRevoked {
		return found, explain(err)
	}

	storage := &session.StorageMemory{}
	client := u.client(storage)
	ctx, stop := context.WithCancelCause(ctx)
	defer stop(nil)
	connecting := time.AfterFunc(connectTimeout, func() { stop(errOutOfReach) })
	err = client.Run(ctx, func(ctx context.Context) (err error) {
		connecting.Stop()
		if err := auth.NewFlow(person{prompts}, auth.SendCodeOptions{}).Run(ctx, client.Auth()); err != nil {
			return err
		}
		found, err = profile(ctx, client.API())
		return err
	})
	if err != nil {
		if errors.Is(context.Cause(ctx), errOutOfReach) {
			return nil, errOutOfReach
		}
		return nil, explain(refusal(err))
	}
	signed, err := storage.LoadSession(ctx)
	if err != nil {
		return nil, err
	}
	// The chats of another Telegram user would be addressed wrongly
	return found, errors.Join(u.forget(hashesName(userID)), u.write(sessionName(userID), signed))
}

// Logout ends the session on Telegram and deletes it. While Telegram is out of reach it stays: a deleted file would
// leave a session nobody can end from here.
func (u *Users) Logout(ctx context.Context, userID int64) error {
	if _, err := u.root.Stat(sessionName(userID)); errors.Is(err, os.ErrNotExist) {
		return u.forget(hashesName(userID))
	}
	limited, cancel := context.WithTimeout(ctx, connectTimeout)
	defer cancel()
	err := u.request(limited, userID, func(ctx context.Context, api *tg.Client) error {
		_, err := api.AuthLogOut(ctx)
		return err
	})
	var refused *mailing.TelegramError
	if err != nil && (!errors.As(err, &refused) || !refused.IsRevoked) {
		return explain(err)
	}
	return u.forget(sessionName(userID), hashesName(userID))
}

// explain names what went wrong to the person at the terminal.
func explain(err error) error {
	if err == nil || errors.Is(err, errNoUser) {
		return err
	}
	var refused *mailing.TelegramError
	if !errors.As(err, &refused) {
		if errors.Is(err, context.DeadlineExceeded) {
			return errOutOfReach
		}
		return err
	}
	switch refused.Code {
	case "PHONE_NUMBER_INVALID":
		return errors.New("неверный номер телефона, нужен международный формат: +79990000000")
	case "PHONE_CODE_INVALID", "PHONE_CODE_EMPTY":
		return errors.New("неверный код")
	case "PHONE_CODE_EXPIRED":
		return errors.New("код устарел, войдите ещё раз")
	case "PASSWORD_HASH_INVALID":
		return errors.New("неверный пароль двухфакторной аутентификации")
	case "API_ID_INVALID":
		return errors.New("telegram не принял TRACKER_TELEGRAM_API_ID и TRACKER_TELEGRAM_API_HASH")
	}
	return errors.New("не удалось подключить аккаунт Telegram: " + refused.Reason())
}
