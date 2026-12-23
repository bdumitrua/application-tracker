package cli_test

import (
	"bytes"
	"context"
	"io"
	"net"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bdumitrua/application-tracker-go/internal/cli"
)

type result struct {
	code     int
	out, err string
}

func run(ctx context.Context, input string, args ...string) result {
	return runWith(ctx, nil, input, args...)
}

// runWith runs a command with settings of the environment.
func runWith(ctx context.Context, settings map[string]string, input string, args ...string) result {
	var out, errs bytes.Buffer
	code := cli.Run(ctx, args, cli.Env{
		In: strings.NewReader(input), Out: &out, Err: &errs, Getenv: func(name string) string { return settings[name] },
	})
	return result{code, out.String(), errs.String()}
}

// start serves dir on a free port until the test ends and returns the address.
func start(t *testing.T, dir string) string {
	t.Helper()
	var config net.ListenConfig
	listener, err := config.Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("find a port: %v", err)
	}
	address := listener.Addr().String()
	if err := listener.Close(); err != nil {
		t.Fatalf("free the port: %v", err)
	}
	ctx, stop := context.WithCancel(context.Background())
	stopped := make(chan result, 1)
	go func() { stopped <- run(ctx, "", "serve", "--data", dir, "--listen", address) }()
	t.Cleanup(func() {
		stop()
		if got := <-stopped; got.code != 0 {
			t.Errorf("serve ended with %d: %s", got.code, got.err)
		}
	})
	for range 100 {
		if run(context.Background(), "", "healthcheck", "--listen", address).code == 0 {
			return address
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("the instance did not start")
	return ""
}

func signIn(t *testing.T, address, email, password string) int {
	t.Helper()
	body := strings.NewReader(`{"email":"` + email + `","password":"` + password + `"}`)
	request, err := http.NewRequestWithContext(context.Background(), http.MethodPost, "http://"+address+"/api/login", body)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("sign in: %v", err)
	}
	defer func() { _ = response.Body.Close() }()
	_, _ = io.Copy(io.Discard, response.Body)
	return response.StatusCode
}

func TestINST_4_ServesFromOneFolderAndAGeneratedPasswordSignsIn(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "new", "data")
	created := run(context.Background(), "", "user", "create", "You@example.com", "--generate", "--data", dir)
	password := strings.TrimSuffix(created.out, "\n")
	if created.code != 0 || len(password) < 20 || strings.ContainsAny(password, " \n") {
		t.Fatalf("create = %+v, want one line with a password", created)
	}
	address := start(t, dir)
	if got := signIn(t, address, "you@example.com", password); got != http.StatusOK {
		t.Fatalf("sign in = %d, want 200", got)
	}
}

func TestAUTH_9_PasswordsAreTypedTwice(t *testing.T) {
	dir := t.TempDir()
	if got := run(context.Background(), "12345678\n87654321\n", "user", "create", "you@example.com", "--data", dir); got.code != 1 ||
		!strings.Contains(got.err, "Пароли не совпадают") {
		t.Fatalf("different passwords = %+v", got)
	}
	if got := run(context.Background(), "", "user", "list", "--data", dir); got.out != "" {
		t.Fatalf("accounts = %q, want none", got.out)
	}
	if got := run(context.Background(), "12345678\n12345678\n", "user", "create", "you@example.com", "--data", dir); got.code != 0 ||
		got.out != "" {
		t.Fatalf("equal passwords = %+v, want success and no output", got)
	}
	if got := run(context.Background(), "", "user", "create", "you@example.com", "--generate", "--data", dir); got.code != 1 ||
		!strings.Contains(got.err, "Такой email уже занят") {
		t.Fatalf("taken email = %+v", got)
	}
}

func TestAUTH_9_PasswordAndEmailAreChanged(t *testing.T) {
	dir := t.TempDir()
	ctx := context.Background()
	run(ctx, "", "user", "create", "old@example.com", "--generate", "--data", dir)
	changed := run(ctx, "", "user", "password", "old@example.com", "--generate", "--data", dir)
	if got := run(ctx, "", "user", "email", "old@example.com", "new@example.com", "--data", dir); got.code != 0 {
		t.Fatalf("email = %+v", got)
	}
	if got := run(ctx, "", "user", "list", "--data", dir); got.out != "new@example.com\n" {
		t.Fatalf("accounts = %q", got.out)
	}
	if got := run(ctx, "", "user", "password", "old@example.com", "--generate", "--data", dir); got.code != 1 ||
		!strings.Contains(got.err, "Пользователь не найден") {
		t.Fatalf("unknown email = %+v", got)
	}
	if got := signIn(t, start(t, dir), "new@example.com", strings.TrimSpace(changed.out)); got != http.StatusOK {
		t.Fatalf("sign in = %d, want 200", got)
	}
}

func TestAUTH_12_TelegramCommandsNeedAnAccountAndTheKeys(t *testing.T) {
	dir, ctx := t.TempDir(), context.Background()
	run(ctx, "", "user", "create", "you@example.com", "--generate", "--data", dir)
	keys := map[string]string{"TRACKER_TELEGRAM_API_ID": "1", "TRACKER_TELEGRAM_API_HASH": "hash"}
	for name, test := range map[string]struct {
		settings map[string]string
		args     []string
		code     int
		want     string
	}{
		"unknown account":   {keys, []string{"login", "other@example.com"}, 1, "Пользователь не найден"},
		"no keys":           {nil, []string{"login", "you@example.com"}, 1, "задайте TRACKER_TELEGRAM_API_ID"},
		"a wrong key":       {map[string]string{"TRACKER_TELEGRAM_API_ID": "x"}, []string{"login", "you@example.com"}, 1, "должен быть числом"},
		"nothing to forget": {keys, []string{"logout", "you@example.com"}, 0, "Аккаунт Telegram отключён"},
		"unknown action":    {keys, []string{"status", "you@example.com"}, 2, "tracker telegram login"},
	} {
		t.Run(name, func(t *testing.T) {
			got := runWith(ctx, test.settings, "", append([]string{"telegram", "--data", dir}, test.args...)...)
			if got.code != test.code || !strings.Contains(got.err, test.want) {
				t.Fatalf("result = %+v, want %d and %q", got, test.code, test.want)
			}
		})
	}
}

func TestSRCH_8_ReindexSaysWhatIsInTheIndex(t *testing.T) {
	got := run(context.Background(), "", "reindex", "--data", t.TempDir())
	if want := "В индексе: откликов 0, компаний 0\n"; got.code != 0 || got.out != want {
		t.Fatalf("reindex = %+v, want %q", got, want)
	}
}

func TestUnknownCommandShowsTheUsage(t *testing.T) {
	for _, args := range [][]string{nil, {"srve"}, {"user"}, {"user", "create"}, {"serve", "now"}, {"serve", "--port", "1"}} {
		if got := run(context.Background(), "", args...); got.code != 2 || !strings.Contains(got.err, "tracker serve") {
			t.Errorf("%v = %+v, want the usage", args, got)
		}
	}
}
