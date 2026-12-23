# Project memory

What a future session needs about **this project** and cannot recover from
the code or git. Generic rules that travel between projects live in the
workflow section of `AGENTS.md` and in the owner's own setup.

**Not auto-loaded.** Read this index, then only the files the task touches.

Plans are not memory: a large task's plan lives in the owner's private notes
outside the repository, only until its PR is merged, and backlog goes to `docs/todo.md` (workflow, Memory and docs).

## Index

| File | Holds | Read when |
|---|---|---|
| `checks.md` | Check commands and when to run them, what Docker commands the agent may run, URLs and the test account for live checks | running checks or the app |
| `architecture.md` | Stack and versions, base branch, UI language, country and personal-data law, what the code does not show: external services and integrations, deploy and environments, non-obvious constraints. No lists of modules, folders, or files | the task crosses modules or touches infrastructure |
| `decisions.md` | Decisions with a date and a reason, rejected options, tools the user declined for this project | before proposing an approach or a dependency |
| `conventions.md` | Code conventions that hold only in this project: its classes, limits, naming; mistakes a session already made here | writing code |
| `api.md` | The API contract shared by the backend and the frontend | changing an endpoint or a payload |
| `features/<area>.md` | One product area per file: acceptance criteria (behavior by role, rules and limits, UI texts), area decisions, a few entry points in the code | the task adds or changes behavior of that area — not for touching its code |

All of them are created by onboarding or by
the first task that has something to record. A new `features/` file gets a
row here right away:

| Area file | ID prefix | About |
|---|---|---|
| `features/applications.md` | APP | Applications: board, table, fields, filters, hh.ru import, settings |
| `features/companies.md` | CMP | Companies: record, contacts, two-step new application |
| `features/actions.md` | ACT | Actions: board by due date, calendar, recurrence, reminders |
| `features/resumes.md` | RES | Resumes: versions, files, history, archive |
| `features/mailings.md` | MAIL | Telegram mailings from the user's own account |
| `features/settings.md` | SET | Per-account settings |
| `features/search.md` | SRCH | Full-text search |
| `features/auth.md` | AUTH | Accounts, sign-in, data of one account only |
| `features/install.md` | INST | Install script, upgrade, run without Docker |

## How to write

- Record only the kinds of entry the workflow lists (`AGENTS.md`, "Memory
  and docs"): why, outside the repo, not searchable, a mistake that
  happened, acceptance criteria. A decision carries a date and a reason; without the reason nobody can tell
  later whether it still holds.
- A few lines per fact, imperative or declarative, no narrative of how it was
  found.
- Describe the project as it is now. An entry the task made wrong is
  rewritten or deleted in the same change; git keeps the history.
- One fact lives in one file. Elsewhere, link to it.
- English. UI texts are quoted in the UI language as the product shows them.
  Paths relative to the project root; a file, function, or route name is
  checked in the code before it is written down.
- `features/<area>.md` layout, about 30–60 lines:

  ```markdown
  # Refunds (REF)
  Admin returns money for a paid order, fully or partly.

  ## Criteria
  REF-1 admin, paid order → refund any amount ≤ paid − refunded; status `partially_refunded` or `refunded`
  REF-2 amount > remaining → 422 «Сумма возврата больше оплаченной»
  REF-3 [live] refund button hidden after a full refund

  ## Why
  2026-11-20 partial refunds only by admin: support asked, abuse risk (REF-1)

  ## Code
  app/Services/RefundService.php, resources/js/pages/orders/Refund.tsx
  ```

- Criteria: one line each, `ID condition → result`, starting at the line's
  start. The prefix (2–5 capitals) is the area's, listed in the index above;
  numbers are never reused — a dropped criterion is deleted, git keeps it.
  UI texts sit inside the criterion. Only behavior that can go wrong: rules,
  rights, errors, limits — not "the page shows a list". More than about 25
  criteria: split the area.
- A criterion with no automated test (layout, visibility) is tagged
  `[live]` (checked in the running app) or `[manual]`. Every other one has a
  test naming its ID; tests are not listed here. `docs-check.sh` reports
  gaps both ways.
- An old prose `features/` file is converted to this layout only when a task
  changes that area's behavior.

## Revision

Updating entries the current task changed is part of the task. So is
deleting, in the files the task opened, an entry of a kind the workflow does
not list or a duplicate of a fact held elsewhere — named in the report.
Deleting from `decisions.md`, merging files, or revising other files is a
revision and happens only with the user's explicit approval: list what would
go and why, wait for the answer.
