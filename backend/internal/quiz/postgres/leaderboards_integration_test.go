//go:build integration

package postgres

import (
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/nicograef/what-the-flag/internal/postgres"
	"github.com/nicograef/what-the-flag/internal/quiz"
)

// Leaderboard tests store runs at scores from 10000 in a rolled-back transaction,
// so the runs other tests commit, all far below, never rank among them.
const base = 10000

// board stores runs for one test inside its transaction.
type board struct {
	t   *testing.T
	tx  pgx.Tx
	now time.Time
}

func newBoard(t *testing.T) *board {
	t.Helper()
	return &board{t: t, tx: postgres.TestTx(t), now: time.Now().Truncate(time.Microsecond)}
}

// spec is a stored run. A zero player stores it for a fresh player. A zero end leaves it unfinished;
// open, when set, is the age of its open answer.
type spec struct {
	player quiz.PlayerID
	name   string
	score  int
	end    time.Duration // finished this long before now
	open   time.Duration // served this long before now, unanswered
	hidden bool
}

// run stores s; share_id and from_share keep their column defaults.
func (b *board) run(s spec) quiz.RunID {
	b.t.Helper()
	ctx := b.t.Context()
	id := uuid.New()
	var finished *time.Time
	var reason *string
	if s.end > 0 {
		finished, reason = new(b.now.Add(-s.end)), new("wrong")
	}
	if s.player == (quiz.PlayerID{}) {
		s.player = newPlayer(b.t, b.tx)
	}
	_, err := b.tx.Exec(ctx, `
		INSERT INTO runs (id, player_id, name, started_at, score, finished_at, end_reason, hidden)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		id, uuid.UUID(s.player), s.name, b.now.Add(-time.Hour), s.score, finished, reason, s.hidden)
	if err != nil {
		b.t.Fatalf("insert run %s: %v", s.name, err)
	}
	if s.open > 0 {
		// An answer references the question the run served at its position.
		if _, err := b.tx.Exec(ctx, `
			INSERT INTO run_questions (run_id, position, type, target, options, correct_index)
			VALUES ($1, $2, 'flag_name', 'DE', ARRAY['DE', 'FR', 'IT', 'ES'], 0)`, id, s.score); err != nil {
			b.t.Fatalf("insert open question of %s: %v", s.name, err)
		}
		if _, err := b.tx.Exec(ctx, `INSERT INTO run_answers (run_id, position, served_at) VALUES ($1, $2, $3)`,
			id, s.score, b.now.Add(-s.open)); err != nil {
			b.t.Fatalf("insert open answer of %s: %v", s.name, err)
		}
	}
	return quiz.RunID(id)
}

// wantGlobal fails the test unless the global list's rows of this test's runs are want.
func (b *board) wantGlobal(l *Leaderboards, own *quiz.PlayerID, want []quiz.Entry) {
	b.t.Helper()
	if got := b.global(l, own); !reflect.DeepEqual(got, want) {
		b.t.Fatalf("global = %+v, want %+v", got, want)
	}
}

// global returns the global list's rows of this test's runs, which rank above every other.
func (b *board) global(l *Leaderboards, own *quiz.PlayerID) []quiz.Entry {
	b.t.Helper()
	entries, err := l.Global(b.t.Context(), b.now, own)
	if err != nil {
		b.t.Fatalf("global list: %v", err)
	}
	var kept []quiz.Entry
	for _, e := range entries {
		if e.Score >= base {
			kept = append(kept, e)
		}
	}
	return kept
}

func TestLeaderboard(t *testing.T) {
	t.Run("equal scores share a rank and ties order by earlier end", func(t *testing.T) {
		b := newBoard(t)
		l := NewLeaderboards(b.tx)
		b.run(spec{name: "later", score: base + 2, end: time.Minute})
		b.run(spec{name: "earlier", score: base + 2, end: 2 * time.Minute})
		third := b.run(spec{name: "third", score: base + 1, end: 3 * time.Minute})

		want := []quiz.Entry{
			{Rank: 1, Name: "earlier", Score: base + 2},
			{Rank: 1, Name: "later", Score: base + 2},
			{Rank: 3, Name: "third", Score: base + 1},
		}
		b.wantGlobal(l, nil, want)
		if rank, err := l.GlobalRank(t.Context(), third, b.now); err != nil || rank != 3 {
			t.Fatalf("global rank of third = %d, %v; want 3", rank, err)
		}
	})

	t.Run("the 101st row is cut", func(t *testing.T) {
		b := newBoard(t)
		l := NewLeaderboards(b.tx)
		for i := range 101 {
			b.run(spec{name: fmt.Sprintf("run %d", i), score: base + i, end: time.Minute})
		}
		global := b.global(l, nil)
		if len(global) != 100 || global[0].Score != base+100 || global[99].Score != base+1 {
			t.Fatalf("global holds %d rows from %d to %d, want 100 from %d to %d",
				len(global), global[0].Score, global[len(global)-1].Score, base+100, base+1)
		}
	})

	t.Run("a hidden and an unended run are absent", func(t *testing.T) {
		b := newBoard(t)
		l := NewLeaderboards(b.tx)
		b.run(spec{name: "shown", score: base, end: time.Minute})
		b.run(spec{name: "hidden", score: base + 3, end: time.Minute, hidden: true})
		b.run(spec{name: "fresh answer", score: base + 2, open: 16 * time.Second})
		b.run(spec{name: "no answer", score: base + 1})
		want := []quiz.Entry{{Rank: 1, Name: "shown", Score: base}}
		b.wantGlobal(l, nil, want)
	})

	t.Run("a player's second run counts on the global list", func(t *testing.T) {
		b := newBoard(t)
		l := NewLeaderboards(b.tx)
		player := newPlayer(t, b.tx)
		b.run(spec{name: "other", score: base + 5, end: 3 * time.Minute})
		b.run(spec{player: player, name: "first", score: base + 1, end: 2 * time.Minute})
		second := b.run(spec{player: player, name: "second", score: base + 9, end: time.Minute})
		want := []quiz.Entry{{Rank: 1, Name: "second", Score: base + 9}, {Rank: 2, Name: "other", Score: base + 5}}
		b.wantGlobal(l, nil, want)
		if rank, err := l.GlobalRank(t.Context(), second, b.now); err != nil || rank != 1 {
			t.Fatalf("global rank of the second run = %d, %v; want 1", rank, err)
		}
	})

	t.Run("an open answer older than 17 s counts as ended at served_at + 17 s", func(t *testing.T) {
		b := newBoard(t)
		l := NewLeaderboards(b.tx)
		b.run(spec{name: "ended 500 ms ago", score: base, end: 500 * time.Millisecond})
		b.run(spec{name: "expired 1 s ago", score: base, open: 18 * time.Second})
		b.run(spec{name: "ended 2 s ago", score: base, end: 2 * time.Second})
		want := []quiz.Entry{
			{Rank: 1, Name: "ended 2 s ago", Score: base},
			{Rank: 1, Name: "expired 1 s ago", Score: base},
			{Rank: 1, Name: "ended 500 ms ago", Score: base},
		}
		b.wantGlobal(l, nil, want)
	})

	t.Run("own marks only the requester's player", func(t *testing.T) {
		b := newBoard(t)
		l := NewLeaderboards(b.tx)
		me := newPlayer(t, b.tx)
		b.run(spec{name: "leader", score: base + 1, end: time.Minute})
		b.run(spec{name: "other", score: base, end: 2 * time.Minute})
		b.run(spec{player: me, name: "me", score: base, end: time.Minute})
		want := []quiz.Entry{
			{Rank: 1, Name: "leader", Score: base + 1},
			{Rank: 2, Name: "other", Score: base},
			{Rank: 2, Name: "me", Score: base, Own: true},
		}
		b.wantGlobal(l, &me, want)
	})
}

func TestLeaderboardOnePerPlayer(t *testing.T) {
	ctx := t.Context()
	b := newBoard(t)
	l := NewLeaderboards(b.tx)
	ada, bea, cara := newPlayer(t, b.tx), newPlayer(t, b.tx), newPlayer(t, b.tx)
	low := b.run(spec{player: ada, name: "ada low", score: base + 1, end: time.Minute})
	b.run(spec{player: ada, name: "ada high", score: base + 5, end: time.Minute})
	other := b.run(spec{player: bea, name: "bea", score: base + 3, end: time.Minute})

	want := []quiz.Entry{{Rank: 1, Name: "ada high", Score: base + 5}, {Rank: 2, Name: "bea", Score: base + 3}}
	b.wantGlobal(l, nil, want)
	if rank, err := l.GlobalRank(ctx, low, b.now); err != nil || rank != 1 {
		t.Fatalf("global rank of ada's lower run = %d, %v; want 1, the rank of her best", rank, err)
	}
	if rank, err := l.GlobalRank(ctx, other, b.now); err != nil || rank != 2 {
		t.Fatalf("global rank of bea's run = %d, %v; want 2", rank, err)
	}

	// Equal scores of one player keep the earlier end.
	b.run(spec{player: cara, name: "cara late", score: base + 4, end: time.Minute})
	b.run(spec{player: cara, name: "cara early", score: base + 4, end: 2 * time.Minute})
	want = []quiz.Entry{
		{Rank: 1, Name: "ada high", Score: base + 5},
		{Rank: 2, Name: "cara early", Score: base + 4},
		{Rank: 3, Name: "bea", Score: base + 3},
	}
	b.wantGlobal(l, nil, want)
}
