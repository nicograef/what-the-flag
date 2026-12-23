package quiz

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/nicograef/what-the-flag/internal/country"
)

// RunID is a run's private id, its only credential.
type RunID uuid.UUID

// ShareID is a run's public id, which its share link carries.
type ShareID uuid.UUID

// PlayerID is the id of the anonymous player a run belongs to.
type PlayerID uuid.UUID

// Catalogue is the country pool and its labels; *country.Catalogue meets it.
type Catalogue interface {
	// Pool returns the shared pool, which no caller may change.
	Pool() []country.Country
	Label(kind country.LabelKind, code string) (country.Names, bool)
	Family(kind country.LabelKind, code string) string
}

// Rand is the random source; *rand.Rand of math/rand/v2 meets it.
type Rand interface {
	IntN(n int) int
	Shuffle(n int, swap func(i, j int))
}

// Clock tells the current time.
type Clock interface {
	Now() time.Time
}

// Repository stores runs and their questions.
type Repository interface {
	CreateRun(ctx context.Context, r Run) error
	// InRun calls fn in one transaction with the run locked; an unknown run is ErrRunNotFound.
	InRun(ctx context.Context, id RunID, fn func(UnitOfWork) error) error
}

// UnitOfWork is one transaction on one locked run and its questions.
type UnitOfWork interface {
	Run() *Run
	Question(ctx context.Context, position int) (Question, bool, error)
	AddQuestion(ctx context.Context, position int, q Question) error
	// Questions returns the run's stored questions by position, from 0 up to the first position without one.
	Questions(ctx context.Context) ([]Question, error)
	SaveRun(ctx context.Context, r *Run) error
}

// Leaderboards ranks players by their best ended run; a run counts as ended once its open answer is late.
// own is the requester's player, nil for none.
type Leaderboards interface {
	Global(ctx context.Context, now time.Time, own *PlayerID) ([]Entry, error)
	// GlobalRank ranks the run's player on the global list by the better of the run and their best visible ended run.
	GlobalRank(ctx context.Context, id RunID, now time.Time) (int, error)
	// Best compares a finished run with its player's other ended runs.
	Best(ctx context.Context, id RunID, now time.Time) (Best, error)
	Player(ctx context.Context, id PlayerID, now time.Time) (PlayerSummary, error)
	// Share returns the shared run of a finished, visible run; any other share id is ErrShareNotFound.
	Share(ctx context.Context, id ShareID) (SharedRun, error)
}

// Entry is one leaderboard row, a player's best run; Own marks the requester's player.
type Entry struct {
	Rank  int
	Name  string
	Score int
	Own   bool
}

// SharedRun is what a share link shows of its run.
type SharedRun struct {
	Name  string
	Score int
}

// Best is a finished run's player's best score over all their ended runs. IsNew holds when the run scored
// above 0 and above every other ended run of the player; Previous is the best of the player's runs that ended
// before it, nil when none did.
type Best struct {
	Score    int
	IsNew    bool
	Previous *int
}

// PlayerSummary is what a player's runs tell: the name of the latest run, the best score of an ended run,
// and the best visible ended run with its score. Each is nil when the player has no such run.
type PlayerSummary struct {
	LastName  *string
	Best      *int
	WorldRun  *RunID
	WorldBest *int
}
