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

// serviceStart is the fixed clock's time when a service test starts.
var serviceStart = time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

// newTestService returns a service over an in-memory store and cat, with its clock at serviceStart.
func newTestService(cat Catalogue) (*Service, *memory, *fixedClock) {
	mem, clock := newMemory(), &fixedClock{now: serviceStart}
	return NewService(mem, mem, cat, clock, newRand(1)), mem, clock
}

// loadedCatalogue returns the embedded catalogue.
func loadedCatalogue(t *testing.T) *country.Catalogue {
	t.Helper()
	cat, err := country.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	return cat
}

// startRun starts a run named Nico for a fresh player and returns the run id and the player.
func startRun(t *testing.T, s *Service, fromShare bool) (RunID, PlayerID) {
	t.Helper()
	player := PlayerID(uuid.New())
	runID, err := s.Start(t.Context(), as(player), "  Nico  ", fromShare)
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	return runID, player
}

func serviceState(t *testing.T, s *Service, id RunID) RunState {
	t.Helper()
	st, err := s.State(t.Context(), id)
	if err != nil {
		t.Fatalf("State: %v", err)
	}
	return st
}

func TestService(t *testing.T) {
	t.Run("Start creates a run", testStartCreatesARun)
	t.Run("State serves, keeps and advances the question", testStateServes)
	t.Run("a run plays on after every country was a target", testPlaysOnAfterACycle)
}

func testStartCreatesARun(t *testing.T) {
	s, mem, _ := newTestService(loadedCatalogue(t))
	runID, player := startRun(t, s, true)
	got := *mem.runs[runID]
	want := Run{ID: runID, ShareID: got.ShareID, Player: player, Name: "Nico", FromShare: true, StartedAt: serviceStart}
	if got.ShareID == (ShareID{}) || !reflect.DeepEqual(got, want) {
		t.Errorf("run %+v; want %+v with a non-zero share id", got, want)
	}
}

func testStateServes(t *testing.T) {
	s, mem, clock := newTestService(loadedCatalogue(t))
	runID, _ := startRun(t, s, false)
	first := serviceState(t, s, runID)
	stored := mem.questions[runID][0]
	want := &Served{Position: 0, Question: stored, Deadline: serviceStart.Add(Limit)}
	if !reflect.DeepEqual(first.Question, want) || first.Result != nil {
		t.Fatalf("first read = %+v, want question %+v", first, want)
	}
	clock.now = serviceStart.Add(time.Second)
	if again := serviceState(t, s, runID); !reflect.DeepEqual(again.Question, want) {
		t.Fatalf("second read question = %+v, want %+v", again.Question, want)
	}
	if _, err := s.Answer(t.Context(), runID, 0, new(stored.Correct)); err != nil {
		t.Fatalf("Answer: %v", err)
	}
	next := serviceState(t, s, runID)
	if next.Score != 1 || next.Question == nil || next.Question.Position != 1 ||
		next.Question.Question != mem.questions[runID][1] || !next.Question.Deadline.Equal(clock.now.Add(Limit)) {
		t.Errorf("after a correct answer = %+v, want score 1 and stored position 1", next)
	}
}

func testPlaysOnAfterACycle(t *testing.T) {
	s, _, clock := newTestService(fivePool("R1", "R2", "R3", "R4", "R5"))
	runID, _ := startRun(t, s, false)
	for position := range 5 {
		st := serviceState(t, s, runID)
		clock.now = clock.now.Add(time.Second)
		if _, err := s.Answer(t.Context(), runID, position, new(st.Question.Question.Correct)); err != nil {
			t.Fatalf("Answer %d: %v", position, err)
		}
	}
	st := serviceState(t, s, runID)
	if st.Result != nil || st.Question == nil || st.Question.Position != 5 {
		t.Fatalf("State = question %+v, result %+v; want the question at position 5", st.Question, st.Result)
	}
}
