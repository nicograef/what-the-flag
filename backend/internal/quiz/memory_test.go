package quiz

import (
	"context"
	"errors"
	"slices"
	"time"
)

// memory is an in-memory Repository and Leaderboards for the core's tests: no lock, no rollback, no hidden runs.
type memory struct {
	questions map[RunID]map[int]Question
	runs      map[RunID]*Run
}

func newMemory() *memory {
	return &memory{
		questions: map[RunID]map[int]Question{},
		runs:      map[RunID]*Run{},
	}
}

func cloneRun(r *Run) *Run {
	c := *r
	c.Answers = slices.Clone(r.Answers)
	return &c
}

func (m *memory) CreateRun(_ context.Context, r Run) error {
	m.questions[r.ID] = map[int]Question{}
	m.runs[r.ID] = cloneRun(&r)
	return nil
}

func (m *memory) InRun(_ context.Context, id RunID, fn func(UnitOfWork) error) error {
	r, ok := m.runs[id]
	if !ok {
		return ErrRunNotFound
	}
	return fn(&memoryUnit{m: m, run: cloneRun(r)})
}

type memoryUnit struct {
	m   *memory
	run *Run
}

func (u *memoryUnit) Run() *Run { return u.run }

func (u *memoryUnit) Question(_ context.Context, position int) (Question, bool, error) {
	q, ok := u.m.questions[u.run.ID][position]
	return q, ok, nil
}

func (u *memoryUnit) AddQuestion(_ context.Context, position int, q Question) error {
	u.m.questions[u.run.ID][position] = q
	return nil
}

func (u *memoryUnit) Questions(context.Context) ([]Question, error) {
	var stored []Question
	for p := 0; ; p++ {
		q, ok := u.m.questions[u.run.ID][p]
		if !ok {
			return stored, nil
		}
		stored = append(stored, q)
	}
}

func (u *memoryUnit) SaveRun(_ context.Context, r *Run) error {
	u.m.runs[r.ID] = cloneRun(r)
	return nil
}

// errNoLists marks the leaderboard lists, which the postgres integration tests own, as outside the core's tests.
var errNoLists = errors.New("memory: no leaderboard lists")

func (m *memory) Global(context.Context, time.Time, *PlayerID) ([]Entry, error) {
	return nil, errNoLists
}

func (m *memory) GlobalRank(context.Context, RunID, time.Time) (int, error) { return 0, nil }

func (m *memory) Best(context.Context, RunID, time.Time) (Best, error) { return Best{}, nil }

func (m *memory) Player(context.Context, PlayerID, time.Time) (PlayerSummary, error) {
	return PlayerSummary{}, errNoLists
}

func (m *memory) Share(context.Context, ShareID) (SharedRun, error) { return SharedRun{}, errNoLists }
