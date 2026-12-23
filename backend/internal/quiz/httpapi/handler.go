// Package httpapi maps the quiz routes onto the quiz core.
package httpapi

import (
	"net/http"

	"github.com/google/uuid"

	"github.com/nicograef/what-the-flag/internal/httpx"
	"github.com/nicograef/what-the-flag/internal/quiz"
)

// Handler serves the quiz routes.
type Handler struct {
	svc       *quiz.Service
	players   Players
	presenter *presenter
	limits    Limits
	preview   *previewCache
}

// NewHandler returns a Handler over svc and players; cat supplies the flag keys and labels of the responses.
func NewHandler(svc *quiz.Service, players Players, cat quiz.Catalogue, limits Limits) *Handler {
	return &Handler{svc: svc, players: players, presenter: newPresenter(cat), limits: limits, preview: newPreviewCache()}
}

// Register adds the quiz routes to mux.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/runs", h.limits.start.guard(h.start))
	mux.HandleFunc("GET /api/runs/{id}", h.limits.run.guard(h.state))
	mux.HandleFunc("POST /api/runs/{id}/answers", h.limits.run.guard(h.answer))
	mux.HandleFunc("GET /api/leaderboard", h.limits.read.guard(h.leaderboard))
	mux.HandleFunc("GET /api/me", h.limits.read.guard(h.me))
	mux.HandleFunc("GET /api/shares/{id}", h.limits.read.guard(h.share))
	mux.HandleFunc("GET /api/shares/{id}/preview", h.limits.preview.guard(h.previewPage))
	mux.HandleFunc("GET /api/shares/{id}/preview.png", h.limits.preview.guard(h.previewImage))
}

type startRequest struct {
	Name      string `json:"name"`
	FromShare bool   `json:"fromShare"`
}

type startResponse struct {
	RunID uuid.UUID `json:"runId"`
}

func (h *Handler) start(w http.ResponseWriter, r *http.Request) {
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
	id, ok := pathID[quiz.RunID](w, r, errUnparsableRun)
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
	id, ok := pathID[quiz.RunID](w, r, errUnparsableRun)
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
	httpx.WriteJSON(w, http.StatusOK, outcome(out))
}

type leaderboardResponse struct {
	Top []entry `json:"top"`
}

func (h *Handler) leaderboard(w http.ResponseWriter, r *http.Request) {
	own, err := h.requester(r.Context(), w, r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	top, err := h.svc.Global(r.Context(), own)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, leaderboardResponse{Top: presentEntries(top)})
}

// pathID parses the path's id; an unparsable one answers with unparsable.
func pathID[T ~[16]byte](w http.ResponseWriter, r *http.Request, unparsable error) (T, bool) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpx.MapError(w, r, unparsable, errorTable)
		return T{}, false
	}
	return T(id), true
}

type meResponse struct {
	LastName  *string `json:"lastName"`
	Best      *int    `json:"best"`
	WorldRank *int    `json:"worldRank"`
	WorldBest *int    `json:"worldBest"`
}

func (h *Handler) me(w http.ResponseWriter, r *http.Request) {
	player, err := h.requester(r.Context(), w, r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	me, err := h.svc.Me(r.Context(), player)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, meResponse(me))
}

type shareResponse struct {
	Name  string `json:"name"`
	Score int    `json:"score"`
}

// share answers a share link's lookup; it neither reads nor sets the player cookie.
func (h *Handler) share(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID[quiz.ShareID](w, r, errUnparsableShare)
	if !ok {
		return
	}
	shared, err := h.svc.Share(r.Context(), id)
	if err != nil {
		httpx.MapError(w, r, err, errorTable)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, shareResponse(shared))
}
