BEGIN;

-- Each run holds the questions it served; quizzes and their creator runs go.
CREATE TABLE run_questions (
  run_id uuid REFERENCES runs,
  position smallint CHECK (position >= 0),
  type text NOT NULL,
  target text NOT NULL,
  prompt text NULL,
  options text[] NOT NULL CHECK (cardinality(options) = 4),
  correct_index smallint NOT NULL CHECK (correct_index BETWEEN 0 AND 3),
  PRIMARY KEY (run_id, position),
  CONSTRAINT run_questions_type_check CHECK (type IN (
    'flag_name', 'name_flag', 'name_region',
    'name_capital', 'capital_name', 'flag_region', 'name_currency',
    'flag_capital', 'capital_flag', 'name_language', 'capital_region',
    'flag_currency', 'flag_language', 'capital_currency', 'capital_language',
    'regional_language_name',
    'name_calling_code', 'calling_code_name', 'region_not_name',
    'name_neighbour', 'name_not_neighbour', 'capital_neighbour', 'capital_not_neighbour',
    'calling_code_capital', 'calling_code_neighbour', 'calling_code_not_neighbour',
    'currency_name', 'currency_not_name', 'name_not_language'
  )),
  -- prompt holds the shown code of every value-prompt and calling-code-referent type; other types derive it from the target.
  CONSTRAINT run_questions_prompt_check CHECK ((prompt IS NOT NULL) = (type IN (
    'regional_language_name', 'calling_code_name', 'region_not_name',
    'calling_code_capital', 'calling_code_neighbour', 'calling_code_not_neighbour',
    'currency_name', 'currency_not_name'
  )))
);

INSERT INTO run_questions (run_id, position, type, target, prompt, options, correct_index)
SELECT a.run_id, a.position, q.type, q.target, q.prompt, q.options, q.correct_index
FROM run_answers a
JOIN runs r ON r.id = a.run_id
JOIN quiz_questions q ON q.quiz_id = r.quiz_id AND q.position = a.position;

-- The volatile default draws a separate share id for every existing run.
ALTER TABLE runs ADD COLUMN share_id uuid NOT NULL UNIQUE DEFAULT gen_random_uuid();

ALTER TABLE runs ADD COLUMN from_share boolean NOT NULL DEFAULT false;
UPDATE runs SET from_share = true WHERE NOT creator;

DROP INDEX runs_one_creator;
DROP INDEX runs_quiz_score;
DROP INDEX runs_global_player_score;
ALTER TABLE runs DROP COLUMN quiz_id;
ALTER TABLE runs DROP COLUMN creator;
DROP TABLE quiz_questions;
DROP TABLE quizzes;

-- A global rank counts the players with a better visible run.
CREATE INDEX runs_global_player_score ON runs (score DESC, player_id) WHERE NOT hidden;

COMMIT;
