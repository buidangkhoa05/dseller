-- +goose Up
-- How often the job was taken. Together with the id it is the claim of one server.
ALTER TABLE jobs.job ADD COLUMN attempt integer NOT NULL DEFAULT 0;

-- Waiting: run the job from this time. Running: the claim ends at this time.
ALTER TABLE jobs.job ADD COLUMN due_at timestamptz NOT NULL DEFAULT now();

-- These jobs were taken once, before attempts were counted.
UPDATE jobs.job SET attempt = 1 WHERE state <> 'waiting';

DROP INDEX jobs.job_waiting_idx;

-- Partial, so that finished jobs do not slow the search for work.
CREATE INDEX job_due_idx ON jobs.job (due_at, id) WHERE state IN ('waiting', 'running');
