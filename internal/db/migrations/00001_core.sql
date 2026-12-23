-- Timestamps are UTC text "2006-01-02T15:04:05Z", so they sort as strings. Dates and times of actions are wall-clock
-- in the account's timezone. A *_key column is the lowercased name: SQLite compares only ASCII case-insensitively.

-- +goose Up
CREATE TABLE users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    email TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    telegram_chat_id TEXT,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
) STRICT;

-- The cookie holds a random token, the table only its SHA-256.
CREATE TABLE sessions (
    token_hash TEXT PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    created_at TEXT NOT NULL,
    last_used_at TEXT NOT NULL,
    expires_at TEXT NOT NULL
) STRICT;
CREATE INDEX sessions_user ON sessions (user_id);
CREATE INDEX sessions_expires ON sessions (expires_at);

CREATE TABLE settings (
    user_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    key TEXT NOT NULL,
    value TEXT NOT NULL CHECK (json_valid(value)),
    PRIMARY KEY (user_id, key)
) STRICT, WITHOUT ROWID;

CREATE TABLE statuses (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    name_key TEXT NOT NULL,
    color TEXT NOT NULL,
    position INTEGER NOT NULL DEFAULT 0,
    UNIQUE (user_id, name_key)
) STRICT;

CREATE TABLE sources (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    name_key TEXT NOT NULL,
    position INTEGER NOT NULL DEFAULT 0,
    UNIQUE (user_id, name_key)
) STRICT;

CREATE TABLE custom_fields (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    name_key TEXT NOT NULL,
    type TEXT NOT NULL,
    scope TEXT NOT NULL,
    is_default INTEGER NOT NULL DEFAULT 0,
    -- JSON list of action types, scope "action" only; empty = every type
    action_types TEXT NOT NULL DEFAULT '[]' CHECK (json_valid(action_types)),
    position INTEGER NOT NULL DEFAULT 0,
    UNIQUE (user_id, name_key)
) STRICT;

CREATE TABLE custom_field_options (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    custom_field_id INTEGER NOT NULL REFERENCES custom_fields (id) ON DELETE CASCADE,
    label TEXT NOT NULL,
    position INTEGER NOT NULL DEFAULT 0
) STRICT;
CREATE INDEX custom_field_options_field ON custom_field_options (custom_field_id);

CREATE TABLE companies (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    name_key TEXT NOT NULL,
    website TEXT,
    country TEXT,
    city TEXT,
    about TEXT,
    notes TEXT,
    -- Not unique: a deleted company keeps its employer id
    hh_employer_id TEXT,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    deleted_at TEXT
) STRICT;
CREATE UNIQUE INDEX companies_live_name ON companies (user_id, name_key) WHERE deleted_at IS NULL;
CREATE INDEX companies_hh_employer ON companies (user_id, hh_employer_id);

CREATE TABLE company_contacts (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    company_id INTEGER NOT NULL REFERENCES companies (id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    value TEXT,
    position INTEGER NOT NULL DEFAULT 0
) STRICT;
CREATE INDEX company_contacts_company ON company_contacts (company_id);

-- A row means "the field is attached"; its value may still be JSON null. Same for the other *_field_values.
CREATE TABLE company_field_values (
    company_id INTEGER NOT NULL REFERENCES companies (id) ON DELETE CASCADE,
    custom_field_id INTEGER NOT NULL REFERENCES custom_fields (id) ON DELETE CASCADE,
    value TEXT NOT NULL DEFAULT 'null' CHECK (json_valid(value)),
    PRIMARY KEY (company_id, custom_field_id)
) STRICT, WITHOUT ROWID;
CREATE INDEX company_field_values_field ON company_field_values (custom_field_id);

CREATE TABLE resumes (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    -- Mirrors the name of the current version
    name TEXT NOT NULL,
    name_key TEXT NOT NULL,
    position INTEGER NOT NULL DEFAULT 0,
    archived_at TEXT,
    UNIQUE (user_id, name_key)
) STRICT;

CREATE TABLE resume_versions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    resume_id INTEGER NOT NULL REFERENCES resumes (id) ON DELETE CASCADE,
    number INTEGER NOT NULL,
    name TEXT NOT NULL,
    url TEXT,
    text TEXT,
    note TEXT,
    created_at TEXT NOT NULL,
    UNIQUE (resume_id, number)
) STRICT;

