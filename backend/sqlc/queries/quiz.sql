-- name: CreatePlayer :one
INSERT INTO players (key_hash, created_at) VALUES (@key_hash, now()) RETURNING id;

-- name: PlayerByKeyHash :one
SELECT id FROM players WHERE key_hash = @key_hash;

-- name: CreateRun :exec
INSERT INTO runs (id, share_id, player_id, name, from_share, started_at)
VALUES (@id, @share_id, @player_id, @name, @from_share, @started_at);

-- name: LockRun :one
SELECT id, share_id, player_id, name, from_share, started_at, score, finished_at, end_reason
FROM runs
WHERE id = @id
FOR UPDATE;

-- name: ListRunAnswers :many
SELECT position, served_at, answered_at, option_index, correct
FROM run_answers
WHERE run_id = @run_id
ORDER BY position;

-- name: UpdateRun :exec
UPDATE runs
SET score = @score, finished_at = @finished_at, end_reason = @end_reason
WHERE id = @id;

-- name: UpsertRunAnswer :exec
INSERT INTO run_answers (run_id, position, served_at, answered_at, option_index, correct)
VALUES (@run_id, @position, @served_at, @answered_at, @option_index, @correct)
ON CONFLICT (run_id, position) DO UPDATE
SET answered_at = excluded.answered_at, option_index = excluded.option_index, correct = excluded.correct;

-- name: GetQuestion :one
SELECT run_id, position, type, target, prompt, options, correct_index
FROM run_questions
WHERE run_id = @run_id AND position = @position;

-- name: InsertQuestion :exec
INSERT INTO run_questions (run_id, position, type, target, prompt, options, correct_index)
VALUES (@run_id, @position, @type, @target, @prompt, @options, @correct_index);

-- name: ListQuestions :many
SELECT run_id, position, type, target, prompt, options, correct_index
FROM run_questions
WHERE run_id = @run_id
ORDER BY position;

-- Leaderboards rank players by their best ended, visible run: highest score, then earliest end, then id.
-- A run without an end counts as ended once its open answer is older than @late_after, at served_at + @late_after;
-- a run without an answer, or with a fresh one, has not ended.

-- name: GlobalTop :many
WITH ended AS (
  SELECT r.id, r.player_id, r.name, r.score, coalesce(r.finished_at, a.served_at + @late_after::interval) AS ended_at
  FROM runs r
  LEFT JOIN run_answers a ON a.run_id = r.id AND a.correct IS NULL
  WHERE NOT r.hidden
    AND (r.finished_at IS NOT NULL OR a.served_at + @late_after::interval < @now::timestamptz)
), best AS (
  SELECT DISTINCT ON (player_id) id, player_id, name, score, ended_at
  FROM ended
  ORDER BY player_id, score DESC, ended_at ASC, id ASC
)
SELECT player_id, name, score, rank() OVER (ORDER BY score DESC) AS rank
FROM best
ORDER BY score DESC, ended_at ASC, id ASC
LIMIT 100;

-- A run ranks as its player's best on the global list: one more than the other players with a better ended,
-- visible run. NOT MATERIALIZED inlines each read, so the count reads runs_global_player_score.
-- name: RunGlobalRank :one
WITH ended AS NOT MATERIALIZED (
  SELECT r.player_id, r.score
  FROM runs r
  LEFT JOIN run_answers a ON a.run_id = r.id AND a.correct IS NULL
  WHERE NOT r.hidden
    AND (r.finished_at IS NOT NULL OR a.served_at + @late_after::interval < @now::timestamptz)
), own AS (
  SELECT r.player_id,
    greatest(r.score, (SELECT max(e.score) FROM ended e WHERE e.player_id = r.player_id)) AS best
  FROM runs r
  WHERE r.id = @id
)
SELECT (1 + (SELECT count(DISTINCT e.player_id) FROM ended e
       WHERE e.player_id <> o.player_id AND e.score > o.best))::integer AS global_rank
FROM own o;

-- A player's latest run of any kind, and their best ended run; has_best is false while none has ended.
-- A player without a run has no row.
-- name: PlayerSummary :one
WITH latest AS (
  SELECT r.name FROM runs r WHERE r.player_id = @player_id ORDER BY r.started_at DESC, r.id DESC LIMIT 1
), ended AS (
  SELECT r.score
  FROM runs r
  LEFT JOIN run_answers a ON a.run_id = r.id AND a.correct IS NULL
  WHERE r.player_id = @player_id
    AND (r.finished_at IS NOT NULL OR a.served_at + @late_after::interval < @now::timestamptz)
)
SELECT l.name AS last_name,
  (SELECT count(*) > 0 FROM ended)::boolean AS has_best,
  (SELECT coalesce(max(score), 0) FROM ended)::integer AS best
FROM latest l;

-- A player's best visible ended run, the run behind their global rank.
-- name: PlayerWorldRun :one
SELECT r.id, r.score
FROM runs r
LEFT JOIN run_answers a ON a.run_id = r.id AND a.correct IS NULL
WHERE r.player_id = @player_id AND NOT r.hidden
  AND (r.finished_at IS NOT NULL OR a.served_at + @late_after::interval < @now::timestamptz)
ORDER BY r.score DESC, coalesce(r.finished_at, a.served_at + @late_after::interval) ASC, r.id ASC
LIMIT 1;

-- A finished run against its player's other ended runs: their best, and the best of those that ended before it.
-- A missing best reads as 0; has_previous is false when no other run ended before it.
-- name: RunBest :one
SELECT r.score,
  coalesce(max(o.score) FILTER (
    WHERE o.finished_at IS NOT NULL OR a.served_at + @late_after::interval < @now::timestamptz), 0)::integer AS other_best,
  (count(o.id) FILTER (
    WHERE coalesce(o.finished_at, a.served_at + @late_after::interval) < r.finished_at) > 0)::boolean AS has_previous,
  coalesce(max(o.score) FILTER (
    WHERE coalesce(o.finished_at, a.served_at + @late_after::interval) < r.finished_at), 0)::integer AS previous
FROM runs r
LEFT JOIN runs o ON o.player_id = r.player_id AND o.id <> r.id
LEFT JOIN run_answers a ON a.run_id = o.id AND a.correct IS NULL
WHERE r.id = @id
GROUP BY r.id;

-- A share link shows only a finished, visible run.
-- name: ShareRun :one
SELECT name, score
FROM runs
WHERE share_id = @share_id AND finished_at IS NOT NULL AND NOT hidden;
