//go:build integration

package contract

import (
	"bytes"
	"context"
	"image"
	_ "image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"github.com/nicograef/what-the-flag/internal/postgres"
)

func TestShare(t *testing.T) {
	srv := newServer(t)
	c := newClient(t, srv)
	shareID := finishedShare(t, c, "sharer", 1)
	path := "/api/shares/" + shareID

	resp := c.get(path)
	if cookies := resp.Header.Values("Set-Cookie"); len(cookies) != 0 {
		t.Fatalf("a share read with the sharer's key set cookies %v", cookies)
	}
	if got := decodeGolden[shared](t, "share", resp, http.StatusOK, nil); got != (shared{"sharer", 1}) {
		t.Fatalf("share = %+v, want sharer with 1", got)
	}

	scoreless := finishedShare(t, newClient(t, srv), "scoreless", 0)
	for _, id := range []string{"nope", "00000000-0000-4000-8000-000000000000", playingShare(t, srv), scoreless} {
		expectError(t, c.get("/api/shares/"+id), http.StatusNotFound, "share_not_found")
	}

	hideSharer(t, shareID)
	expectError(t, c.get(path), http.StatusNotFound, "share_not_found")
}

// finishedShare plays a run of name to score with c and returns its share id.
func finishedShare(t *testing.T, c *client, name string, score int) string {
	t.Helper()
	s := playScore(t, c, map[string]any{"name": name}, score)
	res := readState(t, c, s.RunID).Result
	if res == nil {
		t.Fatal("an ended run has no result")
	}
	return res.ShareID
}

// playingShare starts a run with a new client and returns the share id of the run, still playing.
func playingShare(t *testing.T, srv *httptest.Server) string {
	t.Helper()
	playing := startRun(t, newClient(t, srv), map[string]any{"name": "playing"})
	var id string
	if err := postgres.TestPool(t).QueryRow(t.Context(),
		`SELECT share_id FROM runs WHERE id = $1`, playing.RunID).Scan(&id); err != nil {
		t.Fatalf("share id of %s: %v", playing.RunID, err)
	}
	return id
}

// hideSharer runs make hide's statement, given the share id.
func hideSharer(t *testing.T, shareID string) {
	t.Helper()
	// Tests call hideSharer in Cleanup, which runs after the test's context is canceled.
	if _, err := postgres.TestPool(t).Exec(context.WithoutCancel(t.Context()),
		`UPDATE runs SET hidden = true WHERE player_id IN (SELECT player_id FROM runs WHERE $1 IN (id, share_id))`,
		shareID); err != nil {
		t.Fatalf("hide sharer: %v", err)
	}
}

// setScore stores score as the score of the run behind shareID.
func setScore(t *testing.T, shareID string, score int) {
	t.Helper()
	if _, err := postgres.TestPool(t).Exec(t.Context(),
		`UPDATE runs SET score = $2 WHERE share_id = $1`, shareID, score); err != nil {
		t.Fatalf("set score of %s: %v", shareID, err)
	}
}

