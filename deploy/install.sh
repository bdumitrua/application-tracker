#!/bin/sh
# Installs the tracker with Docker Compose, or upgrades an installed one, asking for what it needs:
#   curl -fsSL https://github.com/bdumitrua/application-tracker/releases/latest/download/install.sh | sh
# TRACKER_IMAGE installs an image built on this machine instead of a released one (make install).
set -eu

repository=bdumitrua/application-tracker
version='@VERSION@' # filled in by the release workflow
image=${TRACKER_IMAGE:-ghcr.io/$repository:$version}
docs=https://github.com/$repository/blob/main/docs
project=application-tracker-server
marker='# Written by the application-tracker installer.'

# setup_colors sets the escape sequences for bold and colors. They stay empty unless standard output is a terminal
# that shows them (https://no-color.org), so piped or logged output is plain text.
setup_colors() {
    bold='' red='' green='' yellow='' plain=''
    if [ -t 1 ] && [ -z "${NO_COLOR:-}" ] && [ "${TERM:-dumb}" != dumb ]; then
        esc=$(printf '\033')
        bold="${esc}[1m" red="${esc}[1;31m" green="${esc}[1;32m" yellow="${esc}[33m" plain="${esc}[0m"
    fi
}

say() {
    printf '%s\n' "$*"
}

# heading prints a line in bold; warn prints a problem with an answer or a risk in yellow.
heading() {
    printf '%s%s%s\n' "$bold" "$*" "$plain"
}

warn() {
    printf '%s%s%s\n' "$yellow" "$*" "$plain"
}

fail() {
    if [ -t 2 ]; then
        printf '%s%s%s\n' "$red" "$*" "$plain" >&2
    else
        printf '%s\n' "$*" >&2
    fi
    exit 1
}

# open_answers reads answers from the terminal, or from standard input when there is none. Run through a pipe,
# the shell has read the whole script before main starts, so standard input is then at its end.
open_answers() {
    if (exec 3</dev/tty) 2>/dev/null; then
        exec 3</dev/tty
    else
        exec 3<&0
    fi
}

# ask PROMPT DEFAULT sets answer to the trimmed reply, or to DEFAULT when the reply is empty.
ask() {
    if [ -n "$2" ]; then
        printf '%s%s%s [%s]: ' "$bold" "$1" "$plain" "$2"
    else
        printf '%s%s%s: ' "$bold" "$1" "$plain"
    fi
    if ! IFS= read -r answer <&3; then
        printf '\n'
        fail 'Установщик задаёт вопросы: скачайте его и запустите в терминале.'
    fi
    answer=$(printf '%s' "$answer" | sed 's/^[[:space:]]*//; s/[[:space:]]*$//')
    if [ -z "$answer" ]; then
        answer=$2
    fi
}

# confirm PROMPT DEFAULT asks a yes or no question; DEFAULT, y or n, answers an empty reply.
confirm() {
    while :; do
        if [ "$2" = y ]; then
            ask "$1 [Y/n]" ''
        else
            ask "$1 [y/N]" ''
        fi
        case "$answer" in
            '') [ "$2" = y ]; return ;;
            y|Y|yes|Yes|YES|д|Д|да|Да|ДА) return 0 ;;
            n|N|no|No|NO|н|Н|нет|Нет|НЕТ) return 1 ;;
        esac
    done
}

# valid_ipv4 accepts a dotted quad of decimal numbers 0-255 without leading zeros.
valid_ipv4() {
    rest=$1.
    octets=0
    while [ -n "$rest" ]; do
        octet=${rest%%.*}
        rest=${rest#*.}
        case "$octet" in
            [0-9]|[1-9][0-9]|1[0-9][0-9]|2[0-4][0-9]|25[0-5]) octets=$((octets + 1)) ;;
            *) return 1 ;;
        esac
    done
    [ "$octets" -eq 4 ]
}

