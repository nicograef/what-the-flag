//go:build integration

package contract

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/nicograef/what-the-flag/internal/postgres"
)

// runPlayer reads the player a run belongs to from the database.
func runPlayer(t *testing.T, runID string) string {
	t.Helper()
	var player string
	if err := postgres.TestPool(t).QueryRow(t.Context(),
		`SELECT player_id FROM runs WHERE id = $1`, runID).Scan(&player); err != nil {
		t.Fatalf("player of run %s: %v", runID, err)
	}
	return player
}

// playerCookie returns the player cookie resp sets, failing the test without exactly one.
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
	if cookies := resp.Header.Values("Set-Cookie"); len(cookies) != 0 {
		t.Fatalf("rejected start set cookies %v", cookies)
	}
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
	if cookies := resp.Header.Values("Set-Cookie"); len(cookies) != 0 {
		t.Fatalf("a read without a key set cookies %v", cookies)
	}
	// The global list holds every run the database holds, so its golden keeps the first row with fixed values.
	fresh := decodeGolden[leaderboard](t, "leaderboard", resp, http.StatusOK, func(m map[string]any) {
		top := m["top"].([]any)[:1]
		first := top[0].(map[string]any)
		first["name"], first["rank"], first["score"] = "me", 1, 0
		m["top"] = top
	})
	for _, e := range fresh.Top {
		if e.Own {
			t.Fatalf("a request without a key got an own row: %+v", e)
		}
	}
}

func TestMe(t *testing.T) {
	srv := newServer(t)
	c := newClient(t, srv)
	resp := c.get("/api/me")
	if cookies := resp.Header.Values("Set-Cookie"); len(cookies) != 0 {
		t.Fatalf("/api/me without a key set cookies %v", cookies)
	}
	if got := decode[me](t, resp, http.StatusOK); got != (me{}) {
		t.Fatalf("/api/me without a key = %+v, want every field null", got)
	}

	playScore(t, c, map[string]any{"name": "me"}, 1)
	wantMe(t, "after a run", decodeGolden[me](t, "me", c.get("/api/me"), http.StatusOK, nil), "me", 1)

	playScore(t, c, map[string]any{"name": "again"}, 2)
	wantMe(t, "after a better run", decode[me](t, c.get("/api/me"), http.StatusOK), "again", 2)
}

// wantMe fails unless got holds name as the last name, best as best and world best, and a world rank.
func wantMe(t *testing.T, after string, got me, name string, best int) {
	t.Helper()
	if got.LastName == nil || *got.LastName != name || got.Best == nil || *got.Best != best ||
		got.WorldRank == nil || *got.WorldRank < 1 || got.WorldBest == nil || *got.WorldBest != best {
		t.Fatalf("/api/me %s = %+v, want name %q, best and world best %d and a world rank", after, got, name, best)
	}
}
