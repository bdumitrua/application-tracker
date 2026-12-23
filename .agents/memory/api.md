# API contract

Shared by the backend and the frontend; change only together. All JSON.
Success bodies are wrapped in `data`, except 204. Errors: `{message, errors?:
{field: [msg]}}`, 422 for validation and business rules, 404 for a missing
record or one of another account, 401 «Войдите в аккаунт», 403 for a write
from another origin. Limits (AUTH-17..AUTH-21) answer any route with 408, 413,
429 or 503 and only a `message`. Messages in Russian.

Auth (`features/auth.md`): an httpOnly SameSite=Lax session cookie. No CSRF
token: a write whose `Origin` (or `Sec-Fetch-Site`) is another site gets 403.
Every route except `POST /login` and `GET /health` (204, for the container's
health check) needs a session; every record is the signed-in account's, ids of
other accounts are 404 in the URL and 422 in a payload; a reorder skips them.
Dates `YYYY-MM-DD`, from 1970 to 2200 except in custom fields and filters;
timestamps ISO 8601. Ids are integers.

## Enums

- `StatusColor`: slate, blue, violet, amber, emerald, rose, cyan, orange.
- `WorkFormat`: remote, office, hybrid, unknown.
- `Currency`: RUB, USD, EUR.
- `CustomFieldType`: string, text, number, date, url, checkbox, radio,
  select, multiselect. "Choice" types: radio, select, multiselect.
- `CommentType`: comment, status_change.
- `CustomFieldScope`: application, company, action.
- `ActionType`: interview, test_task, reach_out, follow_up, other.
- `ActionProgress`: planned, in_progress, done, cancelled (open = the first two).
- `InterviewFormat`: online, office, phone. `InterviewStage`: screening,
  technical, manager, final, other. `ContactChannel`: email, telegram,
  linkedin, phone, other.
- `RecurrenceFrequency`: daily, weekly, monthly. `RecurrenceEnd`: never,
  until, count.
- `CommentOwner`: application, company.

## Field values

Field value types by field type: string/text/url → string; date → string
`YYYY-MM-DD`; number → number; checkbox → bool; radio/select → option id;
multiselect → option id[].

## Shapes

```ts
Status       { id, name, color, position, applications_count }
Source       { id, name, position, applications_count }
Resume       { id, name, position, applications_count }
FieldOption  { id, label, position, usage_count }
CustomField  { id, name, type, scope, is_default, position, values_count, options: FieldOption[],
               action_types: string[] }   // always an array; [] outside scope action
Contact      { id, name, value, position }
FieldValues  { [fieldId: string]: string | number | boolean | number[] | null }

ApplicationListItem {
  id, company_id, company: { id, name, website, country, city },
  contact_ids: number[], job_title, vacancy_url, status_id, position, source_id,
  work_format, salary_from, salary_to, salary_currency, applied_at,
  resume_ids: number[], field_values: FieldValues,
  comments_count, created_at, updated_at,
  highlight: { [key: string]: string[] } | null,
  next_action: { id, type, date, time } | null   // nearest open dated action: date, time (all-day first), id
}
Application = ApplicationListItem without highlight and next_action, plus
  { description, notes, comments: Comment[] }    // comments newest first
  and company.contacts: Contact[]
CompanyListItem {
  id, name, website, country, city, applications_count, field_values: FieldValues,
  comments_count, created_at, updated_at,
  highlight: { [key: string]: string[] } | null    // null without q
}
Company = CompanyListItem without highlight, plus
  { about, notes, contacts: Contact[], comments: Comment[],
    applications: { id, job_title, status_id, applied_at, updated_at }[] }
    // applications: live ones, updated_at desc
CompanyOptions { companies: { id, name }[], countries: string[] }
Comment { id, type, body, meta, created_at, updated_at }
  // status_change: body null, meta { from_status_id, to_status_id, from_name, to_name }
Action {
  id, type, title, progress, date: "Y-m-d" | null, time: "H:i" | null,
  duration_minutes: int | null, details: ActionDetails, notes: string | null,
  recurrence: Recurrence | null, application: { id, job_title } | null,
  company: { id, name } | null, contact_ids: number[],
  reminders: { id, offset_minutes: int | null, at: "Y-m-d H:i" | null, sent_at: ISO | null }[],
  field_values: FieldValues, files: ActionFile[], completed_at: ISO | null, created_at, updated_at
}
ActionFile { id, name, size }   // size in bytes; download: GET /action-files/{id}
ActionDetails     // every key of the type, null when empty
  interview: { format, location, stage, outcome, rating (1..5) }
  test_task: { issued_on: "Y-m-d", task_url, task_text (≤ 16000), submit_to }
  reach_out: { purpose, channel }
  follow_up: { url }
  other:     {}
Recurrence { frequency, interval (1..99), weekdays: int[] (1 = Mon … 7 = Sun; weekly only, else []),
             ends, until: "Y-m-d" | null, count: int | null,
             occurrence: int }   // read-only, 1 for the first instance
Projected { action_id, company_id: int | null, date, time, duration_minutes, type, title }
Settings { timezone: string | null, all_day_reminder_time: "H:i",
           default_reminders: { interview: int[], test_task: int[], reach_out: int[],
                                follow_up: int[], other: int[] },
           telegram_configured: bool, telegram_chat_id: string | null,
           mailing_jitter_minutes, mailing_pause_min_seconds, mailing_pause_max_seconds,
           mailing_daily_limit, mailing_error_threshold: int }   // see Mailings
```

