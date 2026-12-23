# Resumes (UI: «Резюме»)

What the user sends to companies: a name plus a link, a text and files, kept
as read-only versions so each application shows exactly what was sent.
API shapes: [../api.md](../api.md).

## How it works

- Tab `/resumes`: active resumes in picker order (drag to reorder), a
  collapsed «Архив (N)» below. The card `/resumes/{id}` edits the current
  version and shows «История»; `?version=N` opens an old version read-only.
- «Сохранить» posts the whole content; the server makes version N+1 only if
  name, link, text or file list differ (the note «Что изменилось» alone does
  not count) and answers 200 with the current version otherwise («Изменений
  нет»). `resumes.name` mirrors the current version's name.
- Files upload at once into `resume_files` (≤ 20 MB, any type) and join a
  version on save (≤ 5 per version). Removing one only drops it from the next
  version; bytes stay while the resume exists. Uploaded but never saved files
  stay as orphans (accepted: single user).
- The history's text diff is computed in the browser (LCS over lines, 2
  lines of context), so `GET resumes/{id}/versions` returns full texts.
- `application_resume.resume_version_id` (restrict): a new pick binds the
  current version, a kept pick keeps its version, an archived resume cannot
  be picked anew (422 «Резюме в архиве») but stays where it is.
- Delete only when `application_resume` has no row (soft-deleted
  applications count): `can_delete` in the dictionary; otherwise 422.

## Why

- 2026-11-21 versions, archive and the delete rule: `decisions.md`.
- No `PUT resumes/{id}` and no `GET resumes/{id}`: rename is a version; the
  card takes the resume from `GET dictionaries` and its versions from
  `GET resumes/{id}/versions`.
