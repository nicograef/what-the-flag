package quiz

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/nicograef/what-the-flag/internal/country"
)

// Service runs the quiz use cases over the ports.
type Service struct {
	repo   Repository
	boards Leaderboards
	cat    Catalogue
	pool   []country.Country
	clock  Clock
	rnd    Rand
}

// NewService returns a Service over the given ports.
func NewService(repo Repository, boards Leaderboards, cat Catalogue, clock Clock, rnd Rand) *Service {
	return &Service{repo: repo, boards: boards, cat: cat, pool: cat.Pool(), clock: clock, rnd: rnd}
}

// RunState is a run as its player sees it: the open question while it plays, the result once it ended.
type RunState struct {
	ID       RunID
	Name     string
	Score    int
	Now      time.Time
	Question *Served
	Result   *Result
}

// Served is the open question of a run; Deadline is its serving time plus Limit.
type Served struct {
	Position int
	Question Question
	Deadline time.Time
}

// Result is how a run ended; Last is the missed question.
type Result struct {
	Score      int
	EndReason  EndReason
	Last       Missed
	GlobalRank int
	Best       Best
	ShareID    ShareID
}

// Me is what the server knows of a player: the latest run's name, the best score of an ended run,
// and the rank and score of their best run on the global list. Each is nil without a player or such a run.
type Me struct {
	LastName  *string
	Best      *int
	WorldRank *int
	WorldBest *int
}

// Missed is the question that ended a run; Chosen is nil for a timeout.
type Missed struct {
	Position int
	Question Question
	Chosen   *int
}

// now reads the clock at the µs precision the database stores.
func (s *Service) now() time.Time {
	return s.clock.Now().Truncate(time.Microsecond)
}

// PlayerFunc returns the player a new run belongs to.
type PlayerFunc func(context.Context) (PlayerID, error)

// Start creates a run named name for the player that player returns, which Start calls only once the request
// is valid. fromShare marks a run started from a share page.
func (s *Service) Start(ctx context.Context, player PlayerFunc, name string, fromShare bool) (RunID, error) {
	name, err := NormalizeName(name)
	if err != nil {
		return RunID{}, err
	}
	id, err := uuid.NewRandom()
	if err != nil {
		return RunID{}, fmt.Errorf("run id: %w", err)
	}
	share, err := uuid.NewRandom()
	if err != nil {
		return RunID{}, fmt.Errorf("share id: %w", err)
	}
	r := Run{ID: RunID(id), ShareID: ShareID(share), Name: name, FromShare: fromShare, StartedAt: s.now()}
	if r.Player, err = player(ctx); err != nil {
		return RunID{}, fmt.Errorf("player: %w", err)
	}
	if err := s.repo.CreateRun(ctx, r); err != nil {
		return RunID{}, fmt.Errorf("create run: %w", err)
	}
	return r.ID, nil
}

// State expires a late answer, serves the next question of a playing run without an open one, and returns the run.
func (s *Service) State(ctx context.Context, id RunID) (RunState, error) {
	var st RunState
	err := s.repo.InRun(ctx, id, func(uow UnitOfWork) error {
		now := s.now()
		r := uow.Run()
		r.Expire(now)
		var served *Question
		if !r.Finished() && r.open() == nil {
			q, err := s.serveNext(ctx, uow, r, now)
			if err != nil {
				return err
			}
			served = &q
		}
		if err := uow.SaveRun(ctx, r); err != nil {
			return fmt.Errorf("save run: %w", err)
		}
		var err error
		st, err = s.state(ctx, uow, r, now, served)
		return err
	})
	if err != nil || st.Result == nil {
		return st, err
	}
	// The rank reads after the commit, so it sees the run's final score.
	if st.Result.GlobalRank, err = s.boards.GlobalRank(ctx, id, st.Now); err != nil {
		return RunState{}, fmt.Errorf("global rank: %w", err)
	}
	if st.Result.Best, err = s.boards.Best(ctx, id, st.Now); err != nil {
		return RunState{}, fmt.Errorf("best: %w", err)
	}
	return st, nil
}

