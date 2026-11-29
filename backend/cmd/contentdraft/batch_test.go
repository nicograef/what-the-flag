package main

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/nicograef/what-the-flag/internal/content"
	"github.com/nicograef/what-the-flag/internal/country"
)

// replayModel replays recorded replies from testdata in call order.
type replayModel struct {
	replies []string
	drafted int
}

func (m *replayModel) countTokens(context.Context, request) (int64, error) {
	return 0, errors.New("a batch counts no tokens")
}

func (m *replayModel) draft(context.Context, request) (string, error) {
	if m.drafted == len(m.replies) {
		return "", errors.New("no recorded reply left")
	}
	raw, err := os.ReadFile(filepath.Join("testdata", m.replies[m.drafted]))
	m.drafted++
	return string(raw), err
}

// batchFixture is planFixture with each lead's article URL and revision, a German Mali lead long enough to copy, and
// a third heritage site without a lead.
func batchFixture() (content.Files, *country.Catalogue) {
	files, cat := planFixture()
	files.Heritage = append(files.Heritage,
		content.HeritageRow{Code: "ML", Site: "Q2001", Label: country.Names{De: "Altstädte von Djenné", En: "Old Towns of Djenné"}, Sitelinks: 30})
	files.Leads[0].Text = "Mali ist ein Binnenstaat in Westafrika und grenzt an sieben andere Staaten der Region."
	for i, l := range files.Leads {
		files.Leads[i].Revision = "1"
		files.Leads[i].URL = "https://" + l.Lang + ".wikipedia.org/wiki/" + l.Title
	}
	return files, cat
}

// batch plans the scope's calls and runs them over the recorded replies. It returns the files with the drafted file
// the batch saved last, read back, the model, the batch's log and its error.
func batch(t *testing.T, files content.Files, cat *country.Catalogue, scope []string, replies ...string) (content.Files, *replayModel, string, error) {
	t.Helper()
	m := &replayModel{replies: replies}
	saved, log, runErr := batchWith(t, files, cat, scope, m)
	if saved != nil {
		var err error
		if files.Drafts, files.Calls, err = content.ReadDrafted(fstest.MapFS{content.DraftedFactsPath: {Data: saved}}); err != nil {
			t.Fatal(err)
		}
	}
	return files, m, log, runErr
}

// batchWith plans the scope's calls and runs them over m. It returns the drafted file the batch saved last, the
// batch's log and its error.
func batchWith(t *testing.T, files content.Files, cat *country.Catalogue, scope []string, m model) ([]byte, string, error) {
	t.Helper()
	calls, _, err := planCalls(files, cat, scope)
	if err != nil {
		t.Fatal(err)
	}
	var log strings.Builder
	var saved []byte
	err = runBatch(context.Background(), &log, m, "claude-opus-5-5", files, calls, func(raw []byte) error {
		saved = raw
		return nil
	})
	return saved, log.String(), err
}

