-- A schedule is on the wall clock of the account; *_slot is such a planned time "2006-01-02 15:04".

-- +goose Up
-- The Telegram user an account posts as. The session itself is a file in the data folder, never here.
CREATE TABLE telegram_accounts (
    user_id INTEGER PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    name TEXT,
    username TEXT,
    connected_at TEXT NOT NULL,
    -- When Telegram was last asked whether the session is alive
    checked_at TEXT NOT NULL,
    revoked_at TEXT,
    -- Telegram asked to send nothing until this moment, and for how many minutes in all
    wait_until TEXT,
    wait_minutes INTEGER
) STRICT;

CREATE TABLE mailings (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    status TEXT NOT NULL,
    format TEXT NOT NULL,
    send_mode TEXT NOT NULL,
    text TEXT NOT NULL,
    schedule TEXT NOT NULL CHECK (json_valid(schedule)),
    last_sent_at TEXT,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
) STRICT;
CREATE INDEX mailings_user ON mailings (user_id, created_at);

CREATE TABLE mailing_files (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    -- Null until the file is saved into a mailing
    mailing_id INTEGER REFERENCES mailings (id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    path TEXT NOT NULL,
    size INTEGER NOT NULL,
    position INTEGER NOT NULL DEFAULT 0,
    created_at TEXT NOT NULL
) STRICT;
CREATE INDEX mailing_files_mailing ON mailing_files (mailing_id);

CREATE TABLE mailing_chats (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    mailing_id INTEGER NOT NULL REFERENCES mailings (id) ON DELETE CASCADE,
    peer_id INTEGER NOT NULL,
    title TEXT NOT NULL,
    type TEXT NOT NULL,
    username TEXT,
    topic_id INTEGER,
    topic_title TEXT,
    own_schedule TEXT CHECK (own_schedule IS NULL OR json_valid(own_schedule)),
    delete_previous INTEGER NOT NULL DEFAULT 0,
    -- Null while the chat is not paused
    paused_reason TEXT,
    consecutive_errors INTEGER NOT NULL DEFAULT 0,
    last_sent_at TEXT,
    -- JSON list of the messages of the last successful send
    last_message_ids TEXT NOT NULL DEFAULT '[]' CHECK (json_valid(last_message_ids)),
    -- The next planned time, its moment with the random delay, and the last planned time already handled
    planned_slot TEXT NOT NULL DEFAULT '',
    next_send_at TEXT,
    handled_slot TEXT NOT NULL DEFAULT ''
) STRICT;
CREATE INDEX mailing_chats_mailing ON mailing_chats (mailing_id);
CREATE INDEX mailing_chats_due ON mailing_chats (next_send_at) WHERE next_send_at IS NOT NULL;

CREATE TABLE mailing_sends (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    mailing_id INTEGER NOT NULL REFERENCES mailings (id) ON DELETE CASCADE,
    chat_id INTEGER REFERENCES mailing_chats (id) ON DELETE SET NULL,
    -- The sends one tick or one "send now" planned; they go in the order of their ids
    batch_id TEXT NOT NULL,
    chat_title TEXT NOT NULL,
    topic_title TEXT,
    planned_at TEXT NOT NULL,
    run_at TEXT NOT NULL,
    -- Set before the post goes out: a pending send that has it was cut off, and nobody knows whether it was posted
    attempted_at TEXT,
    -- The one retry after a short flood wait is used up
    is_retry INTEGER NOT NULL DEFAULT 0,
    status TEXT NOT NULL,
    sent_at TEXT,
    reason TEXT,
    warning TEXT,
    link TEXT,
    -- What was sent; files is a JSON list of {id, name}
    format TEXT NOT NULL,
    text TEXT NOT NULL,
    files TEXT NOT NULL DEFAULT '[]' CHECK (json_valid(files)),
    message_ids TEXT NOT NULL DEFAULT '[]' CHECK (json_valid(message_ids)),
    is_auto_paused INTEGER NOT NULL DEFAULT 0,
    -- The failure waits for the summary of its batch
    is_unreported INTEGER NOT NULL DEFAULT 0
) STRICT;
CREATE INDEX mailing_sends_log ON mailing_sends (mailing_id, planned_at);
CREATE INDEX mailing_sends_batch ON mailing_sends (batch_id);
CREATE INDEX mailing_sends_chat ON mailing_sends (chat_id);
CREATE INDEX mailing_sends_pending ON mailing_sends (user_id, run_at) WHERE status = 'pending';
CREATE INDEX mailing_sends_unreported ON mailing_sends (user_id) WHERE is_unreported = 1;
CREATE INDEX mailing_sends_sent ON mailing_sends (user_id, sent_at) WHERE status = 'sent';
