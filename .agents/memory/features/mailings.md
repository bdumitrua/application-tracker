# Mailings (MAIL)

The owner's resume posted to Telegram channels and groups on a schedule, from
the owner's own Telegram account. UI: tab «Рассылки» (`/mailings`), card
`/mailings/[id]`, settings category «Рассылки». API shapes:
[../api.md](../api.md#mailings).

## Criteria
MAIL-1 no session, or Telegram revoked it → tab «Рассылки» shows «Аккаунт Telegram не подключён» with the login command; nothing is sent; a revoked session sends one reminder-bot message «Рассылки остановлены: аккаунт Telegram отключён»
MAIL-2 [manual] `tracker telegram login <email>` asks for the phone, the code and the 2FA password in the terminal and keeps the session in the data folder; `tracker telegram logout <email>` ends the session on Telegram and deletes it
MAIL-3 a mailing has a name, a text, up to 10 files (any type, ≤ 20 MB each), a format, a send mode, a schedule, chats and its own log; it is not linked to «Резюме»
MAIL-4 format «Обычный текст» / «Markdown» / «HTML»; Markdown and HTML become Telegram formatting (bold, italic, underline, strikethrough, code, code block, link, quote, spoiler), and the editor shows a preview
MAIL-5 format «HTML» with a tag Telegram does not support → 422 «Тег <x> Telegram не поддерживает»
MAIL-6 send mode «Только текст» / «Только файлы» / «Текст подписью к файлам» / «Текст и файлы отдельно»; files go as documents, several as one album
MAIL-7 a mode that needs text with empty text → 422 «Добавьте текст»; a mode that needs files with no files → 422 «Добавьте файлы»
MAIL-8 «Текст подписью к файлам» and visible text > 1024 characters → 422 «Подпись к файлам не длиннее 1024 символов, выберите «Текст и файлы отдельно»»; any other mode and visible text > 4096 → 422 «Текст не длиннее 4096 символов» (visible text: markup removed)
MAIL-9 «Добавить чат» lists the account's dialogs where it can post (channels with post rights, groups where sending is not restricted), searchable by name; a forum group then asks for a topic
MAIL-10 the same chat and topic twice in one mailing → 422 «Чат уже есть в рассылке»; the same chat in different mailings is allowed
MAIL-11 per chat in a mailing: «Своё расписание» (off: the mailing's schedule), «Удалять предыдущий пост» (off by default), pause
MAIL-12 a schedule (the mailing's or a chat's own) is «Каждые N дней» (from a start date at HH:MM), «По дням недели» (chosen days at HH:MM) or «Один раз» (date and time); wall-clock time in `settings.timezone`
MAIL-13 a send starts at its planned time plus a random delay of 0..jitter minutes; the delay never moves a send earlier
MAIL-14 chats due at the same planned time go one by one in random order with a random pause between them
MAIL-15 sends today (all mailings, `settings.timezone`) reached the daily limit → the rest are logged «Пропущено: дневной лимит» and not sent later
MAIL-16 a send not started within 10 minutes of its time (server was off) → logged «Пропущено: сервер был недоступен», never sent later; the next one follows the schedule
MAIL-17 a paused mailing or chat sends nothing, and sends missed during the pause are not sent later; no future sends left in any chat (every «Один раз» done) → mailing «Завершена»
MAIL-18 «Удалять предыдущий пост» on → the messages of that chat's previous successful send are deleted first; a failed delete is logged as a warning and the new post still goes
MAIL-19 «Отправить сейчас» sends to all active chats of the mailing at once, with the pauses, the limit and the checks of MAIL-14..15; a chat whose send still waits gets no second one, so a repeated request changes nothing
MAIL-20 «Отправить себе» posts to the account's «Избранное»; not logged, not counted in the daily limit
MAIL-21 a send fails (no rights, slow mode, not a member, chat deleted) → log status «Ошибка» with a reason in Russian; the next chat still goes
MAIL-22 Telegram asks to wait (FloodWait) ≤ 60 s → wait and retry once; longer → every send planned within that wait is logged «Пропущено: Telegram ограничил отправку на N мин»
MAIL-23 failed sends to one chat in a row reach the error threshold → the chat is paused and marked «Пауза после ошибок»
MAIL-24 sends of one planned time end with errors or auto-paused chats → one reminder-bot message listing them; nothing when the bot is not configured
MAIL-25 mailing card «Журнал», newest first: time, chat, status, link to the post (public chats only), reason; each row keeps the text and file names that were sent
MAIL-26 a mailing with log rows cannot be deleted (422 «В журнале рассылки есть записи, её можно только отправить в архив»), only archived; one without rows is deleted with its files after a confirm
MAIL-27 «В архив» → the mailing sends nothing and moves to a collapsed «Архив (N)» below the list; «Вернуть из архива» brings it back paused
MAIL-28 settings category «Рассылки»: jitter (default 15 min), pause between chats (default 30–120 s), daily limit (default 20 sends), error threshold (default 3)
MAIL-29 the server stops while a post goes out → after the start the send is logged «Ошибка» «Сервер остановился во время отправки, пост мог выйти: проверьте чат» and not posted again; overlapping ticks post once

## How it works

- Text and files are edited in place, no versions; a log row keeps the text
  and file names that were actually sent. Pause and archive differ: a paused
  mailing can be edited and resumed, an archived one is read-only until
  returned.
- Markdown dialect: `**жирный**`, `*курсив*`, `__подчёркнутый__`,
  `~~зачёркнутый~~`, `` `код` ``, fenced code blocks, `[текст](ссылка)`,
  `> цитата`, `||спойлер||`; an unclosed marker stays as plain characters.
  A link takes brackets in pairs (`…/Go_(язык)`) and up to 2048 bytes; the
  `__` inside a bare `https://` address is a part of it. The parser reads a
  text in one pass: 16000 markers must not cost seconds. One backend parser turns Markdown and HTML
  into text plus Telegram entities for the preview, the length checks and
  the send; the frontend only renders the entities.
- Each chat stores its next planned wall-clock time and `next_send_at` (UTC
  plus jitter). Chats of one mailing with the same planned time share the
  jitter, so they become due on one tick; one dispatch tick of one mailing is
  one batch (`batch_id`), and the MAIL-24 summary goes when nothing of the
  batch waits any more.
- Every chat send is a row with its own run time, so a restart loses nothing.
  The job looks every 5 seconds. Sends of one account go one by one, accounts
  in parallel; a chat waits for the one before it in the batch, and the pause
  counts from the end of that post, however long the upload took. A FloodWait
  ≤ 60 s moves the run time of its row.
- `attempted_at` is written before the post: a pending row that has it was
  cut off (MAIL-29). A retry after a FloodWait posts only what did not go
  out: in «Текст и файлы отдельно» the text is not repeated.
- The files of a post are uploaded before its first message, so a failed
  upload leaves no text without files.
- The state of the Telegram account (`telegram_accounts`) is in the database,
  the session only in `telegram/<user id>.session` of the data folder. Every
  request opens the session anew, so a login from the command line counts at
  once. `GET /telegram/account` asks Telegram when its last answer is older
  than 10 minutes.
- Telegram wants an access hash in every request about a channel; the hashes
  come with the dialogs and are kept in `telegram/<user id>.chats.json`.
- Out of scope (agreed): replies and DMs after a post, links to applications
  or resumes, analytics, pinning, several accounts, Telegram's own scheduled
  messages, editing a sent post, files as photos (always documents).

## Why

- 2026-11-26 own account, client library, no resume link, archive rule:
  `decisions.md`.
- 2026-12-23 a cut-off send is failed, not repeated: a double post in a public
  channel is worse than a missed one (MAIL-29).
- 2026-12-23 no lasting connection to Telegram: requests are rare, and two
  processes (server, command line) share the session file.
