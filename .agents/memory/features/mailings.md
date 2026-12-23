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
MAIL-18 «Удалять предыдущий пост» on → the messages of that chat's previous post, also of one that went out in part, are deleted before the new one; a failed delete is logged as a warning and the new post still goes
MAIL-19 «Отправить сейчас» sends to all active chats of the mailing at once, with the pauses, the limit and the checks of MAIL-14..15; a chat whose send still waits gets no second one, so a repeated request changes nothing
MAIL-20 «Отправить себе» posts to the account's «Избранное»; not logged, not counted in the daily limit
MAIL-21 a send fails (no rights, slow mode, not a member, chat deleted) → log status «Ошибка» with a reason in Russian; the next chat still goes
MAIL-22 Telegram asks to wait (FloodWait) ≤ 60 s → wait and retry once; longer → every send planned within that wait is logged «Пропущено: Telegram ограничил отправку на N мин»
MAIL-23 failed sends to one chat in a row reach the error threshold → the chat is paused and marked «Пауза после ошибок»
MAIL-24 sends of one planned time end with errors or auto-paused chats → one reminder-bot message listing them; nothing when the bot is not configured
MAIL-25 mailing card «Журнал», newest first: time, chat, status, link to the post (public chats only), reason; each row keeps the text and file names that were sent
MAIL-26 a mailing with log rows cannot be deleted (422 «В журнале рассылки есть записи, её можно только отправить в архив»), only archived; one without rows is deleted with its files after a confirm
MAIL-27 «В архив» → the mailing sends nothing and moves to a collapsed «Архив (N)» below the list; «Вернуть из архива» brings it back paused
MAIL-28 settings category «Рассылки»: jitter (default 15 min), pause between chats (default 30–120 s), daily limit (default 20 sends), error threshold (default 3); an emptied field is refused, not saved as 0
MAIL-29 the server stops while a post goes out → after the start the send is logged «Ошибка» «Сервер остановился во время отправки, пост мог выйти: проверьте чат» and not posted again; overlapping ticks post once; the chats after it in the batch go on, a «Один раз» mailing becomes «Завершена»
MAIL-30 the connection is lost after a post was handed to Telegram → the send is logged «Ошибка» «Связь с Telegram прервалась во время отправки, пост мог выйти: проверьте чат», is not repeated and not counted for MAIL-23, and the bot tells about it; a failure before that (no connection, a failed upload) is an ordinary error
MAIL-31 the files are uploaded first; then the mailing, the chat, the account and the time are looked at again: paused, archived, removed, disconnected → «Пропущено …»; less than a minute of the 5 left → «Ошибка» «Файлы загружались слишком долго, пост не отправлен»; the previous post is deleted only after that, right before the new one
MAIL-32 previous posts made by another Telegram user are never deleted: warning «Предыдущий пост не удалён: он из другого аккаунта Telegram»; after a new login as the same user they still are
MAIL-33 «Текст и файлы отдельно», the text is out and the files fail → «Ошибка» with the reason and the warning «Текст опубликован, файлы не отправлены» («файлы могли не выйти» when that is unknown); the next post deletes that text by MAIL-18
MAIL-34 a planned send while another one to the chat still waits, or less than 60 minutes after «Отправить сейчас» posted there → logged «Пропущено: пост только что отправлен»
MAIL-35 one connection to Telegram per account at a time; the interface does not wait for a post: the account shows its last known state, the chat list answers «Telegram сейчас занят, попробуйте чуть позже»
MAIL-36 a bot message of MAIL-1 or MAIL-24 that did not get through is sent again every 10 minutes for a day; one that went out whole but got no answer is not repeated; a long list is split into messages of up to 4096 characters
MAIL-37 a damaged session file counts as a session that ended (MAIL-1): login and logout from the command line still work
MAIL-38 what is typed or added in the card while a save runs stays and counts as unsaved; a chat paused after errors shows so in an open card within 30 seconds, unless its pause was changed there; a mailing changed elsewhere updates the fields and chats not touched in the open card, the edits stay; an edited chat that was removed elsewhere is added anew on save
MAIL-39 [manual] on a phone the actions of the card are one menu in the header, and the name stays readable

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
  cut off (MAIL-29). `is_uncertain` marks a failed row whose post may be out;
  a 5xx answer of Telegram and any refusal after a dropped connection count
  as unknown too, since the client repeats a request by itself. A retry after a FloodWait posts only what did not go
  out: in «Текст и файлы отдельно» the text is not repeated.
- The files of a post are uploaded before its first message, so a failed
  upload leaves no text without files.
- The ids of a post are stored with the Telegram user who made it
  (`last_message_by`) right after each message: another user has other
  messages, even private ones, under the same ids. A row from before the
  column gets its user when Telegram is asked next; a login under another or
  no username drops the ids instead.
- The state of the Telegram account (`telegram_accounts`) is in the database,
  the session only in `telegram/<user id>.session` of the data folder. Every
  request opens the session anew, so a login from the command line counts at
  once. `GET /telegram/account` asks Telegram when its last answer is older
  than 10 minutes.
- Telegram wants an access hash in every request about a channel; the hashes
  come with the dialogs and are kept in `telegram/<user id>.chats.json`.
- gotd repeats a pending request by itself also when Telegram starts a new session
  on a live connection (`new_session_created`), and nothing tells the tracker. A
  refusal of the second copy is then logged as an ordinary error, though the first
  may be out (MAIL-30 covers a dropped connection only). Very rare.
- Out of scope (agreed): replies and DMs after a post, links to applications
  or resumes, analytics, pinning, several accounts, Telegram's own scheduled
  messages, editing a sent post, files as photos (always documents).

## Why

- 2026-11-26 own account, client library, no resume link, archive rule:
  `decisions.md`.
- 2026-12-23 a cut-off send is failed, not repeated: a double post in a public
  channel is worse than a missed one (MAIL-29).
- 2026-12-23 a slot next to «Отправить сейчас» is skipped (the owner's choice):
  two posts in a row in one chat look like spam (MAIL-34).
- 2026-12-23 two connections at once with one session may make Telegram end it
  (`AUTH_KEY_DUPLICATED`), hence MAIL-35. The command line is not part of that
  queue: it is another process.
- 2026-12-23 no lasting connection to Telegram: requests are rare, and two
  processes (server, command line) share the session file.
