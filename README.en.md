<div align="center">

<img src="frontend/public/icon.svg" width="72" alt="">

# Application Tracker

**A self-hosted tracker for a job search: every application, company and interview in one place.**

[![CI](https://github.com/bdumitrua/application-tracker/actions/workflows/ci.yml/badge.svg)](https://github.com/bdumitrua/application-tracker/actions/workflows/ci.yml)
[![Go 1.26](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white)](go.mod)
[![SQLite](https://img.shields.io/badge/SQLite-one_file-003B57?logo=sqlite&logoColor=white)](#how-it-is-built)
[![License: MIT](https://img.shields.io/badge/license-MIT-7c6cf5)](LICENSE)

[Русский](README.md) · **English**

[Install](#install) · [Features](#features) · [Backups and updates](docs/install.md) · [Telegram](docs/telegram.md)

<img src="docs/images/board.webp" alt="The board: applications as cards in the columns of their stages">

</div>

One program with its data in one folder: no database server, no queue and no search engine to set up. The interface is
in Russian, with a dark theme, and works on a phone.

## Features

- **Board and table.** Your own stages, sources and custom fields; filters, sorting and a search over everything:
  vacancies, notes, comments, contacts.
- **Companies.** Contacts, notes and all applications to a company on one page.
- **Actions.** Interviews, test tasks and follow-ups on a board and in a calendar, repeated ones too.
- **Reminders in Telegram** from your own bot, before an action or at an exact time.
- **Resume versions.** A history with the changes of the text, and which version went to which company.
- **Import from hh.ru** with a bookmarklet: check the vacancy and add it with a button.
- **Mailings.** Your resume in Telegram chats on a schedule, from your own account, with pauses between chats and a
  daily limit.
- **Several people** on one tracker: each sees only their own data.

<table>
  <tr>
    <td width="50%"><img src="docs/images/application.webp" alt="An application with its company, stage, notes and actions"></td>
    <td width="50%"><img src="docs/images/calendar.webp" alt="The calendar with interviews, test tasks and a weekly action"></td>
  </tr>
  <tr>
    <td align="center">Everything about an application</td>
    <td align="center">Interviews and tasks in a calendar</td>
  </tr>
  <tr>
    <td><img src="docs/images/resume.webp" alt="A resume with the history of its versions"></td>
    <td align="center"><img src="docs/images/phone.webp" width="190" alt="The board on a phone"></td>
  </tr>
  <tr>
    <td align="center">Resume versions</td>
    <td align="center">The same board on a phone</td>
  </tr>
</table>

The people and companies in the pictures are invented.

## Install

You need a 64-bit Linux machine, amd64 or arm64, with Docker.

```sh
curl -fsSL https://github.com/bdumitrua/application-tracker/releases/latest/download/install.sh | sh
```

The script asks for a folder, an address and an email, starts the tracker and prints a password. The address is either a
domain, then Caddy gets the HTTPS certificate, or one in your home network, Tailscale or WireGuard.

| I want to | How |
|---|---|
| Update | Run the same command again: the script suggests the folder of the tracker |
| Back up | Stop the tracker and copy its folder: [the commands](docs/install.md) |
| Add a person | `./tracker user create you@example.com` |
| Change a password | `./tracker user password you@example.com` |
| Get reminders, send mailings | [docs/telegram.md](docs/telegram.md) |
| Run without Docker | [docs/install.md](docs/install.md#without-docker) |

## How it is built

A Go server with SQLite and its full-text search; the React interface is built by Vite and embedded in the same binary.
The container image takes about 40 MB.

To develop, you need only Docker and make:

```sh
make image ui-install    # the toolchain images and the packages of the interface
docker compose up -d     # the API on :8080, the interface with hot reload on :5173
docker compose exec app go run ./cmd/tracker user create you@example.com

make check ui-check      # linters and tests
make install             # install this checkout like a release

make backup              # copy the data of the installed tracker into its folder backups/
make update              # back the installed tracker up and update it to the latest release
```

[AGENTS.md](AGENTS.md) holds the working rules, [`.agents/memory/`](.agents/memory) the architecture, the decisions and
the expected behavior of each area, [docs/todo.md](docs/todo.md) the backlog.

<details>
<summary>How to release</summary>

Push a tag `vX.Y.Z`: the workflow publishes the image, the binaries and the install script. In a public repository the
image is public at once. If the install script cannot download it, make it public in the settings of its package.

</details>

## License

[MIT](LICENSE)
