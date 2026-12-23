# Application Tracker

A self-hosted tracker for a job search: applications on a board and in a table, companies, interviews and other
actions with a calendar and Telegram reminders, resume versions, and scheduled resume posts to Telegram chats.
The interface is in Russian.

It is one program with its data in one folder: no database server, no queue, no search engine to set up.

## Install

On a 64-bit Linux machine with Docker:

```sh
curl -fsSL https://github.com/bdumitrua/application-tracker-go/releases/latest/download/install.sh | sh
```

The script asks for a folder, an address and an email, starts the tracker and prints a password. Running it again
upgrades the tracker. Details, backups and running without Docker: [docs/install.md](docs/install.md). Reminders and
mailings: [docs/telegram.md](docs/telegram.md).

## Develop

Go with SQLite on the server, React built by Vite in the browser. Everything runs in containers:

```sh
make image ui-install    # the toolchain images and the packages of the interface
docker compose up -d     # the API on :8080, the interface with hot reload on :5173
docker compose exec app go run ./cmd/tracker user create you@example.com

make check ui-check      # linters and tests
make install             # install this checkout like a release
```

[AGENTS.md](AGENTS.md) holds the working rules, `.agents/memory/` the architecture, the decisions and the expected
behavior of each area, [docs/todo.md](docs/todo.md) the backlog.

A release is a pushed tag `vX.Y.Z`: the workflow publishes the image, the binaries and the install script. GitHub creates
the package of the image private: after the first release make it public in the settings of the package, or the install
script cannot download it.

## License

[MIT](LICENSE)
