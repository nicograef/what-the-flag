// Package httpapi maps the quiz routes onto the quiz core.
package httpapi

import (
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"

	"github.com/nicograef/what-the-flag/internal/httpx"
	"github.com/nicograef/what-the-flag/internal/quiz"
	"github.com/nicograef/what-the-flag/internal/ratelimit"
)

// Handler serves the quiz routes.
type Handler struct {
	svc       *quiz.Service
	players   Players
	presenter *presenter
	limits    Limits
	preview   *previewCache
}

// Limits rate-limit run starts, reads and link previews. Each kind has a bucket per client key and per
// network key; run starts also share a global bucket.
type Limits struct {
	Start          *ratelimit.Limiter
	StartNetwork   *ratelimit.Limiter
	StartGlobal    *ratelimit.Limiter
	Read           *ratelimit.Limiter
	ReadNetwork    *ratelimit.Limiter
	Preview        *ratelimit.Limiter
	PreviewNetwork *ratelimit.Limiter
}

// NewLimits returns the limits. Each network bucket, keyed by IPv6 /48, holds four times its client bucket's
// burst and refills four times as fast.
func NewLimits(now func() time.Time) Limits {
	return Limits{
		Start:          ratelimit.New(60, 5*time.Second, now),
		StartNetwork:   ratelimit.New(240, 1250*time.Millisecond, now),
		StartGlobal:    ratelimit.New(600, 100*time.Millisecond, now),
		Read:           ratelimit.New(120, 500*time.Millisecond, now),
		ReadNetwork:    ratelimit.New(480, 125*time.Millisecond, now),
		Preview:        ratelimit.New(240, 250*time.Millisecond, now),
		PreviewNetwork: ratelimit.New(960, 62500*time.Microsecond, now),
	}
}

// NewHandler returns a Handler over svc and players; cat supplies the flag keys and labels of the responses.
func NewHandler(svc *quiz.Service, players Players, cat quiz.Catalogue, limits Limits) *Handler {
	return &Handler{svc: svc, players: players, presenter: newPresenter(cat), limits: limits, preview: newPreviewCache()}
}

// Register adds the quiz routes to mux.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/runs", h.start)
	mux.HandleFunc("GET /api/runs/{id}", h.state)
	mux.HandleFunc("POST /api/runs/{id}/answers", h.answer)
	mux.HandleFunc("GET /api/leaderboard", h.leaderboard)
	mux.HandleFunc("GET /api/me", h.me)
	mux.HandleFunc("GET /api/shares/{id}", h.share)
	mux.HandleFunc("GET /api/shares/{id}/preview", h.previewPage)
	mux.HandleFunc("GET /api/shares/{id}/preview.png", h.previewImage)
}

// allowStart takes a token from the client's, its network's and the global bucket, and answers a refusal with 429.
func (h *Handler) allowStart(w http.ResponseWriter, r *http.Request) bool {
	steps := clientSteps(r, h.limits.Start, h.limits.StartNetwork)
	ok, wait := ratelimit.AllowAll(append(steps, ratelimit.Step{Limiter: h.limits.StartGlobal})...)
	return allowed(w, r, ok, wait, "too many run starts; retry later")
}

// allowRead takes a token from the client's and its network's read bucket, and answers a refusal with 429.
func (h *Handler) allowRead(w http.ResponseWriter, r *http.Request) bool {
	ok, wait := ratelimit.AllowAll(clientSteps(r, h.limits.Read, h.limits.ReadNetwork)...)
	return allowed(w, r, ok, wait, "too many reads; retry later")
}

// allowPreview takes a token from the client's and its network's preview bucket, and answers a refusal with 429.
func (h *Handler) allowPreview(w http.ResponseWriter, r *http.Request) bool {
	ok, wait := ratelimit.AllowAll(clientSteps(r, h.limits.Preview, h.limits.PreviewNetwork)...)
	return allowed(w, r, ok, wait, "too many preview requests; retry later")
}

// clientSteps returns the client's bucket in perClient and, for an IPv6 client, its network's in perNetwork.
func clientSteps(r *http.Request, perClient, perNetwork *ratelimit.Limiter) []ratelimit.Step {
	client, network := ratelimit.ClientKeys(r)
	steps := []ratelimit.Step{{Limiter: perClient, Key: client}}
	if network != "" {
		steps = append(steps, ratelimit.Step{Limiter: perNetwork, Key: network})
	}
	return steps
}

