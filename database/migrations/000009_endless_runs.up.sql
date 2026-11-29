BEGIN;

-- A run is endless: it ends only on a wrong answer or a timeout.
ALTER TABLE runs DROP CONSTRAINT runs_end_reason_check;
ALTER TABLE runs ADD CONSTRAINT runs_end_reason_check CHECK (end_reason IN ('wrong', 'timeout'));

COMMIT;