`applications_count` / `usage_count` / `values_count` count live (not
trashed) applications (for company-scope fields `values_count` and
`usage_count` count live companies). `values_count` counts attached rows with a non-null
value; `usage_count` counts applications whose value is or contains the option.
`telegram_configured`: the instance has a bot token and the account a chat id.

## Endpoints (`/api`)

| Method | Path | Body / query | Response |
|---|---|---|---|
| POST | /login | `{email, password}` | `User` `{id, email}`; 422, 429 |
| POST | /logout | | 204 |
| GET | /user | | `User` |
| GET | /dictionaries | | `{statuses, sources, resumes, custom_fields}` each ordered by position |
| GET | /applications | see Filters | `ApplicationListItem[]` (no pagination: single user, hundreds of rows) |
| POST | /applications | ApplicationInput | 201 `Application` |
| POST | /applications/import/hh | `{vacancy_id, job_title, company_name, employer_id?, country?, city?, work_format?, salary_from?, salary_to?, salary_currency?}` | 201 `Application`; 200 with the existing one when `https://hh.ru/vacancy/{vacancy_id}` is already tracked |
| GET | /applications/{id} | | `Application` |
| PUT | /applications/{id} | ApplicationInput (full replace) | `Application` |
| DELETE | /applications/{id} | | 204, soft delete |
| PATCH | /applications/{id}/move | `{status_id, position}` | `ApplicationListItem` |
| POST | /applications/{id}/comments | `{body}` | 201 `Comment` |
| GET | /companies | see Company filters | `CompanyListItem[]` (no pagination) |
| GET | /companies/options | | `{data: CompanyOptions}` (companies by name; countries distinct, sorted) |
| POST | /companies | CompanyInput | 201 `Company` |
| GET | /companies/{id} | | `Company` |
| PUT | /companies/{id} | CompanyInput (full replace) | `Company` |
| DELETE | /companies/{id} | | 204 soft delete; 422 while it has live applications |
| POST | /companies/{id}/comments | `{body}` | 201 `Comment` |
| PUT | /comments/{id} | `{body}` | `Comment` (application or company comment; type comment only, else 422) |
| DELETE | /comments/{id} | | 204 (application or company comment; type comment only, else 422) |
| POST/PUT | /stages[/{id}] | `{name, color}` | `Status` |
| POST/PUT | /sources[/{id}] | `{name}` | `Source` (resumes: see Resumes) |
| POST/PUT | /custom-fields[/{id}] | `{name, type, scope (POST only, required; a PUT ignores it), is_default, options?: {id?, label}[]}` | `CustomField` |
| DELETE | /stages/{id}, /sources/{id}, /resumes/{id}, /custom-fields/{id} | | 204 |
| PUT | /stages/reorder, /sources/reorder, /resumes/reorder, /custom-fields/reorder | `{ids: number[]}` | 204 |
| GET | /actions | see Action filters | `Action[]` (no pagination) by date (undated last), time (all-day first), id |
| GET | /actions/calendar | `from`, `to` (Y-m-d, ≤ 62 days inclusive) | `{data: {actions: Action[], projected: Projected[]}}` |
| POST | /actions | ActionInput | 201 `Action` |
| GET | /actions/{id} | | `Action` |
| PUT | /actions/{id} | ActionInput (full replace) | `Action` |
| DELETE | /actions/{id} | | 204, hard delete; the series ends |
| PATCH | /actions/{id}/progress | `{progress}` | `{data: {action: Action, next: Action \| null}}` |
| POST | /actions/{id}/files | multipart `file` (any type, ≤ 20 MB; ≤ 5 per action) | 201 `{data: ActionFile}` |
| GET | /action-files/{id} | `download=1` optional | the file under its original name; inline when it cannot run a script (RES-6), else attachment |
| DELETE | /action-files/{id} | — | 204 |
| GET | /settings | | `Settings` |
| PUT | /settings | Settings without `telegram_configured`, every key optional; `telegram_chat_id` null or empty clears it | `Settings` |
| POST | /notifications/test | | 204; 422 on `telegram` when not configured or Telegram fails; 429 after 5 a minute |