// allowed answers a refusal with 429 and a Retry-After of wait in whole seconds.
func allowed(w http.ResponseWriter, r *http.Request, ok bool, wait time.Duration, message string) bool {
	if ok {
		return true
	}
	w.Header().Set("Retry-After", strconv.FormatInt(int64((wait+time.Second-1)/time.Second), 10))
	httpx.WriteError(w, r, &httpx.Error{Status: http.StatusTooManyRequests, Code: "rate_limited", Message: message})
	return false
}

type startRequest struct {
	Name      string `json:"name"`
	FromShare bool   `json:"fromShare"`
}

type startResponse struct {
	RunID uuid.UUID `json:"runId"`
}

func (h *Handler) start(w http.ResponseWriter, r *http.Request) {
	if !h.allowStart(w, r) {
		return
	}
	var req startRequest
	if err := httpx.ReadJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	runID, err := h.svc.Start(r.Context(), h.startPlayer(w, r), req.Name, req.FromShare)
	if err != nil {
		httpx.MapError(w, r, err, errorTable)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, startResponse{RunID: uuid.UUID(runID)})
}

func (h *Handler) state(w http.ResponseWriter, r *http.Request) {
	id, ok := runID(w, r)
	if !ok {
		return
	}
	st, err := h.svc.State(r.Context(), id)
	if err != nil {
		httpx.MapError(w, r, err, errorTable)
		return
	}
	body, err := h.presenter.state(st)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, body)
}

type answerRequest struct {
	Position int  `json:"position"`
	Option   *int `json:"option"`
}

func (h *Handler) answer(w http.ResponseWriter, r *http.Request) {
	id, ok := runID(w, r)
	if !ok {
		return
	}
	var req answerRequest
	if err := httpx.ReadJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out, err := h.svc.Answer(r.Context(), id, req.Position, req.Option)
	if err != nil {
		httpx.MapError(w, r, err, errorTable)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, presentOutcome(out))
}

type leaderboardResponse struct {
	Top []entry `json:"top"`
}

func (h *Handler) leaderboard(w http.ResponseWriter, r *http.Request) {
	if !h.allowRead(w, r) {
		return
	}
	id, known, err := h.player(r.Context(), w, r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var own *quiz.PlayerID
	if known {
		own = &id
	}
	top, err := h.svc.Global(r.Context(), own)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, leaderboardResponse{Top: presentEntries(top)})
}

// runID parses the {id} path value; an unparsable one is answered as an unknown run.
func runID(w http.ResponseWriter, r *http.Request) (quiz.RunID, bool) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpx.MapError(w, r, errUnparsableRun, errorTable)
		return quiz.RunID{}, false
	}
	return quiz.RunID(id), true
}

// shareID parses the {id} path value; an unparsable one is answered as an unknown share.
func shareID(w http.ResponseWriter, r *http.Request) (quiz.ShareID, bool) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpx.MapError(w, r, errUnparsableShare, errorTable)
		return quiz.ShareID{}, false
	}
	return quiz.ShareID(id), true
}

type meResponse struct {
	LastName  *string `json:"lastName"`
	Best      *int    `json:"best"`
	WorldRank *int    `json:"worldRank"`
	WorldBest *int    `json:"worldBest"`
}

func (h *Handler) me(w http.ResponseWriter, r *http.Request) {
	if !h.allowRead(w, r) {
		return
	}
	id, known, err := h.player(r.Context(), w, r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var player *quiz.PlayerID
	if known {
		player = &id
	}
	me, err := h.svc.Me(r.Context(), player)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, meResponse{LastName: me.LastName, Best: me.Best, WorldRank: me.WorldRank, WorldBest: me.WorldBest})
}

type shareResponse struct {
	Name  string `json:"name"`
	Score int    `json:"score"`
}

// share answers a share link's lookup; it neither reads nor sets the player cookie.
func (h *Handler) share(w http.ResponseWriter, r *http.Request) {
	if !h.allowRead(w, r) {
		return
	}
	id, ok := shareID(w, r)
	if !ok {
		return
	}
	shared, err := h.svc.Share(r.Context(), id)
	if err != nil {
		httpx.MapError(w, r, err, errorTable)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, shareResponse{Name: shared.Name, Score: shared.Score})
}