// replyDir writes each reply to <dir>/<CC>.json, as Claude Code agents write them, and returns dir.
func replyDir(t *testing.T, replies map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for code, raw := range replies {
		if err := os.WriteFile(filepath.Join(dir, code+".json"), []byte(raw), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func recorded(t *testing.T, name string) string {
	t.Helper()
	raw, err := fs.ReadFile(os.DirFS("testdata"), name)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func draftIDs(files content.Files) []string {
	ids := make([]string, len(files.Drafts))
	for i, d := range files.Drafts {
		ids[i] = d.ID
	}
	return ids
}

func TestDraftBatch(t *testing.T) {
	ml := []string{"ML"}

	t.Run("unchanged inputs make no call", func(t *testing.T) {
		for _, reply := range []string{"ml-kept.json", "ml-dropped.json"} {
			files, cat := batchFixture()
			files, m, _, err := batch(t, files, cat, ml, reply)
			if err != nil || m.drafted != 1 {
				t.Fatalf("%s: first run: %d calls, error %v; want 1 call", reply, m.drafted, err)
			}
			if _, m, _, err = batch(t, files, cat, ml); err != nil || m.drafted != 0 {
				t.Errorf("%s: second run: %d calls, error %v; want none", reply, m.drafted, err)
			}
		}
	})

	t.Run("judged draft kept", func(t *testing.T) {
		files, cat := batchFixture()
		judged := files.Drafts[0]
		files.Facts = append(files.Facts, content.Judgement{ID: "fact.ML.P1622", Status: content.StatusRejected, Hash: "0123456789ab", Reason: "dull"})
		files, _, log, err := batch(t, files, cat, ml, "ml-judged.json")
		if err != nil {
			t.Fatal(err)
		}
		if want := []string{"fact.ML.Q503823", "fact.ML.Q9427"}; !slices.Equal(draftIDs(files), want) {
			t.Fatalf("drafts %v, want %v", draftIDs(files), want)
		}
		if got := files.Drafts[1]; !reflect.DeepEqual(got, judged) {
			t.Errorf("the judged draft became\n%+v\nwant\n%+v", got, judged)
		}
		if got := files.Drafts[0].Text.En; got != "Mali – the Tomb of Askia is a UNESCO World Heritage Site." {
			t.Errorf("the unjudged Q503823 draft was not replaced: its en text is %q", got)
		}
		for _, why := range []string{`anchor "Q9427": the anchor is covered`, `anchor "P1622": a curated entry holds the id`} {
			if !strings.Contains(log, why) {
				t.Errorf("the log lacks %q:\n%s", why, log)
			}
		}
	})

	t.Run("guard failure not written", func(t *testing.T) {
		files, cat := batchFixture()
		files, _, log, err := batch(t, files, cat, ml, "ml-guard.json")
		if err != nil {
			t.Fatal(err)
		}
		if want := []string{"fact.ML.Q9427"}; !slices.Equal(draftIDs(files), want) {
			t.Errorf("drafts %v, want only the judged %v", draftIDs(files), want)
		}
		if _, ok := files.Calls["ML"]; !ok {
			t.Error("the call is not recorded")
		}
		// P1622 cites another lead than the one it copies, Q503823 cites none.
		for _, why := range []string{`anchor "P1622": copy guard: de shares 8 consecutive words with lead de:Q912`,
			`anchor "Q503823": copy guard: de shares 8 consecutive words with lead de:Q912`,
			`anchor "Q2001": fact check: de "2004" equals no cited value`} {
			if !strings.Contains(log, why) {
				t.Errorf("the log lacks %q:\n%s", why, log)
			}
		}
	})

	t.Run("failed call stops batch", func(t *testing.T) {
		files, cat := batchFixture()
		files, m, _, err := batch(t, files, cat, []string{"ML", "DE"}, "ml-kept.json", "de-truncated.json")
		if err == nil || !strings.Contains(err.Error(), "the call for DE failed") {
			t.Fatalf("error %v, want DE's call failed", err)
		}
		if m.drafted != 2 {
			t.Errorf("%d calls, want 2", m.drafted)
		}
		if _, ok := files.Calls["DE"]; ok {
			t.Error("the failed call is recorded")
		}
		rec, ok := files.Calls["ML"]
		if !ok || rec.Model != "claude-opus-5-5" || rec.Contract != contractVersion() {
			t.Errorf("ML's call record %+v, want the model and the contract version", rec)
		}
		if want := []string{"fact.ML.P1622", "fact.ML.Q503823", "fact.ML.Q9427"}; !slices.Equal(draftIDs(files), want) {
			t.Fatalf("drafts %v, want %v", draftIDs(files), want)
		}
		p1622 := files.Drafts[0]
		if want := (country.Source{Name: "Wikipedia", URL: "https://de.wikipedia.org/wiki/Mali"}); p1622.Source != want {
			t.Errorf("source %+v, want the cited lead's article %+v", p1622.Source, want)
		}
		if want := map[string]string{"Q912 P1622": "Q14565199", "lead": "de:Q912", "leadRevision": "1"}; !reflect.DeepEqual(p1622.Basis, want) {
			t.Errorf("basis %v, want %v", p1622.Basis, want)
		}
	})

	t.Run("bad anchor dropped", func(t *testing.T) {
		var log string
		for _, reply := range []string{"ml-bad-anchor.json", "ml-own-item.json"} {
			files, cat := batchFixture()
			files, _, out, err := batch(t, files, cat, ml, reply)
			if err != nil {
				t.Fatal(err)
			}
			if want := []string{"fact.ML.Q9427"}; !slices.Equal(draftIDs(files), want) {
				t.Errorf("%s: drafts %v, want only the judged %v", reply, draftIDs(files), want)
			}
			log += out
		}
		for _, why := range []string{`anchor "capital": the anchor is no Wikidata item or property`,
			`anchor "Q503823": no cited ref has the anchor as its subject`,
			`anchor "P2044": no cited ref on the country's item has the anchor as its property`,
			`anchor "Q912": the anchor is the country's own item`} {
			if !strings.Contains(log, why) {
				t.Errorf("the log lacks %q:\n%s", why, log)
			}
		}
	})
	t.Run("ingest matches recorded batch", func(t *testing.T) {
		for _, reply := range []string{"ml-kept.json", "ml-dropped.json", "ml-judged.json", "ml-guard.json", "ml-bad-anchor.json", "ml-own-item.json"} {
			files, cat := batchFixture()
			wantSaved, wantLog, err := batchWith(t, files, cat, ml, &replayModel{replies: []string{reply}})
			if err != nil {
				t.Fatal(err)
			}
			saved, log, err := batchWith(t, files, cat, ml, replyFiles{dir: replyDir(t, map[string]string{"ML": recorded(t, reply)})})
			if err != nil {
				t.Fatalf("%s: %v", reply, err)
			}
			if !bytes.Equal(saved, wantSaved) || log != wantLog {
				t.Errorf("%s: the ingest saved\n%s\nlogging\n%s\nwant\n%s\nlogging\n%s", reply, saved, log, wantSaved, wantLog)
			}
		}
	})

	t.Run("bad reply file stops ingest", func(t *testing.T) {
		draft := func(field string) string {
			fields := map[string]string{
				"anchor": `"anchor": "P1622"`, "text": `"text": {"de": "Deutschland – Rechtsverkehr.", "en": "Germany – traffic keeps right."}`,
				"refs": `"refs": [{"subject": "Q183", "property": "P1622", "value": "Q14565199"}]`, "lead": `"lead": ""`,
			}
			if field != "" {
				fields[field] = map[string]string{
					"text": `"text": {"de": "", "en": "Germany – traffic keeps right."}`, "refs": `"refs": []`,
					"lead": `"lead": "de:Q912"`, "anchor": `"anchor": "P1622", "note": "extra"`,
				}[field]
			}
			return `{"drafts": [{` + fields["anchor"] + `, ` + fields["text"] + `, ` + fields["refs"] + `, ` + fields["lead"] + `}]}`
		}
		files, cat := batchFixture()
		if _, _, err := batchWith(t, files, cat, []string{"DE"}, replyFiles{dir: replyDir(t, map[string]string{"DE": draft("")})}); err != nil {
			t.Fatalf("a reply in the schema failed: %v", err)
		}
		for name, de := range map[string]*string{
			"missing reply": nil, "empty text": new(draft("text")), "no refs": new(draft("refs")),
			"lead of another call": new(draft("lead")), "unknown key": new(draft("anchor")),
			"missing lead": new(strings.Replace(draft(""), `, "lead": ""`, "", 1)),
		} {
			replies := map[string]string{"ML": recorded(t, "ml-kept.json")}
			if de != nil {
				replies["DE"] = *de
			}
			files, cat := batchFixture()
			saved, _, err := batchWith(t, files, cat, []string{"ML", "DE"}, replyFiles{dir: replyDir(t, replies)})
			if err == nil || !strings.Contains(err.Error(), "the call for DE failed") {
				t.Fatalf("%s: error %v, want DE's call failed", name, err)
			}
			_, calls, err := content.ReadDrafted(fstest.MapFS{content.DraftedFactsPath: {Data: saved}})
			if err != nil {
				t.Fatal(err)
			}
			if _, ok := calls["ML"]; !ok {
				t.Errorf("%s: the finished ML call is not recorded", name)
			}
			if _, ok := calls["DE"]; ok {
				t.Errorf("%s: the failed DE call is recorded", name)
			}
		}
	})
}