ApplicationInput: `company_id`* (existing, non-deleted company), `contact_ids`
(int[]; each must be a contact of that company, else 422 on `contact_ids`),
`job_title`* (≤255), `status_id`*,
`vacancy_url` (url ≤2048), `source_id`, `work_format`,
`salary_from`, `salary_to` (int 0..10^9,
to ≥ from when both), `salary_currency` (required when a salary is set),
`applied_at` (date), `description`, `notes` (≤16000), `resume_ids` (int[],
existing), `field_values` (FieldValues; every key an existing field of scope
`application`; value
validated by the field type; option ids must belong to that field; strings
≤255 except text ≤16000). Keys absent from `field_values` are detached.

CompanyInput: `name`* (≤255, unique among non-deleted companies), `website`
(url ≤2048), `country`, `city` (≤255), `about`, `notes` (≤16000),
`contacts` (`{id?, name*, value?}[]`; order = position; an `id` must belong to
this company, none on POST; contacts missing from the list are deleted and
unlinked from applications), `field_values` (FieldValues of scope `company`,
validated like the application ones). Full replace.

ActionInput: `type`*, `title`* (≤255), `progress` (create default planned),
`application_id` (live application; its company is bound and `company_id` is
ignored), `company_id` (live company), `date` (required except for `other`,
«Укажите дату.»; with a recurrence «Для повтора нужна дата.»), `time` (H:i;
interviews: «Для собеседования нужно указать время.»), `duration_minutes`
(1..1440, interviews only), `details` (keys of the type; others dropped),
`notes` (≤16000), `contact_ids` (contacts of the bound company, else 422 on
`contact_ids` «Контакт не относится к компании задачи.»), `reminders` (≤5;
each `{id?, offset_minutes, at}` with exactly one non-null: offset 0..43200,
counted from `all_day_reminder_time` for all-day actions; `at` "Y-m-d H:i"
local), `recurrence` (Recurrence; `weekdays` required for weekly,
`until` for ends=until, `count` 1..999 for ends=count; `occurrence` ignored),
`field_values` (scope `action`; values of fields whose `action_types` exclude
the type are dropped). Unchanged reminders matched by `id` (same definition
and fire time) keep `sent_at`; others are re-armed; one already due when
saved is skipped.

Action filters: `progress[]`, `type[]`, `company[]` (ids), `application`
(id), `company_id` (id). Actions of a soft-deleted application or company are
never returned (404 by id) and their reminders are not sent.

## Actions rules

