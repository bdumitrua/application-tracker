// Package cli holds the commands of the tracker binary.
package cli

import (
	"bufio"
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/netip"
	"os"
	"strconv"
	"strings"

	"golang.org/x/term"

	"github.com/bdumitrua/application-tracker-go/frontend"
	"github.com/bdumitrua/application-tracker-go/internal/app"
	"github.com/bdumitrua/application-tracker-go/internal/db"
	"github.com/bdumitrua/application-tracker-go/internal/mailing"
	"github.com/bdumitrua/application-tracker-go/internal/settings"
	"github.com/bdumitrua/application-tracker-go/internal/telegram"
)

const usage = `Трекер откликов.

  tracker serve                            запустить
  tracker user create <email>              создать пользователя (--generate: придумать пароль)
  tracker user password <email>            сменить пароль (--generate: придумать пароль)
  tracker user email <email> <новый>       сменить email
  tracker user list                        показать пользователей
  tracker telegram login <email>           подключить аккаунт Telegram для рассылок
  tracker telegram logout <email>          отключить аккаунт Telegram
  tracker reindex                          построить поисковый индекс заново
  tracker healthcheck                      проверить, что трекер отвечает
  tracker version                          показать версию

Флаги и переменные окружения:
  --data    TRACKER_DATA             папка с данными, по умолчанию ./data
  --listen  TRACKER_LISTEN           адрес и порт, по умолчанию 127.0.0.1:8080
            TRACKER_PUBLIC_URL       адрес, по которому трекер открывают в браузере
            TRACKER_TRUSTED_PROXIES  адреса прокси перед трекером, через запятую
            TRACKER_TELEGRAM_BOT_TOKEN  токен бота, который присылает напоминания
            TRACKER_TELEGRAM_API_ID     ключи Telegram API для рассылок, их выдаёт my.telegram.org
            TRACKER_TELEGRAM_API_HASH
`

// Env is what a command gets from the system.
type Env struct {
	In       io.Reader
	Out, Err io.Writer
	Getenv   func(name string) string
}

// errUsage asks to show how the commands are called.
var errUsage = errors.New("unknown command")

type command struct {
	Env
	input    *bufio.Reader
	args     []string
	data     string
	listen   string
	generate bool
}

// Run executes a command and returns the exit code of the process.
func Run(ctx context.Context, args []string, env Env) int {
	c := &command{Env: env, input: bufio.NewReader(env.In)}
	err := c.parse(args)
	if err == nil {
		err = c.run(ctx)
	}
	switch {
	case err == nil:
		return 0
	case errors.Is(err, errUsage):
		c.say(c.Err, usage)
		return 2
	default:
		c.say(c.Err, err.Error()+"\n")
		return 1
	}
}

