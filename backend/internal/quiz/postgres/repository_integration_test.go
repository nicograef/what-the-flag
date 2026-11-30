//go:build integration

package postgres

import (
	"context"
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/nicograef/what-the-flag/internal/country"
	"github.com/nicograef/what-the-flag/internal/postgres"
	"github.com/nicograef/what-the-flag/internal/quiz"
	"github.com/nicograef/what-the-flag/internal/quiz/postgres/internal/db"
)

// newPlayer stores a player under a random key hash.
func newPlayer(t *testing.T, d db.DBTX) quiz.PlayerID {
	t.Helper()
	hash := sha256.Sum256([]byte(uuid.NewString()))
	id, err := NewPlayers(d).Create(context.Background(), hash[:])
	if err != nil {
		t.Fatalf("create player: %v", err)
	}
	return id
}

// newRun stores a run of a fresh player.
func newRun(t *testing.T, repo *Repository) quiz.Run {
	t.Helper()
	now := time.Now().Truncate(time.Microsecond)
	r := quiz.Run{
		ID: quiz.RunID(uuid.New()), ShareID: quiz.ShareID(uuid.New()), Player: newPlayer(t, repo.db),
		Name: "repo test", StartedAt: now,
	}
	if err := repo.CreateRun(context.Background(), r); err != nil {
		t.Fatalf("create run: %v", err)
	}
	return r
}

// TestEveryTypeFitsTheSchema pins quiz.Types against the run_questions type and prompt CHECKs.
func TestEveryTypeFitsTheSchema(t *testing.T) {
	ctx := context.Background()
	repo := NewRepository(postgres.TestTx(t))
	run := newRun(t, repo)
	err := repo.InRun(ctx, run.ID, func(u quiz.UnitOfWork) error {
		for position, ty := range quiz.Types {
			q := quiz.Question{Type: ty, Target: "DE", Options: [4]string{"DE", "FR", "IT", "ES"}}
			if ty.PromptStored() {
				q.Prompt = string(ty.Prompt)
			}
			if err := u.AddQuestion(ctx, position, q); err != nil {
				return fmt.Errorf("type %s: %w", ty.ID(), err)
			}
			stored, ok, err := u.Question(ctx, position)
			if err != nil {
				return fmt.Errorf("type %s: %w", ty.ID(), err)
			}
			if !ok || stored != q {
				return fmt.Errorf("type %s stored as %+v, %t", ty.ID(), stored, ok)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestQuestionsByPosition(t *testing.T) {
	ctx := context.Background()
	repo := NewRepository(postgres.TestTx(t))
	run := newRun(t, repo)
	question := func(target string) quiz.Question {
		return quiz.Question{Type: quiz.Types[0], Target: target, Options: [4]string{target, "FR", "IT", "ES"}}
	}
	want := []quiz.Question{question("DE"), question("AT"), question("CH")}
	err := repo.InRun(ctx, run.ID, func(u quiz.UnitOfWork) error {
		// Position 4 follows a gap, so it is not one of the questions by position.
		for _, p := range []int{2, 0, 4, 1} {
			q := question("PL")
			if p < len(want) {
				q = want[p]
			}
			if err := u.AddQuestion(ctx, p, q); err != nil {
				return err
			}
		}
		got, err := u.Questions(ctx)
		if err != nil {
			return err
		}
		if !slices.Equal(got, want) {
			return fmt.Errorf("questions %+v, want %+v", got, want)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestInRunConcurrent(t *testing.T) {
	ctx := context.Background()
	pool := postgres.TestPool(t)
	repo := NewRepository(pool)
	cat, err := country.Load()
	if err != nil {
		t.Fatalf("load catalogue: %v", err)
	}
	// A *rand.Rand is not safe for concurrent use; the run's row lock serializes every draw.
	svc := quiz.NewService(repo, nil, cat, clock{}, rand.New(rand.NewPCG(1, 1))) //nolint:gosec // G404: a seeded test source.
	player := newPlayer(t, pool)
	run, err := svc.Start(ctx, func(context.Context) (quiz.PlayerID, error) { return player, nil }, "concurrent", false)
	if err != nil {
		t.Fatalf("start: %v", err)
	}

	var states [10]quiz.RunState
	var errs [10]error
	var wg sync.WaitGroup
	for i := range states {
		wg.Go(func() { states[i], errs[i] = svc.State(ctx, run) })
	}
	wg.Wait()
	for i, st := range states {
		if errs[i] != nil {
			t.Fatalf("read %d: %v", i, errs[i])
		}
		if st.Question == nil || st.Question.Position != 0 || *st.Question != *states[0].Question {
			t.Fatalf("read %d served %+v, want position 0 as read 0 served %+v", i, st.Question, states[0].Question)
		}
	}
	var served int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM run_answers WHERE run_id = $1", uuid.UUID(run)).Scan(&served); err != nil {
		t.Fatalf("count answers: %v", err)
	}
	if served != 1 {
		t.Fatalf("served %d answers, want 1", served)
	}
}

type clock struct{}

func (clock) Now() time.Time { return time.Now() }
