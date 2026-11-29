package quiz

import (
	"context"
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/nicograef/what-the-flag/internal/country"
)

type fixedClock struct{ now time.Time }

func (c *fixedClock) Now() time.Time { return c.now }

// as returns a PlayerFunc that always returns p.
func as(p PlayerID) PlayerFunc {
	return func(context.Context) (PlayerID, error) { return p, nil }
}

func TestService(t *testing.T) {
	cat, err := country.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	ctx := context.Background()
	t0 := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	nicoID := PlayerID(uuid.New())
	nico := as(nicoID)
	setup := func() (*Service, *memory, *fixedClock) {
		mem, clock := newMemory(), &fixedClock{now: t0}
		return NewService(mem, mem, cat, clock, newRand(1)), mem, clock
	}
	state := func(t *testing.T, s *Service, id RunID) RunState {
		t.Helper()
		st, err := s.State(ctx, id)
		if err != nil {
			t.Fatalf("State: %v", err)
		}
		return st
	}
	t.Run("Start creates a run", func(t *testing.T) {
		s, mem, _ := setup()
		runID, err := s.Start(ctx, nico, "  Nico  ", true)
		if err != nil {
			t.Fatalf("Start: %v", err)
		}
		got := *mem.runs[runID]
		want := Run{ID: runID, ShareID: got.ShareID, Player: nicoID, Name: "Nico", FromShare: true, StartedAt: t0}
		if got.ShareID == (ShareID{}) || !reflect.DeepEqual(got, want) {
			t.Errorf("run %+v; want %+v with a non-zero share id", got, want)
		}
	})

	t.Run("State serves, keeps and advances the question", func(t *testing.T) {
		s, mem, clock := setup()
		runID, err := s.Start(ctx, nico, "Nico", false)
		if err != nil {
			t.Fatalf("Start: %v", err)
		}
		first := state(t, s, runID)
		stored := mem.questions[runID][0]
		want := &Served{Position: 0, Question: stored, Deadline: t0.Add(Limit)}
		if !reflect.DeepEqual(first.Question, want) || first.Result != nil {
			t.Fatalf("first read = %+v, want question %+v", first, want)
		}
		clock.now = t0.Add(time.Second)
		if again := state(t, s, runID); !reflect.DeepEqual(again.Question, want) {
			t.Fatalf("second read question = %+v, want %+v", again.Question, want)
		}
		if _, err := s.Answer(ctx, runID, 0, new(stored.Correct)); err != nil {
			t.Fatalf("Answer: %v", err)
		}
		next := state(t, s, runID)
		if next.Score != 1 || next.Question == nil || next.Question.Position != 1 ||
			next.Question.Question != mem.questions[runID][1] || !next.Question.Deadline.Equal(clock.now.Add(Limit)) {
			t.Errorf("after a correct answer = %+v, want score 1 and stored position 1", next)
		}
	})

	t.Run("a run plays on after every country was a target", func(t *testing.T) {
		mem, clock := newMemory(), &fixedClock{now: t0}
		s := NewService(mem, mem, fivePool("R1", "R2", "R3", "R4", "R5"), clock, newRand(1))
		runID, err := s.Start(ctx, nico, "Nico", false)
		if err != nil {
			t.Fatalf("Start: %v", err)
		}
		for position := range 5 {
			st := state(t, s, runID)
			clock.now = clock.now.Add(time.Second)
			if _, err := s.Answer(ctx, runID, position, new(st.Question.Question.Correct)); err != nil {
				t.Fatalf("Answer %d: %v", position, err)
			}
		}
		st := state(t, s, runID)
		if st.Result != nil || st.Question == nil || st.Question.Position != 5 {
			t.Fatalf("State = question %+v, result %+v; want the question at position 5", st.Question, st.Result)
		}
		if got, fifth := st.Question.Question.Target, mem.questions[runID][4].Target; got == fifth {
			t.Errorf("position 5 target = %s, the target of position 4", got)
		}
	})
}