// parse reads the flags, which may stand before, between or after the words of a command.
func (c *command) parse(args []string) error {
	flags := flag.NewFlagSet("tracker", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.StringVar(&c.data, "data", c.setting("TRACKER_DATA", "data"), "")
	flags.StringVar(&c.listen, "listen", c.setting("TRACKER_LISTEN", "127.0.0.1:8080"), "")
	flags.BoolVar(&c.generate, "generate", false, "")
	for {
		if err := flags.Parse(args); err != nil {
			return errUsage
		}
		if flags.NArg() == 0 {
			return nil
		}
		c.args = append(c.args, flags.Arg(0))
		args = flags.Args()[1:]
	}
}

func (c *command) run(ctx context.Context) error {
	name, rest := "", []string(nil)
	if len(c.args) > 0 {
		name, rest = c.args[0], c.args[1:]
	}
	switch {
	case name == "serve" && len(rest) == 0:
		return c.serve(ctx)
	case name == "user" && len(rest) > 0:
		return c.user(ctx, rest[0], rest[1:])
	case name == "telegram" && len(rest) == 2:
		return c.telegram(ctx, rest[0], rest[1])
	case name == "reindex" && len(rest) == 0:
		return c.reindex(ctx)
	case name == "healthcheck" && len(rest) == 0:
		return c.healthcheck(ctx)
	case name == "version" && len(rest) == 0:
		return c.version()
	default:
		return errUsage
	}
}

// open opens the instance in the data folder, creating the folder readable only by this user.
func (c *command) open(ctx context.Context) (*app.App, *sql.DB, error) {
	if err := os.MkdirAll(c.data, 0o700); err != nil {
		return nil, nil, fmt.Errorf("не удалось создать папку с данными: %w", err)
	}
	config, err := c.config()
	if err != nil {
		return nil, nil, err
	}
	conn, err := db.Open(ctx, c.data)
	if err != nil {
		return nil, nil, fmt.Errorf("не удалось открыть данные в %s: %w", c.data, err)
	}
	instance, err := app.New(config, conn)
	if err != nil {
		return nil, nil, errors.Join(err, conn.Close())
	}
	return instance, conn, nil
}

func (c *command) config() (app.Config, error) {
	ui, err := fs.Sub(frontend.Dist, "dist")
	if err != nil {
		return app.Config{}, fmt.Errorf("read the interface: %w", err)
	}
	proxies, err := prefixes(c.Getenv("TRACKER_TRUSTED_PROXIES"))
	if err != nil {
		return app.Config{}, err
	}
	var notifier settings.Notifier
	if token := c.Getenv("TRACKER_TELEGRAM_BOT_TOKEN"); token != "" {
		notifier = telegram.NewBot(telegram.BotAPI, token)
	}
	users, err := c.telegramUsers()
	if err != nil {
		return app.Config{}, err
	}
	var posts mailing.Telegram
	if users != nil {
		posts = users
	}
	return app.Config{
		Telegram:       posts,
		Notifier:       notifier,
		DataDir:        c.data,
		PublicURL:      c.setting("TRACKER_PUBLIC_URL", "http://"+c.localAddress()),
		TrustedProxies: proxies,
		UI:             ui,
	}, nil
}

// telegramUsers opens the Telegram users of the accounts, or returns nil without the keys of the Telegram API.
func (c *command) telegramUsers() (*telegram.Users, error) {
	id, hash := c.Getenv("TRACKER_TELEGRAM_API_ID"), c.Getenv("TRACKER_TELEGRAM_API_HASH")
	if id == "" && hash == "" {
		return nil, nil
	}
	number, err := strconv.Atoi(id)
	if err != nil || number <= 0 || hash == "" {
		return nil, errors.New("TRACKER_TELEGRAM_API_ID должен быть числом, TRACKER_TELEGRAM_API_HASH не должен быть пустым")
	}
	return telegram.NewUsers(number, hash, c.data)
}

// localAddress is where this machine reaches the instance; one that listens everywhere answers on localhost.
func (c *command) localAddress() string {
	host, port, err := net.SplitHostPort(c.listen)
	if err != nil {
		return c.listen
	}
	if ip, err := netip.ParseAddr(host); host == "" || (err == nil && ip.IsUnspecified()) {
		host = "127.0.0.1"
	}
	return net.JoinHostPort(host, port)
}

func prefixes(list string) ([]netip.Prefix, error) {
	var found []netip.Prefix
	for item := range strings.SplitSeq(list, ",") {
		if item = strings.TrimSpace(item); item == "" {
			continue
		}
		if ip, err := netip.ParseAddr(item); err == nil {
			found = append(found, netip.PrefixFrom(ip, ip.BitLen()))
			continue
		}
		prefix, err := netip.ParsePrefix(item)
		if err != nil {
			return nil, fmt.Errorf("TRACKER_TRUSTED_PROXIES: %q не адрес и не подсеть", item)
		}
		found = append(found, prefix)
	}
	return found, nil
}

func (c *command) setting(name, fallback string) string {
	if value := c.Getenv(name); value != "" {
		return value
	}
	return fallback
}

func (c *command) say(to io.Writer, text string) { _, _ = io.WriteString(to, text) }

// ask asks for a line that may be seen.
func (c *command) ask(prompt string) (string, error) {
	c.say(c.Err, prompt+": ")
	return c.line()
}

func (c *command) line() (string, error) {
	line, err := c.input.ReadString('\n')
	if errors.Is(err, io.EOF) && line != "" {
		err = nil
	}
	return strings.TrimRight(line, "\r\n"), err
}

// secret asks for a line without showing it on a terminal.
func (c *command) secret(prompt string) (string, error) {
	c.say(c.Err, prompt+": ")
	if file, ok := c.In.(*os.File); ok && term.IsTerminal(int(file.Fd())) {
		typed, err := term.ReadPassword(int(file.Fd()))
		c.say(c.Err, "\n")
		return string(typed), err
	}
	return c.line()
}
