# Architecture

- Self-hosted job application tracker: one Go binary `tracker` holds the HTTP
  API, the scheduler (reminders, mailings), the Telegram client and the
  embedded UI. No other service is needed.
- Stacks: go, typescript, infra
- Base branch: main
- UI language: Russian. Dark theme only. Desktop tuned for 1440x900,
  responsive down to phones.
- A rewrite of an earlier Laravel + Next.js version. The API contract
  (`api.md`) is kept path for path, so the React code moved almost unchanged.

## Data

- One folder (`--data`, `/data` in the image): `tracker.db` (SQLite, WAL),
  uploaded files, Telegram sessions per account. Copying the folder of a
  stopped instance is a full backup.
- Every record belongs to one account; a query without the account's id is a
  bug (`features/auth.md`).
- Personal data: account emails, recruiter names and contacts the user types.
  Nothing leaves the instance except Telegram messages the user set up.

## External services

- Telegram Bot API: reminders and mailing summaries. One bot per instance,
  its token comes from the environment; the chat id belongs to an account.
- Telegram MTProto (`gotd/td`): mailings post from the user's own account, a
  bot cannot post to other people's chats. Needs `api_id` and `api_hash` from
  my.telegram.org, one pair per instance.
- hh.ru is never called by the server: a bookmarklet collects the open
  vacancy page in the browser and opens `/import/hh#<json>`.

## Constraints

- No cgo: the SQLite driver is pure Go, so the binary cross-compiles and runs
  in a distroless image.
- SQLite FTS5 has no Russian stemming: words are stemmed in Go before they
  are indexed and before a query runs.
- URL paths and query params never contain "stat" (ad blockers): statuses are
  `/stages` and `stage[]`.
