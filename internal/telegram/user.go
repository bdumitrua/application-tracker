package telegram

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/gotd/td/session"
	"github.com/gotd/td/telegram"
	"github.com/gotd/td/tg"
	"github.com/gotd/td/tgerr"

	"github.com/bdumitrua/application-tracker-go/internal/mailing"
	"github.com/bdumitrua/application-tracker-go/internal/version"
)

// Dir is the folder of the Telegram sessions inside the data folder.
const Dir = "telegram"

const (
	readTimeout   = 20 * time.Second
	deleteTimeout = 15 * time.Second
)

// Users acts as the Telegram users of the accounts. Each has a session file of its own. Every request opens the session
// anew, so a login or a logout of another process counts at once.
type Users struct {
	id   int
	hash string
	root *os.Root
	// connect runs work as the Telegram user of an account; tests replace it.
	connect func(ctx context.Context, userID int64, work func(ctx context.Context, api *tg.Client) error) error
	// tune changes the options of the library; only tests set it, to reach a server of their own.
	tune func(options *telegram.Options)
}

// NewUsers returns the Telegram users with sessions in the data folder; id and hash are the keys of the Telegram API.
func NewUsers(id int, hash, dataDir string) (*Users, error) {
	dir := filepath.Join(dataDir, Dir)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("create the folder of Telegram sessions: %w", err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, fmt.Errorf("open the folder of Telegram sessions: %w", err)
	}
	u := &Users{id: id, hash: hash, root: root}
	u.connect = u.open
	return u, nil
}

func sessionName(userID int64) string { return strconv.FormatInt(userID, 10) + ".session" }

func (u *Users) client(storage telegram.SessionStorage) *telegram.Client {
	drops := &atomic.Int64{}
	options := telegram.Options{
		SessionStorage: storage, NoUpdates: true,
		// The list of active sessions in Telegram shows it
		Device: telegram.DeviceConfig{DeviceModel: "Application tracker", AppVersion: version.Version},
		OnDead: func(error) { drops.Add(1) },
		Middlewares: []telegram.Middleware{telegram.MiddlewareFunc(func(next tg.Invoker) telegram.InvokeFunc {
			return doubtRepeatedPosts(drops, next)
		})},
	}
	if u.tune != nil {
		u.tune(&options)
	}
	return telegram.NewClient(u.id, u.hash, options)
}

func (u *Users) open(ctx context.Context, userID int64, work func(ctx context.Context, api *tg.Client) error) error {
	stored, err := u.root.ReadFile(sessionName(userID))
	if errors.Is(err, os.ErrNotExist) {
		return &mailing.TelegramError{Code: "SESSION_MISSING", IsRevoked: true}
	}
	if err != nil {
		return fmt.Errorf("read a Telegram session: %w", err)
	}
	file := &sessionFile{users: u, name: sessionName(userID), known: stored}
	if _, err := (&session.Loader{Storage: file}).Load(ctx); err != nil {
		// Nothing can use or end such a session: only a new login helps
		slog.WarnContext(ctx, "a Telegram session file is damaged", "account", userID, "error", err)
		return &mailing.TelegramError{Code: "SESSION_DAMAGED", IsRevoked: true}
	}
	client := u.client(file)
	return run(ctx, client, func(ctx context.Context) error { return work(ctx, client.API()) })
}

// run connects a client and does work through it. The library returns nil once ctx has ended, even when work failed or
// never began: such a result must not look like a success. The connection has its own, shorter limit.
func run(ctx context.Context, client *telegram.Client, work func(ctx context.Context) error) error {
	ctx, stop := context.WithCancelCause(ctx)
	defer stop(nil)
	connecting := time.AfterFunc(connectTimeout, func() { stop(errOutOfReach) })
	defer connecting.Stop()
	var failure error
	isDone := false
	err := client.Run(ctx, func(ctx context.Context) error {
		connecting.Stop()
		failure = work(ctx)
		isDone = failure == nil
		return failure
	})
	switch {
	case isDone:
		return nil
	case err != nil:
		return err
	case failure != nil:
		return failure
	case ctx.Err() != nil:
		return context.Cause(ctx)
	default:
		return errors.New("the connection to Telegram was closed")
	}
}