func TestSharePreviewImage(t *testing.T) {
	srv := newServer(t)
	t.Run("renders", func(t *testing.T) {
		for _, tt := range []struct {
			file, name, query string
			score             int
		}{
			{"latin-de.png", "Zoë", "", 7},
			{"long-en.png", "Maximiliane Schröder", "?l=en&v=1", 123},
			{"cyrillic-de.png", "Анастасия", "?l=de&v=1", 42},
		} {
			c := newClient(t, srv)
			shareID := finishedShare(t, c, tt.name, 1)
			// Playing to 123 takes minutes, so the stored score is set directly; the hide keeps it off the top list.
			t.Cleanup(func() { hideSharer(t, shareID) })
			setScore(t, shareID, tt.score)
			path := "/api/shares/" + shareID + "/preview.png"
			resp := c.get(path + tt.query)
			png := expectPreview(t, resp)
			if cookies := resp.Header.Values("Set-Cookie"); len(cookies) != 0 {
				t.Fatalf("%s: the preview image set cookies %v", tt.file, cookies)
			}
			other := "?l=en"
			if strings.Contains(tt.query, "l=en") {
				other = ""
			}
			if bytes.Equal(png, expectPreview(t, c.get(path+other))) {
				t.Fatalf("%s: %q answers the same image as %q", tt.file, other, tt.query)
			}
			savePreview(t, tt.file, png)
		}
	})
	t.Run("not_found", func(t *testing.T) {
		c := newClient(t, srv)
		hidden := finishedShare(t, c, "hidden", 1)
		hideSharer(t, hidden)
		for _, id := range []string{"nope", "00000000-0000-4000-8000-000000000000", playingShare(t, srv), hidden} {
			expectError(t, c.get("/api/shares/"+id+"/preview.png"), http.StatusNotFound, "share_not_found")
		}
	})
	t.Run("hidden_after_cache", func(t *testing.T) {
		c := newClient(t, srv)
		shareID := finishedShare(t, c, "cached", 1)
		path := "/api/shares/" + shareID + "/preview.png"
		expectPreview(t, c.get(path))
		hideSharer(t, shareID)
		expectError(t, c.get(path), http.StatusNotFound, "share_not_found")
	})
}

func TestSharePreviewPage(t *testing.T) {
	srv := newServer(t)
	for _, tt := range []struct {
		name, lang, host, origin, html, title, description, alt, locale, l string
	}{
		{"de", "de-DE,de;q=0.9", "", "https://" + strings.TrimPrefix(srv.URL, "http://"), "de",
			"Zoë fordert dich heraus: 4 in Folge", "Eigenes Spiel, gleiche Regeln. Schaffst du 5?",
			"Zoë mit 4 in Folge bei What The Flag", "de_DE", "de"},
		{"en", "en-GB", "WhAt-ThE-fLaG.de.", "https://what-the-flag.de", "en", "Zoë challenges you: 4 in a row",
			"Your own game, same rules. Can you get 5?", "Zoë with 4 in a row on What The Flag", "en_US", "en"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			c := newClient(t, srv)
			shareID := finishedShare(t, c, "Zoë", 0)
			t.Cleanup(func() { hideSharer(t, shareID) })
			setScore(t, shareID, 4)
			resp := c.getPage("/api/shares/"+shareID+"/preview", tt.lang, tt.host)
			if cookies := resp.Header.Values("Set-Cookie"); len(cookies) != 0 {
				t.Fatalf("the preview page set cookies %v", cookies)
			}
			lang, metas := expectPage(t, resp, http.StatusOK)
			shareURL := tt.origin + "/s/" + shareID
			image := tt.origin + "/api/shares/" + shareID + "/preview.png?l=" + tt.l + "&v=1"
			want := map[string]string{
				"og:type": "website", "og:site_name": "What The Flag", "og:title": tt.title, "og:url": shareURL,
				"og:locale": tt.locale, "og:image": image, "og:image:type": "image/png", "og:image:width": "1200",
				"og:image:height": "630", "twitter:card": "summary_large_image", "twitter:title": tt.title,
				"twitter:image": image, "canonical": shareURL, "og:description": tt.description,
				"twitter:description": tt.description, "description": tt.description, "og:image:alt": tt.alt,
			}
			if lang != tt.html {
				t.Fatalf("lang = %q, want %q", lang, tt.html)
			}
			for k, v := range want {
				if metas[k] != v {
					t.Fatalf("%s = %q, want %q", k, metas[k], v)
				}
			}
			expectPreview(t, c.get(strings.TrimPrefix(image, tt.origin)))
		})
	}
	t.Run("not_found", func(t *testing.T) {
		c := newClient(t, srv)
		hidden := finishedShare(t, c, "hidden", 1)
		hideSharer(t, hidden)
		scoreless := finishedShare(t, newClient(t, srv), "scoreless", 0)
		for _, id := range []string{"nope", "00000000-0000-4000-8000-000000000000", playingShare(t, srv), hidden, scoreless} {
			_, metas := expectPage(t, c.get("/api/shares/"+id+"/preview"), http.StatusNotFound)
			if metas["og:image"] != "https://what-the-flag.de/og.png" || metas["og:title"] != "What The Flag" {
				t.Fatalf("%s: og:image %q, og:title %q, want the generic page", id, metas["og:image"], metas["og:title"])
			}
		}
	})
}

