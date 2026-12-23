// Package deploy_test runs the install script against stand-ins for Docker and the network tools.
package deploy_test

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

const password = "GENERATEDPASSWORD"

// tools are the only real commands the script finds; every other one it calls is a stand-in below.
var tools = []string{
	"awk", "cat", "chmod", "chown", "date", "dirname", "getconf", "grep", "gzip", "head", "id", "ls", "mkdir", "mktemp",
	"mv", "rm", "sed", "sort", "stat", "tail", "tar", "tr", "uname",
}

// stubs take their answers from files in $STATE: a missing file means the usual answer.
var stubs = map[string]string{
	"docker": `
echo "docker $*" >>"$STATE/calls"
case "$*" in
    info) if [ -e "$STATE/docker-down" ]; then cat "$STATE/docker-down" >&2; exit 1; fi ;;
    "ps "*) if [ -e "$STATE/other-install" ]; then cat "$STATE/other-install"; fi ;;
    "compose ps "*) if [ ! -e "$STATE/stopped" ]; then echo 0123456789ab; fi ;;
    "pull "*) if [ -e "$STATE/pull-fails" ]; then exit 1; fi ;;
    "compose up "*) if [ -e "$STATE/start-fails" ]; then exit 1; fi ;;
    "compose exec -T tracker /tracker user list") if [ -e "$STATE/users" ]; then cat "$STATE/users"; fi ;;
    "compose exec -T tracker /tracker user create --generate "*)
        shift 8
        if [ "$1" = refused@example.com ]; then echo "Неверный email" >&2; exit 1; fi
        echo "$1" >>"$STATE/users"
        echo "Создан пользователь $1" >&2
        echo ` + password + ` ;;
esac`,
	"ip": `
echo "1: lo    inet 127.0.0.1/8 scope host lo"
echo "2: eth0    inet 192.168.1.10/24 brd 192.168.1.255 scope global eth0"
echo "2: eth0    inet 203.0.113.5/24 scope global eth0"
echo "3: docker0    inet 172.17.0.1/16 scope global docker0"
echo "4: tailscale0    inet 100.64.0.7/32 scope global tailscale0"`,
	"ss": `if [ -e "$STATE/ports" ]; then cat "$STATE/ports"; fi`,
	"getent": `
case "$*" in
    "hosts 100.64.0.7") echo "100.64.0.7 box.example.ts.net" ;;
    "ahostsv4 box.example.ts.net") echo "100.64.0.7 STREAM box.example.ts.net" ;;
    "ahosts tracker.example.com") echo "203.0.113.5 STREAM tracker.example.com" ;;
    "ahosts elsewhere.example.com") echo "198.51.100.9 STREAM elsewhere.example.com" ;;
    *) exit 2 ;;
esac`,
	"df":    `echo "Filesystem 1024-blocks Used Available Capacity Mounted"; echo "${DISK:-/dev/sda1} 1 1 1 1% /"`,
	"curl":  `exit 0`,
	"sleep": `exit 0`,
}

type machine struct {
	t                *testing.T
	bin, state, home string
	version          string
}