- Closing an instance (`done`/`cancelled`, by PATCH or a PUT with another
  progress) with a recurrence and a date creates the next one once (not again
  after a reopen): same type, title, binding, time, duration, details minus
  outcome/rating, contacts, field values, offset reminders (not exact-time
  ones), recurrence with `occurrence + 1`; no notes; date = the next rule date
  after the instance's date, skipped forward to today or later (user's
  timezone); none past `until` or `count`.
- Monthly: the day of month of the first date; shorter months clamp to their
  last day and the next ones return to the day.
- Reminder fire time (UTC): whole days of an offset are calendar days in the
  user's timezone, the rest real minutes; all-day actions count the offset
  from `all_day_reminder_time` on their date. Changing the timezone or that time recomputes
  the pending reminders.
- The scheduler looks for due reminders every minute: pending ones older than
  10 minutes, of closed or hidden actions, or all due ones while Telegram is
  not configured are marked skipped; the rest are sent (3 tries, then
  `failed_at` and an error log with the reminder id; no answer after the whole
  message went out counts as sent).
- A reminder is plain text with an «Открыть: <public URL>/actions/{id}» line.

## Rules

- Create: the new application goes to the top of its status column.
- Move: `position` is the 0-based index in the target column after the
  move; the service rewrites positions of the affected column(s) 0..n.
- Changing the status (move or PUT) adds a `status_change` comment.
- Positions of the live applications of a column are always 0..n-1: a delete
  and a status changed by PUT close the gap. The board counts on it.
- Delete a status with live applications: 422 «Сначала перенесите отклики из
  этого статуса». The last status: 422 «Нельзя удалить последний статус».
- Change of a field's type when `values_count > 0`: 422 «Тип поля нельзя
  изменить: оно заполнено в N откликах». Options are only for choice types.
- Options sync by array order: with `id` — update, without — create, missing
  — delete and clear that option from values (radio/select → null,
  multiselect → removed from the array).
- Delete a company with live applications: 422 «У компании N отклика — сначала
  удалите их» (N with the Russian plural). Otherwise a soft delete.
- `PUT /custom-fields/reorder` takes the ids of one scope (or any subset): it
  writes positions 0..n-1 to the listed fields only and leaves the others
  untouched, so each scope keeps its own 0-based order; clients split
  `/dictionaries` fields by `scope` and sort by `position`.
- Deleting a source sets null; a resume detaches; a field deletes its values.
- A new account starts with statuses: Хочу откликнуться (slate),
  Откликнулся (blue), Скрининг (cyan), Тестовое (violet), Интервью (amber),
  Оффер (emerald), Отказ (rose), Архив (slate). Sources: hh.ru, LinkedIn,
  Telegram, Хабр Карьера, Сайт компании, Рекомендация, Почта.

## Filters (GET /applications)

`q`, `stage[]`, `source[]`, `format[]`, `company[]` (ids), `resume[]` (any of), `applied_from`,
`applied_to`, `salary_min`, `salary_max` (range overlap on from/to),
`cf[<fieldId>][]` — application-scope fields only; for choice fields option ids
(any of), for checkbox `1`/`0`. `sort`: stage (default: status position, then
position), company (by company name),
job_title, applied_at, salary_from, created_at, updated_at; `dir`: asc|desc.
Unknown sort → 422.

## Filters (GET /companies)

`q` (full-text over the companies index, same highlight markers and behavior as
applications), `country[]` (any of), `cf[<fieldId>][]` (company-scope fields,
same semantics), `sort`: name (default), country, city, applications_count,
created_at, updated_at; `dir`: asc|desc (default asc). No pagination.

## Search

Behavior and criteria: `features/search.md`. `q` narrows the list, the other
filters and the sort apply as without it. A match in `highlight` is wrapped in
`\u0001`…`\u0002` (the frontend renders it, no HTML).

- An application is found by: company (name only), job_title, vacancy_url,
  description, notes, source name, resume names, comment bodies, custom values
  as "Field: value" (option labels, not ids; checkbox as Да/Нет). `highlight`
  keys: company, job_title, description, notes, comments, custom_fields.
