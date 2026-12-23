# Decisions

Product decisions older than 2026-12-23 come from the earlier version of the
tracker and still hold.

- 2026-12-23 Rewrite in Go with SQLite: the old version needed eight
  containers, the goal is an install anywhere with one script (owner).
- 2026-12-23 React stays, Next.js leaves for Vite: the UI is client-side
  only, and Svelte would mean rewriting it without an easier install (owner).
- 2026-12-23 Accounts with email and password, no emails sent and no sign-up:
  the install script creates the first one, further ones come from the
  command line. Creating them in the UI is in `docs/todo.md` (owner).
- 2026-12-23 MIT license, so no AGPL code or dependency: the Telegram client
  is `gotd/td` (owner).
- 2026-12-23 Dependencies agreed with the plan: `modernc.org/sqlite`,
  `pressly/goose`, `gotd/td`, `kljensen/snowball`, `golang.org/x/crypto`,
  `x/net`, `x/term`; `vite`, `@vitejs/plugin-react`, `react-router`.
- 2026-12-03 Sign-in limit: 5 failures per email and IP per minute, then 429.
- 2026-11-26 Mailings post from the user's own Telegram account, not from a
  bot, and are not linked to resumes or applications (owner).
- 2026-11-26 A mailing with log rows cannot be deleted, only archived; the
  archive is not a pause. Removing a chat keeps its log rows (owner).
- 2026-11-21 Resumes hold a link, a text and files; every save is a read-only
  version, and an application is bound to the version it was sent with: the
  owner wants to see what exactly went to a company. Archive replaces delete.
- 2026-11-20 Test task files: any type, ≤ 20 MB, ≤ 5 per action, kept when
  the type changes so a misclick loses nothing (owner).
- 2026-11-18 Actions: board columns by due date without drag and drop, dates
  change only in the editor; recurrence creates the next instance on close;
  missed reminders are never sent later (owner).
- 2026-11-18 hh.ru import is a bookmarklet: its API answers 403 to anonymous
  requests and a server fetch risks a captcha (owner).
- 2026-11-18 FullCalendar (MIT plugins) instead of an own component: faster.
- 2026-11-12 Companies are a separate entity; a company with applications
  cannot be deleted. A new application is two steps: company, then vacancy.
- 2026-11-12 Lists are not paginated: hundreds of rows, the board needs all.
- 2026-11-12 Notes are plain text; applications and companies are deleted
  softly and never shown again.