# ipv4_class prints home (RFC 1918), tailnet (100.64.0.0/10), loopback or public for a valid IPv4 address.
ipv4_class() {
    IFS=. read -r a b _ _ <<EOF
$1
EOF
    if [ "$a" -eq 10 ] || { [ "$a" -eq 172 ] && [ "$b" -ge 16 ] && [ "$b" -le 31 ]; } ||
        { [ "$a" -eq 192 ] && [ "$b" -eq 168 ]; }; then
        echo home
    elif [ "$a" -eq 100 ] && [ "$b" -ge 64 ] && [ "$b" -le 127 ]; then
        echo tailnet
    elif [ "$a" -eq 127 ]; then
        echo loopback
    else
        echo public
    fi
}

# local_addresses prints "address interface" for each address of this machine, Docker's interfaces left out.
local_addresses() {
    ip -o addr show | awk '
        $2 ~ /^(docker|veth)/ { next }
        $2 ~ /^br-/ && length($2) == 15 && substr($2, 4) !~ /[^0-9a-f]/ { next }
        { split($4, parts, "/"); print parts[1], $2 }'
}

is_local() {
    local_addresses | awk -v want="$1" '$1 == want { found = 1 } END { exit !found }'
}

# tailnet_name prints the *.ts.net name of a Tailscale address of this machine, if a reverse lookup gives one:
# Tailscale's MagicDNS answers it.
tailnet_name() {
    getent hosts "$1" | awk '{
        for (i = 2; i <= NF; i++) {
            name = tolower($i)
            sub(/\.$/, "", name)
            if (name ~ /.\.ts\.net$/) { print name; exit }
        }
    }'
}

# port_free ADDRESS PORT holds when nothing listens on PORT at ADDRESS or at every address; an empty ADDRESS
# means any address.
port_free() {
    listening=$(ss -Hltn) || fail 'Не удалось узнать, какие порты заняты на этой машине.'
    printf '%s\n' "$listening" | awk -v want="$1" -v port="$2" '
        {
            n = split($4, parts, ":")
            host = substr($4, 1, length($4) - length(parts[n]) - 1)
            sub(/%.*/, "", host)
            if (parts[n] == port && (want == "" || host == want || host == "0.0.0.0" || host == "*" || host == "[::]"))
                busy = 1
        }
        END { exit busy }'
}

check_machine() {
    case "$image" in
        *:@*) fail 'Это заготовка установщика из репозитория: возьмите install.sh со страницы релизов или выполните make install.' ;;
    esac
    [ "$(uname -s)" = Linux ] || fail 'Установщик работает только на Linux.'
    machine=$(uname -m)
    case "$machine" in
        x86_64|amd64|aarch64|arm64) ;;
        *) fail "Нужна 64-битная система (amd64 или arm64), а это $machine." ;;
    esac
    for tool in ip ss getent getconf; do
        command -v "$tool" >/dev/null 2>&1 ||
            fail "Не найдена команда $tool: установите пакеты iproute2 и libc-bin (Debian, Ubuntu)."
    done
    if [ "$(getconf LONG_BIT)" = 32 ]; then
        fail 'Нужна 64-битная система: здесь на 64-битном ядре работают 32-битные программы.'
    fi
    command -v docker >/dev/null 2>&1 ||
        fail 'Docker не установлен. Установите Docker Engine с плагином Compose (https://docs.docker.com/engine/install/) и запустите установщик снова.'
    docker compose version >/dev/null 2>&1 ||
        fail 'Нет плагина Docker Compose. Установите его (https://docs.docker.com/compose/install/linux/) и запустите установщик снова.'
    if ! error=$(docker info 2>&1 >/dev/null); then
        case "$error" in
            *'permission denied'*)
                fail "У этого пользователя нет доступа к Docker. Выполните sudo usermod -aG docker $(id -un), войдите в систему заново и запустите установщик снова, или запустите его через sudo." ;;
            *) fail "Docker не запущен: $(printf '%s\n' "$error" | head -n 1)" ;;
        esac
    fi
}