- A company is found by: name, website, country, city, about, notes, contacts
  ("name value"), comment bodies, custom values. `highlight` keys: name,
  website, country, city, contacts, about, notes, comments, custom_fields.

## URL naming

URL paths and query params never contain "stat" (ad blockers drop such
requests): statuses are `/stages` in URLs and `stage[]`/`sort=stage` in
queries; action progress is `/actions/{id}/progress` and `progress[]`. Classes, tables, and JSON keys keep "status".

## Resumes

- `GET dictionaries` → `resumes`: id, name, position, archived (bool),
  applications_count, can_delete, current_version {id, number, created_at}.
- No `GET resumes/{id}`: the card takes the
  resume from the dictionaries and the content from the versions list.
- `GET resumes/{id}/versions` → all versions, newest first, in full (texts
  included: the diff is computed in the browser; a resume has tens of
  versions at most).
- `POST resumes` {name} → 201, resume with version 1.
- `POST resumes/{id}/versions` {name, url, text, note, file_ids} → 201 new
  version, or 200 with the current one when nothing changed (the UI shows
  «Изменений нет»). `file_ids` must belong to this resume, ≤ 5.
- `PUT resumes/reorder` as now.
- `PUT resumes/{id}/archive` {archived: bool}.
- `DELETE resumes/{id}` → 204, or 422 when linked.
- `POST resumes/{id}/files` (multipart `file`) → 201 file row.
- `GET resume-files/{id}` (`?download=1`) → same inline rules as action files.
- No `PUT resumes/{id}`: a rename is a version.
- Application resource: + `resumes: [{id, version_id, version_number,
  version_created_at}]`; `resume_ids` stays for the form and filters.

## Mailings

Enums:
- `MailingStatus`: active, paused, finished, archived
  (UI «Активна», «На паузе», «Завершена», «В архиве»).
- `MailingFormat`: plain, markdown, html.
- `MailingSendMode`: text, files, caption, separate (MAIL-6 in that order).
- `MailingScheduleType`: interval, weekdays, once.
- `MailingSendStatus`: pending, sent, failed, skipped
  («В очереди», «Отправлено», «Ошибка», «Пропущено»).

```ts
Schedule {
  type: 'interval' | 'weekdays' | 'once',
  every_days: int | null,       // interval: 1..365, else null
  start_date: 'Y-m-d' | null,   // interval only
  weekdays: int[],              // weekdays: 1 = Mon … 7 = Sun, non-empty; else []
  date: 'Y-m-d' | null,         // once only
  time: 'H:i'                   // always
}
MailingFile { id, name, size }  // download: GET /mailing-files/{id} (?download=1), same inline rules as resume files
MailingChat {
  id, peer_id: string,          // Telegram peer id as a string (int64)
  title, type: 'channel' | 'group' | 'forum', username: string | null,
  topic_id: int | null, topic_title: string | null,
  own_schedule: Schedule | null, delete_previous: bool,
  paused: bool, paused_reason: 'manual' | 'errors' | null,
  consecutive_errors: int, last_sent_at: ISO | null, next_send_at: ISO | null
}
Mailing {
  id, name, status, format, send_mode, text: string,
  files: MailingFile[],         // album order
  schedule: Schedule, chats: MailingChat[],
  next_send_at: ISO | null,     // earliest over active chats; null when paused/finished/archived
  last_sent_at: ISO | null, can_delete: bool,   // can_delete: no log rows
  created_at, updated_at
}
MailingListItem { id, name, status, chats_count, next_send_at, last_sent_at, can_delete, created_at }
MailingSend {
  id, chat_id: int | null,      // null once the chat was removed from the mailing
  chat_title, topic_title: string | null,
  planned_at: ISO, sent_at: ISO | null, status,
  reason: string | null,        // Russian, for failed and skipped
  warning: string | null,       // Russian, e.g. the previous post was not deleted (MAIL-18) or only the text is out (MAIL-33)
  link: string | null,          // https://t.me/<username>/<message id>, public chats only; also of a failed send whose text is out
  format, text: string, file_names: string[]   // what was sent (snapshot)
}
Preview { text: string, entities: Entity[], visible_length: int }
Entity { type: 'bold' | 'italic' | 'underline' | 'strikethrough' | 'code' | 'pre'
               | 'text_link' | 'blockquote' | 'spoiler',
         offset: int, length: int,  // UTF-16 code units, as Telegram and JS count
         url?: string, language?: string }
TelegramAccount { connected: bool, name: string | null, username: string | null }
TelegramDialog { peer_id: string, title, type: 'channel' | 'group' | 'forum', username: string | null }
TelegramTopic { id: int, title }
Settings += { mailing_jitter_minutes: int (0..120, default 15),
              mailing_pause_min_seconds: int (5..3600, default 30),
              mailing_pause_max_seconds: int (≥ min, ≤ 3600, default 120),
              mailing_daily_limit: int (1..500, default 20),
              mailing_error_threshold: int (1..20, default 3) }
```

