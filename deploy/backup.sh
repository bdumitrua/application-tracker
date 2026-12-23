#!/bin/sh
# Packs the installed tracker, its data and settings, into the folder backups/ next to them (make backup).
# The tracker stands still meanwhile: only the data of a stopped one is a complete copy.
set -eu

fail() {
    printf 'Ошибка: %s\n' "$1" >&2
    exit 1
}

dir=$(docker ps -a --filter label=com.docker.compose.project=application-tracker-server \
    --format '{{.Label "com.docker.compose.project.working_dir"}}') || fail 'Не удалось получить список контейнеров.'
dir=$(printf '%s\n' "$dir" | head -n 1)
[ -n "$dir" ] || fail 'Трекер на этой машине не установлен.'
cd "$dir"

umask 077 # the copy holds Telegram sessions and tokens
mkdir -p backups
copy=backups/tracker-$(date +%Y-%m-%d_%H-%M-%S).tar.gz
running=$(docker compose ps --status running --quiet tracker)

finish() {
    rm -f "$copy.part"
    if [ -n "$running" ]; then docker compose start tracker; fi
}
trap finish EXIT
trap 'exit 1' HUP INT TERM

if [ -n "$running" ]; then docker compose stop tracker; fi
set -- data compose.yaml
for file in tracker.env Caddyfile; do
    if [ -f "$file" ]; then set -- "$@" "$file"; fi
done
tar -czf "$copy.part" "$@"
mv "$copy.part" "$copy"
printf 'Копия готова: %s\nВ ней доступ к вашему Telegram: никому её не передавайте.\n' "$dir/$copy"
