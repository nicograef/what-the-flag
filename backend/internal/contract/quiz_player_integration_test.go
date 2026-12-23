//go:build integration

package contract

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/nicograef/what-the-flag/internal/country"
	"github.com/nicograef/what-the-flag/internal/postgres"
	"github.com/nicograef/what-the-flag/internal/quiz"
	"github.com/nicograef/what-the-flag/internal/quiz/httpapi"
	quizpg "github.com/nicograef/what-the-flag/internal/quiz/postgres"
)

func runPlayer(t *testing.T, runID string) string {
	t.Helper()
	var player string
	if err := postgres.TestPool(t).QueryRow(t.Context(),
		`SELECT player_id FROM runs WHERE id = $1`, runID).Scan(&player); err != nil {
		t.Fatalf("player of run %s: %v", runID, err)
	}
	return player
}

func playerCookie(t *testing.T, resp *http.Response) *http.Cookie {
	t.Helper()
	var found []*http.Cookie
	for _, c := range resp.Cookies() {
		if c.Name == "wtf_player" {
			found = append(found, c)
		}
	}
	if len(found) != 1 {
		t.Fatalf("response sets %d player cookies, want 1: %v", len(found), resp.Header.Values("Set-Cookie"))
	}
	return found[0]
}

func TestPlayerKey(t *testing.T) {
	srv := newServer(t)
	c := newClient(t, srv)

	resp := c.post("/api/runs", map[string]any{"name": "keyed"})
	key := playerCookie(t, resp)
	if !key.HttpOnly || !key.Secure || key.SameSite != http.SameSiteLaxMode || key.Path != "/api" ||
		key.MaxAge != 34560000 || len(key.Value) != 43 {
		t.Fatalf("player cookie = %+v, want HttpOnly, Secure, SameSite=Lax, Path=/api, 400 days, 43 characters", key)
	}
	first := decodeQuiz[started](t, resp, http.StatusCreated)

	resp = c.post("/api/runs", map[string]any{"name": "keyed"})
	if again := playerCookie(t, resp); again.Value != key.Value {
		t.Fatalf("second start set key %q, want the first %q again", again.Value, key.Value)
	}
	second := decodeQuiz[started](t, resp, http.StatusCreated)
	if runPlayer(t, second.RunID) != runPlayer(t, first.RunID) {
		t.Fatal("a second start with the cookie made a new player")
	}

	api, err := url.Parse(srv.URL + "/api")
	if err != nil {
		t.Fatalf("parse url: %v", err)
	}
	for _, bad := range []string{"nope", strings.Repeat("A", 43)} {
		c.http.Jar.SetCookies(api, []*http.Cookie{{Name: "wtf_player", Value: bad, Path: "/api",
			HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode}})
		resp = c.post("/api/runs", map[string]any{"name": "keyed"})
		if fresh := playerCookie(t, resp); fresh.Value == bad || fresh.Value == key.Value {
			t.Fatalf("start with key %q set %q, want a fresh key", bad, fresh.Value)
		}
		s := decodeQuiz[started](t, resp, http.StatusCreated)
		if runPlayer(t, s.RunID) == runPlayer(t, first.RunID) {
			t.Fatalf("start with key %q reused the first player", bad)
		}
	}

	resp = newClient(t, srv).post("/api/runs", map[string]any{"name": "   "})
	expectNoCookies(t, resp, "a rejected start")
	expectError(t, resp, http.StatusBadRequest, "invalid_name")
}