| Method | Path | Body / query | Response |
|---|---|---|---|
| GET | /mailings | | `MailingListItem[]`, newest first, archived included (the client splits them) |
| POST | /mailings | MailingInput | 201 `Mailing` |
| GET | /mailings/{id} | | `Mailing` |
| PUT | /mailings/{id} | MailingInput (full replace) | `Mailing`; 422 «Рассылка в архиве» when archived |
| DELETE | /mailings/{id} | | 204 with its files; 422 MAIL-26 when it has log rows |
| PUT | /mailings/{id}/pause | `{paused: bool}` | `Mailing`; 422 «Рассылка в архиве», «Рассылка завершена» |
| PUT | /mailings/{id}/archive | `{archived: bool}` | `Mailing`; unarchive → paused (MAIL-27) |
| POST | /mailings/{id}/send-now | | 202 `{data: {queued: int}}`; 422 not connected, archived, «Нет активных чатов» |
| POST | /mailings/{id}/send-self | | 204; 422 «Аккаунт Telegram не подключён»; 503 «Telegram недоступен» or the Russian reason |
| GET | /mailings/{id}/sends | `page` | `MailingSend[]` newest first (`planned_at` desc), 50 per page, `meta: {current_page, last_page, per_page, total}` |
| POST | /mailings/preview | `{format, text}` | `Preview`; 422 MAIL-5 on `text` |
| POST | /mailing-files | multipart `file` (any type, ≤ 20 MB) | 201 `{data: MailingFile}`; not yet bound to a mailing |
| GET | /mailing-files/{id} | `download=1` optional | the file |
| GET | /telegram/account | | `TelegramAccount` |
| GET | /telegram/dialogs | | `TelegramDialog[]`, only where the account may post (MAIL-9), Telegram's order; 422 «Аккаунт Telegram не подключён»; 503 «Telegram недоступен» |
| GET | /telegram/dialogs/{peer_id}/topics | | `TelegramTopic[]` open topics of a forum |

`send-self`, `dialogs` and `topics` wait up to 3 seconds for another request
of the account to Telegram, then 503 «Telegram занят отправкой поста,
попробуйте чуть позже» (MAIL-35); `GET /telegram/account` then answers with
the last known state.

MailingInput: `name`* (≤ 255), `format`*, `send_mode`*, `text` (≤ 16000 raw;
MAIL-7, MAIL-8 on the visible length), `file_ids` (int[] ≤ 10, order = album
order; each unbound or already of this mailing, else 422 on `file_ids`;
files dropped from the list are deleted), `schedule`* (Schedule), `chats`
(`{id?, peer_id, title, type, username?, topic_id?, topic_title?,
own_schedule?, delete_previous, paused?}[]`; `paused` missing keeps the
chat's state (false for a new chat), so a form opened before an auto-pause
does not resume it (MAIL-23); with `id` update, without
create, missing delete; the log keeps their rows with `chat_id` null;
MAIL-10 on `chats`). Schedule rules: interval needs `every_days` and
`start_date`; weekdays needs `weekdays`; once needs `date`, and a once
schedule that is new or changed and not in the future → 422 «Это время уже
прошло». Titles come from the client (from `/telegram/dialogs`).