# disk_ok DIRECTORY warns about an SD card or a network file system and asks whether to go on.
disk_ok() {
    device=$(df -P "$1" 2>/dev/null | awk 'NR == 2 { print $1 }')
    fs=$(stat -f -c %T "$1" 2>/dev/null || true)
    case "$device:$fs" in
        /dev/mmcblk*) where='на SD-карте: она изнашивается от постоянной записи' ;;
        *:nfs*|*:smb*|*:cifs) where="на сетевом диске ($fs): блокировки базы данных на нём ненадёжны" ;;
        *) return 0 ;;
    esac
    warn "$1 находится $where."
    confirm 'Всё равно установить сюда?' n
}

# installed_dirs prints the folder of every container of a tracker on this machine.
installed_dirs() {
    docker ps -a --filter "label=com.docker.compose.project=$project" \
        --format '{{.Label "com.docker.compose.project.working_dir"}}'
}

# is_install tells whether the directory holds an install of this script.
is_install() {
    [ -f "$1/compose.yaml" ] && [ "$(head -n 1 "$1/compose.yaml")" = "$marker" ]
}

# choose_dir sets dir, and existing to 1 when the directory holds an install. It suggests the folder of the tracker this
# machine already has.
choose_dir() {
    home=${HOME:-/root}
    if [ "$(id -u)" -eq 0 ] && [ -n "${SUDO_USER:-}" ] && [ "$SUDO_USER" != root ]; then
        home=$(getent passwd "$SUDO_USER" | awk -F: '{ print $6 }')
        home=${home:-${HOME:-/root}}
    fi
    suggested=$(installed_dirs | head -n 1)
    if ! is_install "$suggested"; then
        suggested=$home/application-tracker
    fi
    while :; do
        ask 'Папка для трекера' "$suggested"
        case "$answer" in
            \~) dir=$home ;;
            \~/*) dir=$home/${answer#??} ;;
            /*) dir=$answer ;;
            *) dir=$PWD/$answer ;;
        esac
        dir=${dir%/}
        if [ -z "$dir" ]; then
            warn 'Выберите папку, а не корень диска.'
            continue
        fi
        case "$dir/" in
            */./*|*/../*|*//*)
                warn 'Введите путь без ".", ".." и "//".'
                continue ;;
        esac
        if is_install "$dir"; then
            existing=1
            return
        fi
        parent=$dir
        while [ ! -e "$parent" ]; do
            parent=$(dirname "$parent")
        done
        if [ ! -d "$parent" ]; then
            warn "$parent это файл. Выберите папку."
            continue
        fi
        if [ ! -w "$parent" ] || [ ! -x "$parent" ]; then
            warn "Нет прав на запись в $parent. Выберите другую папку или запустите установщик через sudo."
            continue
        fi
        if [ -d "$dir" ]; then
            if ! listing=$(ls -A "$dir" 2>/dev/null); then
                warn "Нет прав на чтение $dir. Выберите другую папку или запустите установщик через sudo."
                continue
            fi
            if [ -n "$listing" ]; then
                warn "$dir не пуста. Выберите пустую или новую папку."
                continue
            fi
        fi
        if disk_ok "$parent"; then
            existing=0
            return
        fi
    done
}

# check_other_install stops the script while the containers of an install in another folder exist: both would share the
# Compose project, and starting this one would replace them.
check_other_install() {
    other=$(installed_dirs) || fail 'Не удалось получить список контейнеров.'
    here=$dir
    if [ -d "$dir" ]; then
        here=$(cd "$dir" && pwd -P)
    fi
    other=$(printf '%s\n' "$other" | awk -v dir="$dir" -v here="$here" '$0 != "" && $0 != dir && $0 != here { print; exit }')
    if [ -n "$other" ]; then
        fail "Трекер уже установлен на этой машине: $other. Чтобы обновить его, запустите установщик снова и укажите эту папку. Чтобы убрать его контейнеры: docker compose -p $project down"
    fi
}

choose_mode() {
    say ''
    heading 'Как вы будете открывать трекер?'
    say '  1) По домену через HTTPS (сервер в интернете)'
    say '  2) По адресу в частной сети: домашняя сеть, Tailscale, WireGuard и подобные'
    while :; do
        ask 'Введите 1 или 2' ''
        case "$answer" in
            1) mode=domain; return ;;
            2) mode=private; return ;;
        esac
    done
}

choose_domain() {
    while :; do
        ask 'Домен, например tracker.example.com' ''
        domain=$(printf '%s' "$answer" | tr '[:upper:]' '[:lower:]')
        case "$domain" in
            ''|*[!a-z0-9.-]*|.*|*.|*..*|-*|*-.*|*.-*)
                warn 'Введите домен из латинских букв, цифр, точек и дефисов.'
                continue ;;
            *.*) ;;
            *)
                warn 'Введите домен целиком, с точкой.'
                continue ;;
        esac
        case "${domain##*.}" in
            *[!0-9]*) ;;
            *)
                warn 'Введите домен, а не IP-адрес. Без домена подойдёт адрес в частной сети.'
                continue ;;
        esac
        addresses=$(getent ahosts "$domain" | awk '{ print $1 }' | sort -u)
        if [ -z "$addresses" ]; then
            warn "У $domain нет адреса. Направьте его запись A или AAAA на эту машину и введите домен снова."
            continue
        fi
        here=0
        for address in $addresses; do
            if is_local "$address"; then
                here=1
            fi
        done
        if [ "$here" -eq 0 ]; then
            warn "$domain ведёт на $(printf '%s' "$addresses" | tr '\n' ' '), а это не адрес этой машины. Так и должно быть, если она стоит за роутером, который передаёт ей порты 80 и 443."
            if ! confirm 'Продолжить?' n; then
                continue
            fi
        fi
        break
    done
    for port in 80 443; do
        port_free '' "$port" ||
            fail "Порт $port на этой машине занят, возможно, другим веб-сервером. Для HTTPS нужны порты 80 и 443: освободите их и запустите установщик снова."
    done
    url=https://$domain
}

choose_private() {
    candidates=$(local_addresses | while read -r address iface; do
        valid_ipv4 "$address" || continue
        case "$(ipv4_class "$address")" in
            home) printf '%s %s\n' "$address" "$iface" ;;
            tailnet)
                printf '%s %s\n' "$address" "$iface"
                ts_name=$(tailnet_name "$address")
                if [ -n "$ts_name" ]; then
                    printf '%s %s\n' "$ts_name" "$iface"
                fi ;;
        esac
    done)
    default=
    if [ -n "$candidates" ]; then
        say ''
        heading 'Адреса этой машины в частных сетях:'
        printf '%s\n' "$candidates" | awk '{ printf "  %d) %s (%s)\n", NR, $1, $2 }'
        default=1
    fi
    while :; do
        ask 'Адрес трекера: номер из списка, IP-адрес или имя *.ts.net' "$default"
        host=$(printf '%s' "$answer" | tr '[:upper:]' '[:lower:]')
        case "$host" in
            ''|*[!0-9]*) ;;
            *)
                host=$(printf '%s\n' "$candidates" | awk -v n="$host" 'NR == n { print $1 }')
                if [ -z "$host" ]; then
                    warn 'Введите номер из списка.'
                    continue
                fi ;;
        esac
        bind=$host
        case "$host" in
            *[!a-z0-9.-]*|.*|*..*) ;;
            ?*.ts.net)
                bind=$(getent ahostsv4 "$host" | awk 'NR == 1 { print $1 }')
                if [ -z "$bind" ]; then
                    warn "У $host нет адреса: проверьте, что на этой машине работает Tailscale."
                    continue
                fi ;;
        esac
        if ! valid_ipv4 "$bind"; then
            warn 'Введите IPv4-адрес этой машины или её имя *.ts.net.'
            continue
        fi
        if [ "$(ipv4_class "$bind")" = public ]; then
            warn "$bind это публичный адрес. На нём трекеру нужны домен и HTTPS: запустите установщик снова и выберите вариант 1."
            continue
        fi
        if ! is_local "$bind"; then
            warn "$bind это не адрес этой машины."
            continue
        fi
        break
    done
    while :; do
        ask 'Порт' 8080
        case "$answer" in
            ''|*[!0-9]*|0*|??????*) port=0 ;;
            *) port=$answer ;;
        esac
        if [ "$port" -lt 1 ] || [ "$port" -gt 65535 ]; then
            warn 'Введите порт от 1 до 65535.'
            continue
        fi
        if ! port_free "$bind" "$port"; then
            warn "Порт $port на $bind занят. Выберите другой."
            continue
        fi
        break
    done
    if [ "$port" = 80 ]; then
        url=http://$host
    else
        url=http://$host:$port
    fi
}

choose_email() {
    while :; do
        ask 'Email для входа' ''
        email=$(printf '%s' "$answer" | tr '[:upper:]' '[:lower:]')
        case "$email" in
            *[[:space:]]*|*@*@*|@*|*@|-*) ;;
            ?*@?*.?*) [ "${#email}" -le 254 ] && return ;;
        esac
        warn 'Это не похоже на email. Пример: you@example.com. Писем трекер не отправляет.'
    done
}

# owner_ids picks who owns the files: the user behind sudo, or the image's own user for a plain root.
owner_ids() {
    uid=$(id -u)
    gid=$(id -g)
    if [ "$uid" -eq 0 ]; then
        case "${SUDO_UID:-}:${SUDO_GID:-}" in
            0:*|*:0|:*|*:|*[!0-9:]*) uid=65532 gid=65532 ;;
            *) uid=$SUDO_UID gid=$SUDO_GID ;;
        esac
    fi
}

write_compose() {
    cat <<EOF
$marker
# Running it again upgrades the tracker: only the image line of this file changes.
name: $project
services:
  tracker:
    image: $image
    user: "$uid:$gid"
    restart: unless-stopped
    read_only: true
    tmpfs: [/tmp]
    cap_drop: [ALL]
    security_opt: [no-new-privileges:true]
    env_file: tracker.env
    environment:
      TRACKER_PUBLIC_URL: $url
EOF
    if [ "$mode" = private ]; then
        cat <<EOF
    ports: ["$bind:$port:8080"]
    volumes:
      - ./data:/data
EOF
        return
    fi
    # The tracker publishes no port here, so only Caddy reaches it and any private address may be trusted.
    cat <<EOF
      TRACKER_TRUSTED_PROXIES: 10.0.0.0/8,172.16.0.0/12,192.168.0.0/16
    volumes:
      - ./data:/data
  caddy:
    image: caddy:2
    restart: unless-stopped
    ports: ["80:80", "443:443"]
    volumes:
      - ./Caddyfile:/etc/caddy/Caddyfile:ro
      - caddy_data:/data
      - caddy_config:/config

volumes:
  caddy_data:
  caddy_config:
EOF
}

# write_caddyfile bounds a request a little above the largest file the tracker takes, 20 MB, so that the tracker itself
# explains the refusal of a file just over the limit.
write_caddyfile() {
    cat <<EOF
$domain {
	encode zstd gzip
	request_body {
		max_size 25MiB
	}
	reverse_proxy tracker:8080
}
EOF
}

write_settings() {
    cat <<EOF
# Telegram: $docs/telegram.md
# After a change: docker compose up -d

# Reminders: the token of a bot made with @BotFather
TRACKER_TELEGRAM_BOT_TOKEN=

# Mailings from your own account: api_id and api_hash from https://my.telegram.org
TRACKER_TELEGRAM_API_ID=
TRACKER_TELEGRAM_API_HASH=
EOF
}

# write_command writes ./tracker, which runs a command of the tracker inside its container.
write_command() {
    cat <<'EOF'
#!/bin/sh
# Runs a command of the installed tracker, such as: ./tracker user list
cd "$(dirname "$0")" && exec docker compose exec tracker /tracker "$@"
EOF
}

# own gives a path to the user who runs the tracker, when this script runs as root for them.
own() {
    if [ "$(id -u)" -eq 0 ] && [ "$uid" -ne 65532 ]; then
        chown "$uid:$gid" "$1"
    fi
}

# make_dir creates a folder with its missing parents, all owned by the user who runs the tracker.
make_dir() {
    [ ! -d "$1" ] || return 0
    make_dir "$(dirname "$1")"
    mkdir "$1"
    own "$1"
}

# write_files writes compose.yaml last: a directory without it is not taken for an install on the next run. The folder
# was empty or missing before, so after a failure everything in it is from here and goes away.
write_files() {
    make_dir "$dir"
    unfinished=$dir
    mkdir "$dir/data"
    chmod 700 "$dir/data"
    (umask 077 && write_settings >"$dir/tracker.env")
    write_command >"$dir/tracker"
    chmod 755 "$dir/tracker"
    if [ "$mode" = domain ]; then
        write_caddyfile >"$dir/Caddyfile"
    fi
    write_compose >"$dir/compose.yaml.tmp"
    if [ "$(id -u)" -eq 0 ]; then
        if [ "$uid" -eq 65532 ]; then
            chown "$uid:$gid" "$dir/data"
        else
            # chown -R changes a symbolic link given as the directory, not what it points to.
            chown -R "$uid:$gid" "$(cd "$dir" && pwd -P)"
        fi
    fi
    mv "$dir/compose.yaml.tmp" "$dir/compose.yaml"
    unfinished=
}

clean_up() {
    rm -rf -- "$tmp"
    if [ -n "$unfinished" ]; then
        for name in data tracker.env tracker Caddyfile compose.yaml.tmp; do
            rm -rf -- "${unfinished:?}/$name"
        done
    fi
}

# read_install takes the address, the mode and the image of an installed tracker from its compose.yaml.
read_install() {
    url=$(sed -n 's/^ *TRACKER_PUBLIC_URL: //p' "$dir/compose.yaml")
    installed=$(sed -n '/^  tracker:/,/^    image: /s/^    image: //p' "$dir/compose.yaml")
    mode=private bind=''
    if grep -q '^  caddy:' "$dir/compose.yaml"; then
        mode=domain
        domain=${url#https://}
    fi
}

# switch_image puts the new image into compose.yaml and keeps everything else there, the owner's changes included.
switch_image() {
    awk -v image="$image" '
        /^  [^ ]/ { service = $1 }
        service == "tracker:" && /^    image: / { print "    image: " image; next }
        { print }' "$dir/compose.yaml" >"$tmp/compose.yaml"
    cat "$tmp/compose.yaml" >"$dir/compose.yaml"
}

# fetch_image runs before anything is written, so a failed download leaves the machine as it was.
fetch_image() {
    if [ -n "${TRACKER_IMAGE:-}" ]; then
        docker image inspect "$image" >/dev/null 2>&1 || fail "На этой машине нет образа $image: соберите его."
        return
    fi
    say 'Скачиваю образ трекера...'
    docker pull --quiet "$image" >/dev/null ||
        fail "Не удалось скачать образ $image. Ничего не изменено. Если релиз только что вышел, его образ может ещё публиковаться: запустите установщик позже."
}

wait_https() {
    if ! command -v curl >/dev/null 2>&1; then
        warn "Без curl установщик не может проверить HTTPS: откройте $url в браузере."
        return 0
    fi
    say "Жду сертификат HTTPS для $domain..."
    tries=0
    while [ "$tries" -lt 12 ]; do
        if curl -fsS -o /dev/null --max-time 5 "$url/api/health" 2>/dev/null; then
            return 0
        fi
        tries=$((tries + 1))
        sleep 5
    done
    docker compose logs --no-color --tail 20 caddy >&2 || true
    warn "$url пока не отвечает. Проверьте, что $domain ведёт на эту машину, а порты 80 и 443 открыты и снаружи, например в панели провайдера. Caddy продолжает получать сертификат."
}

start_tracker() {
    say 'Запускаю трекер...'
    if ! docker compose up -d --wait --wait-timeout 120; then
        docker compose logs --no-color --tail 30 >&2 || true
        fail "Трекер не запустился. Исправьте причину и запустите установщик снова с той же папкой: $dir"
    fi
    if [ "$mode" = domain ]; then
        wait_https
    fi
}

create_user() {
    while :; do
        if password=$(docker compose exec -T tracker /tracker user create --generate "$email" 2>"$tmp/error"); then
            password=$(printf '%s\n' "$password" | tail -n 1)
            return 0
        fi
        reason=$(tail -n 1 "$tmp/error")
        case "$reason" in
            *'Неверный email'*)
                warn "Трекер не принял email $email."
                choose_email ;;
            *) fail "Не удалось создать пользователя: $reason. Исправьте причину и запустите установщик снова с той же папкой: $dir" ;;
        esac
    done
}

finish() {
    say ''
    printf '%sТрекер работает.%s\n' "$green" "$plain"
    say ''
    say "  Адрес   $bold$url$plain"
    say "  Email   $email"
    say "  Пароль  $bold$password$plain"
    say ''
    say '  Пароль показан один раз. Сменить его на свой:'
    say "    $dir/tracker user password $email"
    say ''
    say "  Напоминания и рассылки в Telegram: $docs/telegram.md"
    say "  Обновление и резервные копии:      $docs/install.md"
    if [ -n "$bind" ] && [ "$(ipv4_class "$bind")" = home ]; then
        say ''
        warn "Закрепите адрес $bind за этой машиной в настройках роутера (DHCP), чтобы он не сменился."
    fi
}

install_new() {
    choose_mode
    if [ "$mode" = domain ]; then
        bind=
        choose_domain
    else
        choose_private
    fi
    choose_email
    say ''
    heading 'Готово к установке:'
    say "  Папка  $dir"
    say "  Адрес  $url"
    say "  Email  $email"
    say "  Образ  $image"
    if ! confirm 'Установить?' y; then
        say 'Ничего не изменено.'
        return 0
    fi
    fetch_image
    owner_ids
    write_files
    cd "$dir"
    start_tracker
    create_user
    finish
}

# upgrade starts the image of this script on the data of an installed tracker. It also completes an install that
# stopped before its first user was created.
upgrade() {
    read_install
    say ''
    say "Трекер уже установлен в $dir: $url"
    if [ "$installed" = "$image" ]; then
        question="Перезапустить на том же образе $image?"
    else
        say "  Сейчас  $installed"
        say "  Будет   $image"
        question='Обновить? Данные и пароли останутся.'
    fi
    if ! confirm "$question" y; then
        say 'Ничего не изменено.'
        return 0
    fi
    [ -w "$dir/compose.yaml" ] || fail "Нет прав на запись в $dir/compose.yaml: запустите установщик через sudo."
    fetch_image
    switch_image
    cd "$dir"
    start_tracker
    users=$(docker compose exec -T tracker /tracker user list) || fail 'Не удалось получить список пользователей трекера.'
    if [ -n "$users" ]; then
        say ''
        printf '%sТрекер работает:%s %s\n' "$green" "$plain" "$url"
        return 0
    fi
    say 'В трекере ещё нет пользователя.'
    choose_email
    create_user
    finish
}

main() {
    setup_colors
    tmp=$(mktemp -d)
    unfinished=
    trap clean_up EXIT
    heading 'Установка трекера откликов'
    unset COMPOSE_FILE COMPOSE_PROJECT_NAME COMPOSE_PROFILES COMPOSE_PATH_SEPARATOR
    # The answers come only from descriptor 3: no command the script runs can read them.
    open_answers
    exec </dev/null
    check_machine
    say 'Enter принимает значение в [скобках].'
    choose_dir
    check_other_install
    if [ "$existing" -eq 1 ]; then
        upgrade
    else
        install_new
    fi
}

main "$@"