CREATE TABLE resume_files (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    resume_id INTEGER NOT NULL REFERENCES resumes (id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    path TEXT NOT NULL,
    size INTEGER NOT NULL,
    created_at TEXT NOT NULL
) STRICT;
CREATE INDEX resume_files_resume ON resume_files (resume_id);

CREATE TABLE resume_version_files (
    resume_version_id INTEGER NOT NULL REFERENCES resume_versions (id) ON DELETE CASCADE,
    resume_file_id INTEGER NOT NULL REFERENCES resume_files (id) ON DELETE CASCADE,
    PRIMARY KEY (resume_version_id, resume_file_id)
) STRICT, WITHOUT ROWID;
CREATE INDEX resume_version_files_file ON resume_version_files (resume_file_id);

CREATE TABLE applications (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    company_id INTEGER NOT NULL REFERENCES companies (id) ON DELETE RESTRICT,
    job_title TEXT NOT NULL,
    vacancy_url TEXT,
    source_id INTEGER REFERENCES sources (id) ON DELETE SET NULL,
    work_format TEXT,
    salary_from INTEGER,
    salary_to INTEGER,
    salary_currency TEXT,
    applied_at TEXT,
    description TEXT,
    notes TEXT,
    -- Null only on deleted applications whose status was deleted later
    status_id INTEGER REFERENCES statuses (id) ON DELETE SET NULL,
    -- Order inside the status column, 0..n-1 over live applications
    position INTEGER NOT NULL DEFAULT 0,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    deleted_at TEXT
) STRICT;
CREATE INDEX applications_board ON applications (user_id, status_id, position);
CREATE INDEX applications_company ON applications (company_id);
CREATE INDEX applications_source ON applications (source_id);

CREATE TABLE application_contacts (
    application_id INTEGER NOT NULL REFERENCES applications (id) ON DELETE CASCADE,
    company_contact_id INTEGER NOT NULL REFERENCES company_contacts (id) ON DELETE CASCADE,
    PRIMARY KEY (application_id, company_contact_id)
) STRICT, WITHOUT ROWID;
CREATE INDEX application_contacts_contact ON application_contacts (company_contact_id);

CREATE TABLE application_resumes (
    application_id INTEGER NOT NULL REFERENCES applications (id) ON DELETE CASCADE,
    resume_id INTEGER NOT NULL REFERENCES resumes (id) ON DELETE RESTRICT,
    resume_version_id INTEGER NOT NULL REFERENCES resume_versions (id) ON DELETE RESTRICT,
    PRIMARY KEY (application_id, resume_id)
) STRICT, WITHOUT ROWID;
CREATE INDEX application_resumes_resume ON application_resumes (resume_id);
CREATE INDEX application_resumes_version ON application_resumes (resume_version_id);

CREATE TABLE application_field_values (
    application_id INTEGER NOT NULL REFERENCES applications (id) ON DELETE CASCADE,
    custom_field_id INTEGER NOT NULL REFERENCES custom_fields (id) ON DELETE CASCADE,
    value TEXT NOT NULL DEFAULT 'null' CHECK (json_valid(value)),
    PRIMARY KEY (application_id, custom_field_id)
) STRICT, WITHOUT ROWID;
CREATE INDEX application_field_values_field ON application_field_values (custom_field_id);

CREATE TABLE comments (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    -- Exactly one owner
    application_id INTEGER REFERENCES applications (id) ON DELETE CASCADE,
    company_id INTEGER REFERENCES companies (id) ON DELETE CASCADE,
    type TEXT NOT NULL,
    body TEXT,
    meta TEXT CHECK (meta IS NULL OR json_valid(meta)),
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    CHECK ((application_id IS NULL) <> (company_id IS NULL))
) STRICT;
CREATE INDEX comments_application ON comments (application_id) WHERE application_id IS NOT NULL;
CREATE INDEX comments_company ON comments (company_id) WHERE company_id IS NOT NULL;

CREATE TABLE actions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    type TEXT NOT NULL,
    title TEXT NOT NULL,
    progress TEXT NOT NULL DEFAULT 'planned',
    application_id INTEGER REFERENCES applications (id) ON DELETE SET NULL,
    company_id INTEGER REFERENCES companies (id) ON DELETE SET NULL,
    date TEXT,
    time TEXT,
    duration_minutes INTEGER,
    details TEXT NOT NULL DEFAULT '{}' CHECK (json_valid(details)),
    notes TEXT,
    recurrence TEXT CHECK (recurrence IS NULL OR json_valid(recurrence)),
    -- A closed instance creates the next one only once, even after a reopen and a second close
    is_next_created INTEGER NOT NULL DEFAULT 0,
    completed_at TEXT,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
) STRICT;
CREATE INDEX actions_due ON actions (user_id, progress, date);
CREATE INDEX actions_application ON actions (application_id);
CREATE INDEX actions_company ON actions (company_id);

CREATE TABLE action_contacts (
    action_id INTEGER NOT NULL REFERENCES actions (id) ON DELETE CASCADE,
    company_contact_id INTEGER NOT NULL REFERENCES company_contacts (id) ON DELETE CASCADE,
    PRIMARY KEY (action_id, company_contact_id)
) STRICT, WITHOUT ROWID;
CREATE INDEX action_contacts_contact ON action_contacts (company_contact_id);

CREATE TABLE action_field_values (
    action_id INTEGER NOT NULL REFERENCES actions (id) ON DELETE CASCADE,
    custom_field_id INTEGER NOT NULL REFERENCES custom_fields (id) ON DELETE CASCADE,
    value TEXT NOT NULL DEFAULT 'null' CHECK (json_valid(value)),
    PRIMARY KEY (action_id, custom_field_id)
) STRICT, WITHOUT ROWID;
CREATE INDEX action_field_values_field ON action_field_values (custom_field_id);

CREATE TABLE action_reminders (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    action_id INTEGER NOT NULL REFERENCES actions (id) ON DELETE CASCADE,
    -- Exactly one kind: an offset before the action, or an exact wall-clock time "2006-01-02 15:04"
    offset_minutes INTEGER,
    fire_at_local TEXT,
    -- UTC; null while an offset waits for the action to get a date
    fire_at TEXT,
    attempts INTEGER NOT NULL DEFAULT 0,
    sent_at TEXT,
    skipped_at TEXT,
    failed_at TEXT,
    CHECK ((offset_minutes IS NULL) <> (fire_at_local IS NULL))
) STRICT;
CREATE INDEX action_reminders_action ON action_reminders (action_id);
CREATE INDEX action_reminders_due ON action_reminders (fire_at)
    WHERE sent_at IS NULL AND skipped_at IS NULL AND failed_at IS NULL;

CREATE TABLE action_files (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    action_id INTEGER NOT NULL REFERENCES actions (id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    path TEXT NOT NULL,
    size INTEGER NOT NULL,
    created_at TEXT NOT NULL
) STRICT;
CREATE INDEX action_files_action ON action_files (action_id);
