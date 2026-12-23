-- +goose Up
-- The id Telegram gives the user an account posts as; null for an account connected before it was stored, until
-- Telegram is asked next time.
ALTER TABLE telegram_accounts ADD COLUMN telegram_id INTEGER;
-- The end of the session is not told to the owner yet
ALTER TABLE telegram_accounts ADD COLUMN is_unreported INTEGER NOT NULL DEFAULT 0;
-- Who posted last_message_ids: another Telegram user has other messages under the same ids. Null in rows from before the
-- column: then it was the user of telegram_accounts.
ALTER TABLE mailing_chats ADD COLUMN last_message_by INTEGER;
-- Planned by "send now", not by the schedule
ALTER TABLE mailing_sends ADD COLUMN is_manual INTEGER NOT NULL DEFAULT 0;
-- A failed send that may be out all the same: the answer of Telegram is lost
ALTER TABLE mailing_sends ADD COLUMN is_uncertain INTEGER NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE mailing_sends DROP COLUMN is_uncertain;
ALTER TABLE mailing_sends DROP COLUMN is_manual;
ALTER TABLE mailing_chats DROP COLUMN last_message_by;
ALTER TABLE telegram_accounts DROP COLUMN is_unreported;
ALTER TABLE telegram_accounts DROP COLUMN telegram_id;
