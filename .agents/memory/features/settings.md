# Settings (SET)
Per-account settings: time zone, reminders, mailing limits; the chat id is AUTH-15.

## Criteria
SET-1 `PUT /settings` changes only the sent keys; `default_reminders` only the sent types; a wrong value → 422 on its key, nothing is saved
SET-2 a new timezone or all-day time moves the waiting reminders, those of closed actions too: they may be reopened
