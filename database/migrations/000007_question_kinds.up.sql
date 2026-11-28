BEGIN;

-- prompt holds the shown code of every value-prompt and calling-code-referent type; other types derive it from the target.
ALTER TABLE quiz_questions DROP CONSTRAINT quiz_questions_type_check;
ALTER TABLE quiz_questions ADD CONSTRAINT quiz_questions_type_check CHECK (type IN (
  'flag_name', 'name_flag', 'name_region',
  'name_capital', 'capital_name', 'flag_region', 'name_currency',
  'flag_capital', 'capital_flag', 'name_language', 'capital_region',
  'flag_currency', 'flag_language', 'capital_currency', 'capital_language',
  'regional_language_name',
  'name_calling_code', 'calling_code_name', 'region_not_name',
  'name_neighbour', 'name_not_neighbour', 'capital_neighbour', 'capital_not_neighbour',
  'calling_code_capital', 'calling_code_neighbour', 'calling_code_not_neighbour',
  'currency_name', 'currency_not_name', 'name_not_language'
));

ALTER TABLE quiz_questions DROP CONSTRAINT quiz_questions_prompt_check;
ALTER TABLE quiz_questions ADD CONSTRAINT quiz_questions_prompt_check CHECK ((prompt IS NOT NULL) = (type IN (
  'regional_language_name', 'calling_code_name', 'region_not_name',
  'calling_code_capital', 'calling_code_neighbour', 'calling_code_not_neighbour',
  'currency_name', 'currency_not_name'
)));

COMMIT;