func TestOwnRowByPlayer(t *testing.T) {
	srv := newServer(t)
	me, other := newClient(t, srv), newClient(t, srv)
	play := func(c *client, name string) {
		t.Helper()
		s := startRun(t, c, map[string]any{"name": name})
		readState(t, c, s.RunID)
		answerWrong(t, c, s.RunID, 0)
	}
	play(me, "me")
	play(other, "other")
	play(me, "me")

	// The global list holds every run the database holds, so the own row may sit below its top 100.
	resp := me.get("/api/leaderboard")
	playerCookie(t, resp)
	var own []entry
	global := decodeQuiz[leaderboard](t, resp, http.StatusOK)
	for _, e := range global.Top {
		if e.Own {
			own = append(own, e)
		}
	}
	if len(own) > 1 || (len(global.Top) < 100 && (len(own) != 1 || own[0].Name != "me")) {
		t.Fatalf("own rows of the global list = %+v, want my one row", own)
	}

	resp = newClient(t, srv).get("/api/leaderboard")
	expectNoCookies(t, resp, "a read without a key")
	for _, e := range decodeQuiz[leaderboard](t, resp, http.StatusOK).Top {
		if e.Own {
			t.Fatalf("a request without a key got an own row: %+v", e)
		}
	}
}

// TestLeaderboardGolden ranks two runs above every committed one in a rolled-back transaction, so the golden always
// holds the requester's own row and another player's.
func TestLeaderboardGolden(t *testing.T) {
	cat, err := country.Load()
	if err != nil {
		t.Fatalf("load countries: %v", err)
	}
	tx := postgres.TestTx(t)
	players := quizpg.NewPlayers(tx)
	store := func(name string, score int) (key []byte) {
		t.Helper()
		key = make([]byte, 32)
		_, _ = rand.Read(key)
		hash := sha256.Sum256(key)
		id, err := players.Create(t.Context(), hash[:])
		if err != nil {
			t.Fatalf("create player %s: %v", name, err)
		}
		if _, err := tx.Exec(t.Context(), `
			INSERT INTO runs (id, player_id, name, started_at, score, finished_at, end_reason)
			VALUES ($1, $2, $3, now() - interval '1 hour', $4, now() - interval '1 minute', 'wrong')`,
			uuid.New(), uuid.UUID(id), name, score); err != nil {
			t.Fatalf("insert run of %s: %v", name, err)
		}
		return key
	}
	key := store("me", 10001)
	store("other", 10000)

	svc := quiz.NewService(nil, quizpg.NewLeaderboards(tx), cat, wallClock{}, nil)
	mux := http.NewServeMux()
	httpapi.NewHandler(svc, players, cat, httpapi.NewLimits(time.Now)).Register(mux)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/leaderboard", nil)
	req.Header.Set("Cookie", "wtf_player="+base64.RawURLEncoding.EncodeToString(key))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	decodeGolden[leaderboard](t, "leaderboard", rec.Result(), http.StatusOK, func(m map[string]any) {
		top, ok := m["top"].([]any)
		if !ok || len(top) < 2 {
			t.Fatalf("top = %v, want at least the two stored runs", m["top"])
		}
		m["top"] = top[:2]
	})
}

type wallClock struct{}

func (wallClock) Now() time.Time { return time.Now() }

func TestMe(t *testing.T) {
	srv := newServer(t)
	c := newClient(t, srv)
	resp := c.get("/api/me")
	expectNoCookies(t, resp, "/api/me without a key")
	if got := decode[me](t, resp, http.StatusOK); got != (me{}) {
		t.Fatalf("/api/me without a key = %+v, want every field null", got)
	}

	playScore(t, c, map[string]any{"name": "me"}, 1)
	wantMe(t, "after a run", decodeGolden[me](t, "me", c.get("/api/me"), http.StatusOK, nil), "me", 1)

	playScore(t, c, map[string]any{"name": "again"}, 2)
	wantMe(t, "after a better run", decode[me](t, c.get("/api/me"), http.StatusOK), "again", 2)
}

func wantMe(t *testing.T, after string, got me, name string, best int) {
	t.Helper()
	if got.LastName == nil || *got.LastName != name || got.Best == nil || *got.Best != best ||
		got.WorldRank == nil || *got.WorldRank < 1 || got.WorldBest == nil || *got.WorldBest != best {
		t.Fatalf("/api/me %s = %+v, want name %q, best and world best %d and a world rank", after, got, name, best)
	}
}