// request runs work as the Telegram user of an account and names what Telegram refused.
func (u *Users) request(ctx context.Context, userID int64, work func(ctx context.Context, api *tg.Client) error) error {
	return refusal(u.connect(ctx, userID, work))
}

// refusal turns an answer of Telegram into the error of the mailings; any other error stays as it is.
func refusal(err error) error {
	answer, ok := tgerr.As(err)
	if !ok {
		return err
	}
	refused := &mailing.TelegramError{Code: answer.Type}
	if strings.Contains(answer.Type, "WAIT") {
		refused.Wait = time.Duration(answer.Argument) * time.Second
	}
	refused.IsRevoked = (answer.Code == 401 && answer.Type != "SESSION_PASSWORD_NEEDED") ||
		answer.IsOneOf("AUTH_KEY_DUPLICATED", "AUTH_KEY_UNREGISTERED", "SESSION_REVOKED", "SESSION_EXPIRED", "USER_DEACTIVATED")
	return refused
}

// sessionFile is the session of one request. Another process may have signed in or out since it was read; then the file
// is not touched.
type sessionFile struct {
	users *Users
	name  string
	known []byte
}

// LoadSession returns the session as it was when the request began.
func (f *sessionFile) LoadSession(context.Context) ([]byte, error) { return f.known, nil }

// StoreSession keeps what Telegram changed in the session.
func (f *sessionFile) StoreSession(_ context.Context, data []byte) error {
	current, err := f.users.root.ReadFile(f.name)
	if errors.Is(err, os.ErrNotExist) || (err == nil && !bytes.Equal(current, f.known)) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read a Telegram session: %w", err)
	}
	if err := f.users.write(f.name, data); err != nil {
		return err
	}
	f.known = bytes.Clone(data)
	return nil
}

var _ session.Storage = (*sessionFile)(nil)

// write replaces a file at once: a stop or a power cut in between leaves the old one. Only this user may read it.
func (u *Users) write(name string, data []byte) error {
	draft := name + "." + rand.Text() + ".new"
	file, err := u.root.OpenFile(draft, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err == nil {
		_, err = file.Write(data)
		err = errors.Join(err, file.Sync(), file.Close())
	}
	if err == nil {
		err = u.root.Rename(draft, name)
	}
	if err != nil {
		return fmt.Errorf("save a Telegram session: %w", errors.Join(err, u.forget(draft)))
	}
	return nil
}

func (u *Users) forget(names ...string) error {
	for _, name := range names {
		if err := u.root.Remove(name); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("delete a Telegram session: %w", err)
		}
	}
	return nil
}

// Profile asks Telegram who the user of an account is.
func (u *Users) Profile(ctx context.Context, userID int64) (*mailing.Profile, error) {
	var found *mailing.Profile
	err := u.request(ctx, userID, func(ctx context.Context, api *tg.Client) (err error) {
		found, err = profile(ctx, api)
		return err
	})
	return found, err
}

func profile(ctx context.Context, api *tg.Client) (*mailing.Profile, error) {
	users, err := api.UsersGetUsers(ctx, []tg.InputUserClass{&tg.InputUserSelf{}})
	if err != nil {
		return nil, err
	}
	for _, one := range users {
		if user, ok := one.(*tg.User); ok {
			return &mailing.Profile{
				ID: user.ID, Name: optional(strings.TrimSpace(user.FirstName + " " + user.LastName)), Username: optional(publicName(user.Username, user.Usernames)),
			}, nil
		}
	}
	return nil, errors.New("telegram did not tell who the user is")
}

func optional(text string) *string {
	if text == "" {
		return nil
	}
	return &text
}

// publicName is the first public name: a chat with several has them only in the list.
func publicName(single string, all []tg.Username) string {
	if single != "" {
		return single
	}
	for _, one := range all {
		if one.Active {
			return one.Username
		}
	}
	return ""
}
