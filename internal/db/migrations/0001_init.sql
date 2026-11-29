-- First migration: a tiny key/value table for instance settings.
-- Real tables (users, keys, projects, pages...) get their own numbered files.
CREATE TABLE instance_settings (
    key        TEXT PRIMARY KEY,
    value      JSONB NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