// Me returns what the server knows of player, nil for none.
func (s *Service) Me(ctx context.Context, player *PlayerID) (Me, error) {
	if player == nil {
		return Me{}, nil
	}
	now := s.now()
	sum, err := s.boards.Player(ctx, *player, now)
	if err != nil {
		return Me{}, fmt.Errorf("player summary: %w", err)
	}
	me := Me{LastName: sum.LastName, Best: sum.Best}
	if sum.WorldRun == nil {
		return me, nil
	}
	rank, err := s.boards.GlobalRank(ctx, *sum.WorldRun, now)
	if err != nil {
		return Me{}, fmt.Errorf("world rank: %w", err)
	}
	me.WorldRank, me.WorldBest = &rank, sum.WorldBest
	return me, nil
}

// Global returns the global list; own is the requester's player, nil for none.
func (s *Service) Global(ctx context.Context, own *PlayerID) ([]Entry, error) {
	top, err := s.boards.Global(ctx, s.now(), own)
	if err != nil {
		return nil, fmt.Errorf("global list: %w", err)
	}
	return top, nil
}

// Share returns what the share link id shows; any share but a finished, visible run's with a score above 0
// is ErrShareNotFound.
func (s *Service) Share(ctx context.Context, id ShareID) (SharedRun, error) {
	shared, err := s.boards.Share(ctx, id)
	if err != nil {
		return SharedRun{}, fmt.Errorf("share: %w", err)
	}
	if shared.Score <= 0 {
		return SharedRun{}, ErrShareNotFound
	}
	return shared, nil
}

// serveNext serves the question at the run's next position, drawing and storing it first, and returns it.
func (s *Service) serveNext(ctx context.Context, uow UnitOfWork, r *Run, now time.Time) (Question, error) {
	position := r.Score
	stored, err := uow.Questions(ctx)
	if err != nil {
		return Question{}, fmt.Errorf("read questions: %w", err)
	}
	if len(stored) != position {
		return Question{}, fmt.Errorf("run stores %d questions before position %d", len(stored), position)
	}
	q, err := generate(s.cat, s.pool, stored, s.rnd)
	if err != nil {
		return Question{}, err
	}
	if err := uow.AddQuestion(ctx, position, q); err != nil {
		return Question{}, fmt.Errorf("add question: %w", err)
	}
	return q, r.Serve(position, now)
}

// state returns the run as its player sees it; served is the open question when this request served it, else nil.
func (s *Service) state(ctx context.Context, uow UnitOfWork, r *Run, now time.Time, served *Question) (RunState, error) {
	st := RunState{ID: r.ID, Name: r.Name, Score: r.Score, Now: now}
	if a := r.open(); a != nil {
		if served == nil {
			q, err := storedQuestion(ctx, uow, a.Position)
			if err != nil {
				return RunState{}, err
			}
			served = &q
		}
		st.Question = &Served{Position: a.Position, Question: *served, Deadline: a.ServedAt.Add(Limit)}
		return st, nil
	}
	if !r.Finished() {
		return st, nil
	}
	a := r.answer(r.Score)
	if a == nil {
		return RunState{}, fmt.Errorf("finished run has no answer at position %d", r.Score)
	}
	q, err := storedQuestion(ctx, uow, a.Position)
	if err != nil {
		return RunState{}, err
	}
	st.Result = &Result{Score: r.Score, EndReason: r.EndReason, ShareID: r.ShareID,
		Last: Missed{Position: a.Position, Question: q, Chosen: a.Option}}
	return st, nil
}

// Answer answers the question at position with option, nil for no answer.
func (s *Service) Answer(ctx context.Context, id RunID, position int, option *int) (Outcome, error) {
	if err := checkOption(option); err != nil {
		return Outcome{}, err
	}
	var out Outcome
	err := s.repo.InRun(ctx, id, func(uow UnitOfWork) error {
		r := uow.Run()
		if r.answer(position) == nil {
			return ErrNotCurrentQuestion
		}
		q, err := storedQuestion(ctx, uow, position)
		if err != nil {
			return err
		}
		if out, err = r.Answer(position, option, q.Correct, s.now()); err != nil {
			return err
		}
		if err := uow.SaveRun(ctx, r); err != nil {
			return fmt.Errorf("save run: %w", err)
		}
		return nil
	})
	return out, err
}

// storedQuestion reads the question of a served position, which a served position always has.
func storedQuestion(ctx context.Context, uow UnitOfWork, position int) (Question, error) {
	q, ok, err := uow.Question(ctx, position)
	if err != nil {
		return Question{}, fmt.Errorf("read question: %w", err)
	}
	if !ok {
		return Question{}, fmt.Errorf("served position %d has no stored question", position)
	}
	return q, nil
}
