# Actions (UI: «Задачи»)

Concrete dated actions around a job search — interview («Собеседование»),
test task, reach out, follow-up, other — bound to an application, a company, or nothing. API shapes:
[../api.md](../api.md).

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
- 2026-11-20 test task attachments (any type, limits, kept on type change):
  `decisions.md`.
  missed reminders, Telegram secrets in env, FullCalendar): `decisions.md`.
