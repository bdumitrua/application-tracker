# Checks and running the app

## Checks

| Tool | Command | Where |
|---|---|---|
| Format, lint | `golangci-lint fmt <files>`, `golangci-lint run ./...` | root |
| Tests | `go test -race ./...` | root |
| Modules | `go mod tidy -diff` | root |
| Vulnerabilities, dead code | `go tool govulncheck ./...`, `go tool deadcode -test ./...` | root |
| Types | `npx tsc --noEmit` | `frontend/` |
| Format, lint | `npx prettier --check <files>`, `npx oxlint <files>` | `frontend/` |
| Tests | `npx vitest run` | `frontend/` |
| Installer | `shellcheck deploy/install.sh`, then `go test ./deploy` (Docker and network tools are stand-ins) | root |

- With the owner's check scripts: `check.sh --fix <files>` after a subtask,
  `check.sh --full` once at the end of the task. They run in one-off
  containers of the images `application-tracker-go-app` (root module) and
  `application-tracker-go-frontend`.
- `make lint`, `make test`, `make check` run the Go part. `make test RACE=0`
  leaves out the race detector: it cannot start on a kernel with 39-bit
  addresses (64-bit Raspberry Pi OS). CI runs it on amd64.
- The Go toolchain and the linter version are pinned in the `dev` stage of
  the `Dockerfile`.

## Docker

The agent may build this project's own images and start or stop its own
containers (agreed with the plan, 2026-12-23). Deleting volumes stays with
the owner.

## Running

- `go run ./cmd/tracker serve --data ./data` serves the API and the embedded
  UI on `127.0.0.1:8080`; `npm run dev` in `frontend/` serves the UI with hot
  reload and passes `/api` on to it.
- First account: `go run ./cmd/tracker user create you@example.com --data ./data`.
- Live checks use their own data folder and account, never the `data` folder of
  the checkout.
- The installer live: `make build`, then the script with `TRACKER_IMAGE` set, a
  temporary folder and `127.0.0.1` as the address. One machine holds one
  install: the Compose project name is fixed.
