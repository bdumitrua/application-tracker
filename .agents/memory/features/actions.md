# Actions (UI: «Задачи»)

Concrete dated actions around a job search — interview («Собеседование»),
test task, reach out, follow-up, other — bound to an application, a company, or nothing. API shapes:
[../api.md](../api.md).

## Criteria

ACT-1 an action keeps every field; the details have exactly the keys of the type, values of fields limited to other types are dropped, an application brings its own company
ACT-2 a wrong field → 422 on it: no date for a dated type, no time for an interview, a repeat without a date or weekdays, a contact of another company, a reminder with none or both kinds, over 5 reminders
ACT-3 the list goes by date (undated last), all-day first, then id; filters of `api.md`; actions of a deleted application or company are hidden with their files
ACT-4 the next date of a series: rule date after the instance's one, not before today, none past `until` or `count`; a monthly series clamps to short months and returns to its day
ACT-5 closing an instance (PATCH or PUT) adds the next one once, not again after a reopen; notes, outcome, rating, files and exact-time reminders are not copied; a series that is over goes on when its end is moved and the instance is closed again
ACT-6 the calendar (≤ 62 days) shows the later dates of open series as `projected`; a reopened instance that has a next one projects nothing
ACT-7 a reminder fires in the user's timezone: whole days are calendar days, the rest real minutes, all-day actions count from the set time
ACT-8 a due reminder is sent once; a save that does not change it keeps `sent_at`, a changed one waits again
ACT-9 reminders over 10 minutes late, of closed or hidden actions, or without a bot or chat id are dropped
ACT-10 a reminder that cannot be sent is tried 3 times, then marked failed and logged with its id; one whose message went out but whose answer from Telegram was lost counts as sent (each goes over a new connection); a failure of one does not hold the others
ACT-11 at most 5 files of at most 20 MB; they leave the disk with the file or the action
ACT-12 dates of an action, of its series and of the calendar are from 1970 to 2200, else 422 «… должно быть датой с 1970 по 2200 год.»
ACT-15 changing the type of a task attaches the default fields of the new type; values already filled in stay; empty default fields of the old type leave, except those of the saved task and those attached by hand

## How it works

- Single user, no roles. `/actions`: a board with columns by due date
  (Просрочено / Сегодня / Завтра / Ближайшие 7 дней / Позже / Без срока) and a
  FullCalendar, picked by tabs «Доска» / «Календарь» / «Доска и календарь»
  (the last only ≥1024px; its border drags, calendar 25–65% of the width,
  default 40%, kept in localStorage; logic in `lib/actionsLayout.ts`).
  The board shows only planned and in-progress actions.
- Dates are wall-clock `date` + `time` in `settings.timezone`; no time means
  all day. Only `other` may have no date; an interview needs a time.
- Board columns are computed on the client from the device date
  (`frontend/src/lib/actionBoard.ts`). Dates change only in the editor: no
  drag on the board or in the calendar.
- Progress: planned / in_progress / done / cancelled. Done or cancelled on a
  recurring action creates the next instance (copies time, duration,
  contacts, field values, offset reminders; not notes or exact-time
  reminders). The calendar shows future instances as ghosts (`projected`).
- Reminders: up to 5 per action, «за N мин/ч/дн до» or an exact time, both
  always available whatever the type or date. An all-day action counts the
  offset from `all_day_reminder_time`; an offset without a date waits for
  one. Each gets a UTC `fire_at`; one already past when saved is skipped, and
  missed ones are never sent later. Defaults per type live in settings.
- Custom fields with scope `action` can be limited to some types
  (`action_types`).
- On type change a new task gets the new type's default reminders only while
  the old defaults are untouched (`remindersForType` in `lib/actionDraft.ts`).
- Test task: link, text («Текст задания», plain, ≤ 16000) and up to 5 files
  (any type, ≤ 20 MB) in any mix; each shows only when filled or added via
  «+ Ссылка» / «+ Текст задания» / «+ Файл». A saved task uploads a file at
  once; a new one holds them and uploads after the first save. Files are not
  copied to the next recurring instance, stay (hidden) when the type changes,
  and are deleted from disk with the action.
- Applications get `next_action` (nearest open dated action): a badge on the
  card and the «Ближайшая задача» table column.

## Why

- 2026-11-18 decisions (no drag, Todoist-style recurrence, no catch-up of
  missed reminders, Telegram secrets in env, FullCalendar): `decisions.md`.
- 2026-11-20 test task attachments (any type, limits, kept on type change):
  `decisions.md`.
- 2026-12-23 a series is walked day by day, so a year such as 0001 cost the
  server seconds (ACT-12)
