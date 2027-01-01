-- +goose Up
CREATE TABLE jobs.job (
    id          bigint      GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    type        text        NOT NULL,
    -- json keeps the text as it was; jsonb refuses \u0000.
    data        json        NOT NULL,
    state       text        NOT NULL DEFAULT 'waiting'
                CHECK (state IN ('waiting', 'running', 'succeeded', 'failed')),
    -- Can contain seller data, so it is never logged.
    error       text,
    created_at  timestamptz NOT NULL DEFAULT now(),
    started_at  timestamptz,
    finished_at timestamptz
);

-- Partial, so that finished jobs do not slow the search for work.
CREATE INDEX job_waiting_idx ON jobs.job (id) WHERE state = 'waiting';
