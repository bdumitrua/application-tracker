# Applications (UI: «Отклики»)

The core of the tracker: one record per job application, shown as a kanban
board and as a table, with base and custom fields, notes, comments, filters
and full-text search. Moved here on 2026-11-22 from the MVP plan of
2026-11-12, with the later changes (companies, resumes, hh.ru import).

## Criteria

APP-1 an application keeps every field; links lose tracking parameters (utm_*, hh.ru labels, click ids), the rest of a link stays as written, a page after `#` with its parameters too; the list has `company` without contacts
APP-2 a wrong field → 422 on that field; `contact_ids` of another company → «Контакты должны принадлежать выбранной компании»; unknown custom field → «Передано неизвестное поле»
APP-3 a move puts the card at the index and rewrites the columns 0..n-1; another stage (move or PUT) adds a `status_change` comment with both names, a PUT puts the card on top; a delete closes the gap
APP-4 filters and sorts of `api.md`; an unknown sort, direction or format → 422; checkbox `0` also finds records without the field
APP-5 another company → the application's actions move to it and lose the old contacts
APP-6 the list shows the nearest open dated action, all-day first within a day
APP-7 hh.ru import, sent by «Добавить» → application in the first stage, source hh.ru (added when missing); the same vacancy again → 200 with the existing one, nothing changes
APP-8 import finds the company by hh.ru employer id, then by name (and remembers the id), otherwise adds it; a deleted company is not reused
APP-12 `/import/hh#<json>` shows the company, job title, salary, place and link of the vacancy with a button «Добавить»; nothing is sent before it is pressed, then the application opens (the existing one for a repeated vacancy)
APP-13 an editor of any record opens only over its current copy (a failed refresh → the error with «Повторить»); a record changed elsewhere while the form is open updates the fields not touched in it when the user returns to the tab, the edits stay; a failed background refresh changes nothing on the screen

## How it works

- Board `/board` (the default page): columns are statuses; a card is dragged
  between and within columns and keeps its order (`PATCH
  applications/{id}/move`). Mobile: horizontal scroll with snap, touch drag
  with a press delay, and «Move to status» in the card menu.
- Table `/table`: sortable columns, a column picker (custom fields included),
  a click opens the application. «Company» sorts by company name.
- Filters and search are shared by the board and the table and live in the
  URL: status (`stage[]`), source, work format, resume, applied date range,
  salary range, company (`company[]`), and any radio, select, multiselect or
  checkbox custom field.
- Application page `/applications/{id}`: base fields, the company block
  ([companies.md](companies.md)), the custom fields attached to it (any field
  of the catalog can be added or removed), a plain-text note, and a comment
  timeline with automatic entries for status changes. Creating
  (`/applications/new`) is two steps — company, then vacancy — and fields
  marked «by default» are attached in advance.
- Base fields: company*, job title*, vacancy URL, source, work format
  (remote «Удалённо» / office / hybrid), salary from/to with currency
  (RUB/USD/EUR), resumes (bound to a version, see
  [resumes.md](resumes.md)), applied date, vacancy text, note; company
  contacts are picked from the company. `*` is required.
- Custom field types: string, text, number, date, url, checkbox, radio,
  select, multiselect; options are edited for radio, select and multiselect.
  A field's type cannot change once any application has a value for it.
  Deleting a field or an option shows how many applications use it and
  removes the values after confirmation.
- Settings: statuses (name, color, order), sources, custom fields (name,
  type, options, «by default»). A status with applications cannot be deleted
  («Сначала перенесите отклики из этого статуса»); deleting a source in use
  detaches it.
- Delete: confirmation, then soft delete; a deleted application is never
  shown again.
- Search covers every text: base fields, note, comments, custom values
  (option labels too) and the company name, with Russian and English
  stemming and highlights in the results.

## Why

- 2026-12-23 the import page asks first: any site can open its address with
  data of its own, and the page is signed in (owner, APP-12).
- 2026-12-23 a PUT replaces the whole record, so a form started from an old
  copy moved the card back to its old stage (APP-13).

Dated decisions are in [../decisions.md](../decisions.md): no pagination,
plain-text notes, soft delete, the two-step creation, hh.ru import as a
bookmarklet.