// savePreview writes png to file in the directory PREVIEW_DIR names, if it names one.
func savePreview(t *testing.T, file string, png []byte) {
	t.Helper()
	dir := os.Getenv("PREVIEW_DIR")
	if dir == "" {
		return
	}
	if err := os.MkdirAll(dir, 0o750); err != nil { //nolint:gosec // G703: PREVIEW_DIR is the developer's output directory.
		t.Fatalf("create %s: %v", dir, err)
	}
	if err := os.WriteFile(filepath.Join(dir, file), png, 0o600); err != nil { //nolint:gosec // G703: as MkdirAll.
		t.Fatalf("write %s: %v", file, err)
	}
}

// expectPage checks a preview page answer's status, headers and noindex. It returns the page's lang and
// its metas by property or name, with the canonical link's href as "canonical".
func expectPage(t *testing.T, resp *http.Response, status int) (string, map[string]string) {
	t.Helper()
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != status {
		t.Fatalf("status = %d, want %d", resp.StatusCode, status)
	}
	if got := resp.Header.Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Fatalf("Content-Type = %q, want text/html; charset=utf-8", got)
	}
	if got := resp.Header.Get("Cache-Control"); got != "no-cache" {
		t.Fatalf("Cache-Control = %q, want no-cache", got)
	}
	doc, err := html.Parse(resp.Body)
	if err != nil {
		t.Fatalf("parse page: %v", err)
	}
	lang, metas := pageMetas(doc)
	if metas["robots"] != "noindex" {
		t.Fatalf("robots = %q, want noindex", metas["robots"])
	}
	return lang, metas
}

// pageMetas returns a page's lang and its metas by property or name, with the canonical link's href as "canonical".
func pageMetas(doc *html.Node) (string, map[string]string) {
	lang, metas := "", map[string]string{}
	for n := range doc.Descendants() {
		if n.Type != html.ElementNode {
			continue
		}
		attr := map[string]string{}
		for _, a := range n.Attr {
			attr[a.Key] = a.Val
		}
		switch {
		case n.DataAtom == atom.Html:
			lang = attr["lang"]
		case n.DataAtom == atom.Meta && attr["property"] != "":
			metas[attr["property"]] = attr["content"]
		case n.DataAtom == atom.Meta && attr["name"] != "":
			metas[attr["name"]] = attr["content"]
		case n.DataAtom == atom.Link && attr["rel"] == "canonical":
			metas["canonical"] = attr["href"]
		}
	}
	return lang, metas
}

// expectPreview checks a preview image answer: 200, a 1200×630 PNG under 300 000 bytes, cacheable for an hour.
// It returns the PNG.
func expectPreview(t *testing.T, resp *http.Response) []byte {
	t.Helper()
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200; body %s", resp.StatusCode, body)
	}
	if got := resp.Header.Get("Content-Type"); got != "image/png" {
		t.Fatalf("Content-Type = %q, want image/png", got)
	}
	if got := resp.Header.Get("Cache-Control"); got != "public, max-age=3600" {
		t.Fatalf("Cache-Control = %q, want public, max-age=3600", got)
	}
	if len(body) >= 300000 {
		t.Fatalf("preview has %d bytes, want under 300000", len(body))
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(body))
	if err != nil || format != "png" || cfg.Width != 1200 || cfg.Height != 630 {
		t.Fatalf("preview = %s %d×%d (%v), want a 1200×630 png", format, cfg.Width, cfg.Height, err)
	}
	return body
}
