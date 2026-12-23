# Applications (UI: «Отклики»)

The core of the tracker: one record per job application, shown as a kanban
board and as a table, with base and custom fields, notes, comments, filters
and full-text search. Moved here on 2026-11-22 from the MVP plan of
2026-11-12, with the later changes (companies, resumes, hh.ru import).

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

Dated decisions are in [../decisions.md](../decisions.md): no pagination,
plain-text notes, soft delete, the two-step creation, hh.ru import as a
bookmarklet.