func newMachine(t *testing.T) *machine {
	t.Helper()
	root := t.TempDir()
	m := &machine{
		t: t, bin: filepath.Join(root, "bin"), state: filepath.Join(root, "state"), home: filepath.Join(root, "home"),
		version: "1.0.0",
	}
	for _, dir := range []string{m.bin, m.state, m.home} {
		if err := os.Mkdir(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	for _, tool := range tools {
		path, err := exec.LookPath(tool)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(path, filepath.Join(m.bin, tool)); err != nil {
			t.Fatal(err)
		}
	}
	for name, body := range stubs {
		if err := os.WriteFile(filepath.Join(m.bin, name), []byte("#!/bin/sh\n"+body+"\n"), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	return m
}

func (m *machine) set(name, content string) {
	m.t.Helper()
	if err := os.WriteFile(filepath.Join(m.state, name), []byte(content), 0o600); err != nil {
		m.t.Fatal(err)
	}
}

func (m *machine) unset(name string) {
	m.t.Helper()
	if err := os.Remove(filepath.Join(m.state, name)); err != nil {
		m.t.Fatal(err)
	}
}

func (m *machine) dir() string { return filepath.Join(m.home, "application-tracker") }

func (m *machine) file(name string) string {
	m.t.Helper()
	content, err := os.ReadFile(filepath.Join(m.dir(), name))
	if err != nil {
		m.t.Fatal(err)
	}
	return string(content)
}

func (m *machine) calls() string {
	content, _ := os.ReadFile(filepath.Join(m.state, "calls"))
	return string(content)
}

// run executes the script of a release without a terminal, with the answers on standard input.
func (m *machine) run(answers ...string) (output string, ok bool) {
	m.t.Helper()
	return m.script("install.sh", answers...)
}

func (m *machine) script(name string, answers ...string) (output string, ok bool) {
	m.t.Helper()
	source, err := os.ReadFile(name)
	if err != nil {
		m.t.Fatal(err)
	}
	script := filepath.Join(m.state, name)
	released := strings.Replace(string(source), "@VERSION@", m.version, 1)
	if err := os.WriteFile(script, []byte(released), 0o600); err != nil {
		m.t.Fatal(err)
	}
	cmd := exec.CommandContext(m.t.Context(), "/bin/sh", script)
	cmd.Dir = m.home
	cmd.Env = []string{"PATH=" + m.bin, "HOME=" + m.home, "STATE=" + m.state}
	cmd.Stdin = strings.NewReader(strings.Join(answers, "\n") + "\n")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	out, err := cmd.CombinedOutput()
	return string(out), err == nil
}

// install answers the questions for the home network address and the default folder and port.
func (m *machine) install() {
	m.t.Helper()
	if out, ok := m.run("", "2", "1", "", "you@example.com", ""); !ok {
		m.t.Fatalf("install failed:\n%s", out)
	}
}

func contains(t *testing.T, text string, parts ...string) {
	t.Helper()
	for _, part := range parts {
		if !strings.Contains(text, part) {
			t.Errorf("no %q in:\n%s", part, text)
		}
	}
}

func TestINST_1_InstallsAtAPrivateAddress(t *testing.T) {
	m := newMachine(t)
	out, ok := m.run("", "2", "1", "8090", "You@Example.com", "")
	if !ok {
		t.Fatal(out)
	}
	contains(t, out, "1) 192.168.1.10 (eth0)", "2) 100.64.0.7 (tailscale0)", "3) box.example.ts.net (tailscale0)",
		"http://192.168.1.10:8090", "you@example.com")
	if strings.Contains(out, "172.17.0.1") || strings.Contains(out, "203.0.113.5") {
		t.Errorf("offers a Docker or a public address:\n%s", out)
	}
	if count := strings.Count(out, password); count != 1 {
		t.Errorf("the password is printed %d times", count)
	}
	contains(t, m.file("compose.yaml"), "image: ghcr.io/bdumitrua/application-tracker:1.0.0\n",
		`ports: ["192.168.1.10:8090:8080"]`, "TRACKER_PUBLIC_URL: http://192.168.1.10:8090\n", "./data:/data")
	contains(t, m.calls(), "user create --generate you@example.com")
	for name, mode := range map[string]os.FileMode{"tracker.env": 0o600, "data": 0o700, "tracker": 0o755} {
		info, err := os.Stat(filepath.Join(m.dir(), name))
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != mode {
			t.Errorf("%s has mode %o, want %o", name, info.Mode().Perm(), mode)
		}
	}
}

func TestINST_1_InstallsAtATailnetName(t *testing.T) {
	m := newMachine(t)
	if out, ok := m.run("", "2", "box.example.ts.net", "80", "you@example.com", ""); !ok {
		t.Fatal(out)
	}
	contains(t, m.file("compose.yaml"), `ports: ["100.64.0.7:80:8080"]`,
		"TRACKER_PUBLIC_URL: http://box.example.ts.net\n")
}

func TestINST_1_InstallsAtADomain(t *testing.T) {
	m := newMachine(t)
	out, ok := m.run("", "1", "tracker.example.com", "you@example.com", "")
	if !ok {
		t.Fatal(out)
	}
	contains(t, out, "https://tracker.example.com", password)
	compose := m.file("compose.yaml")
	contains(t, compose, "TRACKER_PUBLIC_URL: https://tracker.example.com\n", "TRACKER_TRUSTED_PROXIES:",
		`ports: ["80:80", "443:443"]`)
	if strings.Contains(compose, ":8080\"") {
		t.Errorf("the tracker itself is published:\n%s", compose)
	}
	contains(t, m.file("Caddyfile"), "tracker.example.com {", "reverse_proxy tracker:8080", "max_size 25MiB")
}

func TestINST_1_AsksAgainWhenTheTrackerRefusesTheEmail(t *testing.T) {
	m := newMachine(t)
	out, ok := m.run("", "2", "1", "", "refused@example.com", "", "you@example.com")
	if !ok {
		t.Fatal(out)
	}
	contains(t, out, "не принял email refused@example.com", "Email   you@example.com")
}

func TestINST_2_UpgradesAnInstalledTracker(t *testing.T) {
	m := newMachine(t)
	m.install()
	settings := filepath.Join(m.dir(), "tracker.env")
	if err := os.WriteFile(settings, []byte("TRACKER_TELEGRAM_BOT_TOKEN=mine\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	before := m.file("compose.yaml")

	m.version = "1.1.0"
	out, ok := m.run("", "")
	if !ok {
		t.Fatal(out)
	}
	contains(t, out, "application-tracker:1.0.0", "application-tracker:1.1.0", "Трекер работает")
	if want := strings.Replace(before, ":1.0.0\n", ":1.1.0\n", 1); m.file("compose.yaml") != want {
		t.Errorf("compose.yaml changed beyond the image:\n%s", m.file("compose.yaml"))
	}
	if got := m.file("tracker.env"); got != "TRACKER_TELEGRAM_BOT_TOKEN=mine\n" {
		t.Errorf("tracker.env was rewritten: %q", got)
	}
	if count := strings.Count(m.calls(), "user create"); count != 1 {
		t.Errorf("%d accounts were created", count)
	}
	if strings.Contains(out, password) {
		t.Errorf("a password is shown on an upgrade:\n%s", out)
	}
}

func TestINST_2_FailedDownloadKeepsTheInstalledVersion(t *testing.T) {
	m := newMachine(t)
	m.install()
	before := m.file("compose.yaml")
	m.version = "1.1.0"
	m.set("pull-fails", "")
	out, ok := m.run("", "")
	if ok {
		t.Fatal("the script succeeds without the image")
	}
	contains(t, out, "Не удалось скачать образ")
	if m.file("compose.yaml") != before {
		t.Error("compose.yaml names an image that was not downloaded")
	}
}

func TestINST_2_FinishesAnInstallThatDidNotStart(t *testing.T) {
	m := newMachine(t)
	m.set("start-fails", "")
	out, ok := m.run("", "2", "1", "", "you@example.com", "")
	if ok {
		t.Fatal("the script succeeds without a running tracker")
	}
	contains(t, out, "Трекер не запустился")

	m.unset("start-fails")
	out, ok = m.run("", "", "you@example.com")
	if !ok {
		t.Fatal(out)
	}
	contains(t, out, "http://192.168.1.10:8080", password)
	if count := strings.Count(m.calls(), "user create"); count != 1 {
		t.Errorf("%d accounts were created", count)
	}
}

func TestINST_3_LeavesNothingBehindWhenItCannotInstall(t *testing.T) {
	private := []string{"", "2", "1"}
	cases := map[string]struct {
		prepare func(m *machine)
		answers []string
		message string
	}{
		"no Docker": {
			prepare: func(m *machine) {
				if err := os.Remove(filepath.Join(m.bin, "docker")); err != nil {
					m.t.Fatal(err)
				}
			},
			message: "Docker не установлен",
		},
		"no access to Docker": {
			prepare: func(m *machine) { m.set("docker-down", "permission denied while trying to connect") },
			message: "нет доступа к Docker",
		},
		"Docker is stopped": {
			prepare: func(m *machine) { m.set("docker-down", "Cannot connect to the Docker daemon") },
			message: "Docker не запущен: Cannot connect",
		},
		"another install": {
			prepare: func(m *machine) { m.set("other-install", "/srv/tracker\n/srv/tracker\n") },
			answers: []string{""},
			message: "уже установлен на этой машине: /srv/tracker.",
		},
		"busy port": {
			prepare: func(m *machine) { m.set("ports", "LISTEN 0 128 0.0.0.0:8080 0.0.0.0:*\n") },
			answers: append(private, ""),
			message: "Порт 8080 на 192.168.1.10 занят",
		},
		"busy HTTPS port": {
			prepare: func(m *machine) { m.set("ports", "LISTEN 0 128 *:443 *:*\n") },
			answers: []string{"", "1", "tracker.example.com"},
			message: "Порт 443 на этой машине занят",
		},
		"domain without an address": {
			answers: []string{"", "1", "missing.example.com"},
			message: "У missing.example.com нет адреса",
		},
		"domain of another machine": {
			answers: []string{"", "1", "elsewhere.example.com", ""},
			message: "elsewhere.example.com ведёт на 198.51.100.9",
		},
		"public address": {
			answers: []string{"", "2", "203.0.113.5"},
			message: "203.0.113.5 это публичный адрес",
		},
		"address of another machine": {
			answers: []string{"", "2", "192.168.1.99"},
			message: "192.168.1.99 это не адрес этой машины",
		},
		"malformed email": {
			answers: append(private, "", "you@example"),
			message: "не похоже на email",
		},
		"failed download": {
			prepare: func(m *machine) { m.set("pull-fails", "") },
			answers: append(private, "", "you@example.com", ""),
			message: "Не удалось скачать образ",
		},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			m := newMachine(t)
			if test.prepare != nil {
				test.prepare(m)
			}
			out, ok := m.run(test.answers...)
			if ok {
				t.Fatalf("the script succeeds:\n%s", out)
			}
			contains(t, out, test.message)
			left, err := os.ReadDir(m.home)
			if err != nil {
				t.Fatal(err)
			}
			if len(left) != 0 {
				t.Errorf("left behind: %v", left)
			}
			if strings.Contains(m.calls(), "compose up") {
				t.Error("containers were started")
			}
		})
	}
}

func TestINST_3_KeepsAFolderWithOtherFiles(t *testing.T) {
	m := newMachine(t)
	if err := os.Mkdir(m.dir(), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(m.dir(), "compose.yaml"), []byte("services: {}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	out, _ := m.run("")
	contains(t, out, "не пуста")
	if got := m.file("compose.yaml"); got != "services: {}\n" {
		t.Errorf("someone else's compose.yaml was changed: %q", got)
	}
}

func TestINST_2_AnUpgradeKeepsTheOwnersServices(t *testing.T) {
	m := newMachine(t)
	m.install()
	changed := strings.Replace(m.file("compose.yaml"), "services:\n", "services:\n  backup:\n    image: example.com/backup:3\n", 1)
	if err := os.WriteFile(filepath.Join(m.dir(), "compose.yaml"), []byte(changed), 0o600); err != nil {
		t.Fatal(err)
	}
	m.set("other-install", m.dir()+"\n")
	m.version = "1.1.0"
	if out, ok := m.run("", ""); !ok {
		t.Fatal(out)
	}
	contains(t, m.file("compose.yaml"), "    image: example.com/backup:3\n", "    image: ghcr.io/bdumitrua/application-tracker:1.1.0\n")

	m.set("other-install", "/srv/tracker\n")
	out, ok := m.run("", "")
	if ok {
		t.Fatal("the containers of another install are replaced")
	}
	contains(t, out, "уже установлен на этой машине: /srv/tracker.")
}

func TestINST_3_AFailedWriteIsCleanedUp(t *testing.T) {
	m := newMachine(t)
	mv := filepath.Join(m.bin, "mv")
	original, err := os.Readlink(mv)
	if err != nil {
		t.Fatal(err)
	}
	replace := func(link string) {
		if err := errors.Join(os.Remove(mv), os.Symlink(link, mv)); err != nil {
			t.Fatal(err)
		}
	}
	replace("/bin/false")
	if out, ok := m.run("", "2", "1", "", "you@example.com", ""); ok {
		t.Fatalf("the script succeeds:\n%s", out)
	}
	if left, err := os.ReadDir(m.dir()); err != nil || len(left) != 0 {
		t.Fatalf("left behind: %v, %v", left, err)
	}
	replace(original)
	m.install()
}

func TestINST_2_SuggestsTheFolderOfTheInstalledTracker(t *testing.T) {
	m := newMachine(t)
	dir := filepath.Join(m.home, "elsewhere")
	if out, ok := m.run(dir, "2", "1", "", "you@example.com", ""); !ok {
		t.Fatalf("install failed:\n%s", out)
	}
	m.set("other-install", dir+"\n")
	m.version = "1.1.0"
	out, ok := m.run("", "")
	if !ok {
		t.Fatalf("upgrade failed:\n%s", out)
	}
	contains(t, out, "["+dir+"]", "Трекер работает")
	if _, err := os.Stat(m.dir()); !os.IsNotExist(err) {
		t.Errorf("a second install at %s: %v", m.dir(), err)
	}
}

func TestINST_8_ABackupHoldsTheWholeTracker(t *testing.T) {
	m := newMachine(t)
	m.install()
	m.set("other-install", m.dir()+"\n")
	if err := os.WriteFile(filepath.Join(m.dir(), "data", "tracker.db"), []byte("records"), 0o600); err != nil {
		t.Fatal(err)
	}
	m.unset("calls")
	out, ok := m.script("backup.sh")
	if !ok {
		t.Fatalf("backup failed:\n%s", out)
	}
	made := m.backups()
	if len(made) != 1 {
		t.Fatalf("backups = %v, want one", made)
	}
	contains(t, out, made[0])
	if info, err := os.Stat(made[0]); err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("the backup is open to others: %v, %v", info.Mode(), err)
	}
	restored := t.TempDir()
	if text, err := exec.CommandContext(t.Context(), "tar", "-xzf", made[0], "-C", restored).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, text)
	}
	for _, name := range []string{"data/tracker.db", "compose.yaml", "tracker.env"} {
		if _, err := os.Stat(filepath.Join(restored, name)); err != nil {
			t.Error(err)
		}
	}
	calls := m.calls()
	stopped, started := strings.Index(calls, "docker compose stop tracker"), strings.Index(calls, "docker compose start tracker")
	if stopped < 0 || started < stopped {
		t.Errorf("the tracker is not stopped for the backup and started after it:\n%s", calls)
	}
}

func TestINST_8_AFailedBackupStartsTheTrackerAgain(t *testing.T) {
	m := newMachine(t)
	m.install()
	m.set("other-install", m.dir()+"\n")
	if err := os.Rename(filepath.Join(m.dir(), "data"), filepath.Join(m.dir(), "moved")); err != nil {
		t.Fatal(err)
	}
	if out, ok := m.script("backup.sh"); ok {
		t.Fatalf("a backup without the data is a success:\n%s", out)
	}
	if made := m.backups(); len(made) != 0 {
		t.Errorf("half-made backups are left: %v", made)
	}
	contains(t, m.calls(), "docker compose start tracker")
}

func TestINST_8_AStoppedTrackerStaysStopped(t *testing.T) {
	m := newMachine(t)
	m.install()
	m.set("other-install", m.dir()+"\n")
	m.set("stopped", "")
	if out, ok := m.script("backup.sh"); !ok || len(m.backups()) != 1 {
		t.Fatalf("backup failed:\n%s", out)
	}
	if strings.Contains(m.calls(), "docker compose start") {
		t.Error("the backup started a tracker its owner had stopped")
	}
}

func TestINST_8_NoTrackerNoBackup(t *testing.T) {
	out, ok := newMachine(t).script("backup.sh")
	if ok {
		t.Fatal("a machine without a tracker got a backup")
	}
	contains(t, out, "не установлен")
}

// backups lists what the backup folder holds.
func (m *machine) backups() []string {
	m.t.Helper()
	made, err := filepath.Glob(filepath.Join(m.dir(), "backups", "*"))
	if err != nil {
		m.t.Fatal(err)
	}
	return made
}
