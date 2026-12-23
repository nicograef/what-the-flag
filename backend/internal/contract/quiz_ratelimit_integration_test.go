//go:build integration

package contract

import (
	"net/http"
	"strconv"
	"testing"
)

func TestRateLimit(t *testing.T) {
	srv := newServer(t)
	c := newClient(t, srv)
	for i := range 60 {
		if resp := c.post("/api/runs", map[string]any{"name": "limit"}); resp.StatusCode != http.StatusCreated {
			t.Fatalf("start %d: status %d, want 201", i+1, resp.StatusCode)
		} else {
			_ = resp.Body.Close()
		}
	}
	expectRateLimited(t, c.post("/api/runs", map[string]any{"name": "limit"}))
	startRun(t, newClient(t, srv), map[string]any{"name": "other"})
}

func TestReadRateLimit(t *testing.T) {
	srv := newServer(t)
	c := newClient(t, srv)
	s := playScore(t, c, map[string]any{"name": "reader"}, 1)
	res := readState(t, c, s.RunID).Result
	if res == nil {
		t.Fatal("an ended run has no result")
	}
	// The leaderboard, me and share reads share one bucket: a burst of 120, then one more read every 500 ms.
	paths := []string{"/api/leaderboard", "/api/me", "/api/shares/" + res.ShareID}
	exhaust(t, c, paths, 120, 160)
	decodeQuiz[leaderboard](t, newClient(t, srv).get(paths[0]), http.StatusOK)
}

func TestRunRateLimit(t *testing.T) {
	srv := newServer(t)
	c := newClient(t, srv)
	s := playScore(t, c, map[string]any{"name": "looper"}, 1)
	path := "/api/runs/" + s.RunID
	exhaust(t, c, []string{path}, 600, 6000)
	// Answers share the bucket, which refills every 50 ms, so one of far fewer than a burst is refused.
	for range 100 {
		resp := c.post(path+"/answers", map[string]any{"position": 0, "option": 0})
		if resp.StatusCode == http.StatusTooManyRequests {
			expectRateLimited(t, resp)
			return
		}
		_ = resp.Body.Close()
	}
	t.Fatal("100 answers allowed after the run bucket ran dry")
}

func TestPreviewRateLimit(t *testing.T) {
	srv := newServer(t)
	c := newClient(t, srv)
	shareID := finishedShare(t, c, "crawled", 1)
	// The image and the page share the preview bucket: a burst of 240, then one more request every 250 ms.
	paths := []string{"/api/shares/" + shareID + "/preview.png", "/api/shares/" + shareID + "/preview"}
	exhaust(t, c, paths, 240, 480)
	if got := decode[shared](t, c.get("/api/shares/"+shareID), http.StatusOK); got != (shared{"crawled", 1}) {
		t.Fatalf("share after the preview bucket ran dry = %+v, want crawled with 1", got)
	}
}

// exhaust gets paths in turn with c until a request is refused, which must come after burst requests and
// before ceiling ones, and checks the refusal.
func exhaust(t *testing.T, c *client, paths []string, burst, ceiling int) {
	t.Helper()
	for i := 0; ; i++ {
		resp := c.get(paths[i%len(paths)])
		if resp.StatusCode == http.StatusOK {
			_ = resp.Body.Close()
			if i >= ceiling {
				t.Fatalf("%d requests allowed, want a refusal after the burst of %d", i+1, burst)
			}
			continue
		}
		if i < burst {
			t.Fatalf("request %d: status %d, want 200 within the burst", i+1, resp.StatusCode)
		}
		expectRateLimited(t, resp)
		return
	}
}

func expectRateLimited(t *testing.T, resp *http.Response) {
	t.Helper()
	if retry, err := strconv.Atoi(resp.Header.Get("Retry-After")); err != nil || retry < 1 {
		t.Fatalf("Retry-After = %q, want whole seconds", resp.Header.Get("Retry-After"))
	}
	expectError(t, resp, http.StatusTooManyRequests, "rate_limited")
}
