BEGIN;

-- An answer belongs to a question the run served.
ALTER TABLE run_answers ADD CONSTRAINT run_answers_position_check CHECK (position >= 0);
ALTER TABLE run_answers ADD CONSTRAINT run_answers_question_fkey
  FOREIGN KEY (run_id, position) REFERENCES run_questions (run_id, position);

COMMIT;
