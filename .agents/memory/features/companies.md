# Companies (UI: «Компании»)

A company is its own record that applications point to, so its data —
location, website, contacts — is filled once and reused. Moved here on
2026-11-22 from the companies plan of 2026-11-12.

## How it works

- A company has a name (required, unique ignoring case), website, country,
  city, about, notes, contacts, custom fields and a comment feed. Deleting is
  a soft delete and is refused (422) while the company has applications; the
  message names how many.
- Contacts are an ordered list inside the company: `name` (required, e.g.
  "Anna, HR") and `value` (free text: link, email, phone). They are edited
  inline on the company page: add, rename, remove, reorder.
- An application references one company (`company_id`, required) and links
  any of its contacts (`contact_ids`). Changing the company clears them;
  removing a contact from the company unlinks it from applications.
- New application, step 1: a combobox over existing companies. Picking one
  shows its form prefilled and editable; typing a new name offers
  «Create «X»» with an empty form; «Next» saves the company. Step 2 is the
  vacancy form with the company fixed at the top and a picker of its
  contacts. `/applications/new?company=<id>` (from a company page) starts at
  step 2.
- Application editor: a «Company» block with name, location, website and
  contacts; the name opens the company. The picker changes the company among
  existing ones only; a company is created only in the new-application flow
  or on the Companies tab.
- Tab `/companies`: a table like the applications table — column picker
  (company custom fields included), sort, full-text search with highlights
  (its own index, used only on this tab), filters by country and company
  custom fields, «New company». `/companies/{id}`: the form, contacts, custom
  fields, comments, and the company's applications (status, title, date,
  link) with «New application».
- Custom fields share one catalog; each has a `scope` (`application` or
  `company`, fixed at creation). Settings shows the two lists.
- Application search matches the company name; renaming a company reindexes
  its applications.

## Why

Dated decisions are in [../decisions.md](../decisions.md) (2026-11-12:
companies as a separate entity, the two-step creation).
