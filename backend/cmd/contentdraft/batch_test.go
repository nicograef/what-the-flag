package main

import (
	"io"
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

// batchFixture adds a German Mali lead long enough to copy and a third heritage site without a lead.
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

// batch returns the files with the drafted file the batch saved last read back, the planned call count, the log and
// the error.
func batch(t *testing.T, files content.Files, cat *country.Catalogue, scope []string, replies map[string]string) (content.Files, int, string, error) {
	t.Helper()
	calls := plan(t, files, cat, scope)
	raw := make(map[string]string, len(replies))
	for code, name := range replies {
		raw[code] = recorded(t, name)
	}
	saved, log, runErr := ingest(t, files, calls, agentDir(t, calls, raw, false), false)
	if saved != nil {
		files.Drafts, files.Calls = readSaved(t, saved)
	}
	return files, len(calls), log, runErr
}

func plan(t *testing.T, files content.Files, cat *country.Catalogue, scope []string) []call {
	t.Helper()
	calls, _ := mustPlan(t, files, cat, scope, false)
	return calls
}

func readSaved(t *testing.T, saved []byte) ([]content.Draft, map[string]content.CallRecord) {
	t.Helper()
	drafts, calls, err := content.ReadDrafted(fstest.MapFS{content.DraftedFactsPath: {Data: saved}})
	if err != nil {
		t.Fatal(err)
	}
	return drafts, calls
}

func batchWith(files content.Files, calls []call, draft func(call) ([]byte, error)) ([]byte, string, error) {
	var log strings.Builder
	var saved []byte
	err := runBatch(&log, draft, "claude-opus-5-5", files, calls, func(raw []byte) error {
		saved = raw
		return nil
	})
	return saved, log.String(), err
}

func agentDir(t *testing.T, calls []call, replies map[string]string, redraft bool) string {
	t.Helper()
	dir := t.TempDir()
	if err := export(io.Discard, dir, calls, nil, redraft); err != nil {
		t.Fatal(err)
	}
	for code, raw := range replies {
		if err := os.WriteFile(filepath.Join(dir, code+".json"), []byte(raw), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func ingest(t *testing.T, files content.Files, calls []call, dir string, redraft bool) ([]byte, string, error) {
	t.Helper()
	m, err := newReplyFiles(dir, calls, nil, redraft)
	if err != nil {
		t.Fatal(err)
	}
	return batchWith(files, calls, m.draft)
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

var mlScope = []string{"ML"}

func TestDraftBatch(t *testing.T) {
	t.Run("unchanged inputs make no call", testBatchUnchangedInputsMakeNoCall)
	t.Run("judged draft kept", testBatchJudgedDraftKept)
	t.Run("guard failure not written", testBatchGuardFailureNotWritten)
	t.Run("failed call stops batch", testBatchFailedCallStopsBatch)
	t.Run("malformed model reply stops batch", testBatchMalformedModelReplyStopsBatch)
	t.Run("bad anchor dropped", testBatchBadAnchorDropped)
	t.Run("redraft keeps judged drafts", testBatchRedraftKeepsJudgedDrafts)
	t.Run("ingest refuses a redraft mismatch", testBatchIngestRefusesARedraftMismatch)
	t.Run("ingest scope differs from export", testBatchIngestScopeDiffersFromExport)
	t.Run("stopped ingest resumes", testBatchStoppedIngestResumes)
	t.Run("bad reply file stops ingest", testBatchBadReplyFileStopsIngest)
}

func testBatchUnchangedInputsMakeNoCall(t *testing.T) {
	for _, reply := range []string{"ml-kept.json", "ml-dropped.json"} {
		files, cat := batchFixture()
		files, n, _, err := batch(t, files, cat, mlScope, map[string]string{"ML": reply})
		if err != nil || n != 1 {
			t.Fatalf("%s: first run: %d calls, error %v; want 1 call", reply, n, err)
		}
		if _, n, _, err = batch(t, files, cat, mlScope, nil); err != nil || n != 0 {
			t.Errorf("%s: second run: %d calls, error %v; want none", reply, n, err)
		}
	}
}

func testBatchJudgedDraftKept(t *testing.T) {
	files, cat := batchFixture()
	judged := files.Drafts[0]
	files.Facts = append(files.Facts, content.Judgement{ID: "fact.ML.P1622", Status: content.StatusRejected, Hash: "0123456789ab", Reason: "dull"})
	files, _, log, err := batch(t, files, cat, mlScope, map[string]string{"ML": "ml-judged.json"})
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
	wantLogLines(t, log, `anchor "Q9427": the anchor is covered`, `anchor "P1622": a curated entry holds the id`)
}

func testBatchGuardFailureNotWritten(t *testing.T) {
	files, cat := batchFixture()
	files, _, log, err := batch(t, files, cat, mlScope, map[string]string{"ML": "ml-guard.json"})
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
	wantLogLines(t, log, `anchor "P1622": copy guard: de shares 8 consecutive words with lead de:Q912`,
		`anchor "Q503823": copy guard: de shares 8 consecutive words with lead de:Q912`,
		`anchor "Q2001": fact check: de "2004" equals no cited value`)
}

func testBatchFailedCallStopsBatch(t *testing.T) {
	files, cat := batchFixture()
	files, _, _, err := batch(t, files, cat, []string{"ML", "DE"}, map[string]string{"ML": "ml-kept.json", "DE": "de-truncated.json"})
	if err == nil || !strings.Contains(err.Error(), "the call for DE failed") || !strings.Contains(err.Error(), "the reply does not fit the schema") {
		t.Fatalf("error %v, want DE's call failed on its truncated reply", err)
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
}

func testBatchMalformedModelReplyStopsBatch(t *testing.T) {
	files, cat := batchFixture()
	de := plan(t, files, cat, []string{"DE"})
	for _, tt := range []struct{ reply, want string }{
		{reply: recorded(t, "de-truncated.json"), want: "invalid character '\\n' in string"},
		{reply: `{"drafts": [], "note": "extra"}`, want: `unknown object member name "note"`},
		{reply: `{"drafts": []} {}`, want: "after top-level value"},
		{reply: `{"drafts": []}}`, want: "after top-level value"},
		{reply: `{}`, want: "the reply has no drafts array"},
		{reply: `{"drafts": [{"anchor": "P1622", "text": {"de": "Deutschland – Rechtsverkehr."}, "refs": [], "lead": ""}]}`,
			want: "draft 1 of the reply lacks a de or en text"},
	} {
		saved, _, err := batchWith(files, de, func(call) ([]byte, error) { return []byte(tt.reply), nil })
		if err == nil || !strings.HasPrefix(err.Error(), "the call for DE failed, so the batch stops: ") || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("reply %.30q: error %v, want DE's call failed: %s", tt.reply, err, tt.want)
		}
		if saved != nil {
			t.Errorf("reply %.30q: the failed call saved the drafted file", tt.reply)
		}
	}
}

func testBatchBadAnchorDropped(t *testing.T) {
	var log strings.Builder
	for _, reply := range []string{"ml-bad-anchor.json", "ml-own-item.json"} {
		files, cat := batchFixture()
		files, _, out, err := batch(t, files, cat, mlScope, map[string]string{"ML": reply})
		if err != nil {
			t.Fatal(err)
		}
		if want := []string{"fact.ML.Q9427"}; !slices.Equal(draftIDs(files), want) {
			t.Errorf("%s: drafts %v, want only the judged %v", reply, draftIDs(files), want)
		}
		log.WriteString(out)
	}
	wantLogLines(t, log.String(), `anchor "capital": the anchor is no Wikidata item or property`,
		`anchor "Q503823": no cited ref has the anchor as its subject`,
		`anchor "P2044": no cited ref on the country's item has the anchor as its property`,
		`anchor "Q912": the anchor is the country's own item`)
}

func testBatchRedraftKeepsJudgedDrafts(t *testing.T) {
	files, cat := batchFixture()
	files, _, _, err := batch(t, files, cat, mlScope, map[string]string{"ML": "ml-kept.json"})
	if err != nil {
		t.Fatal(err)
	}
	rejected := files.Drafts[slices.IndexFunc(files.Drafts, func(d content.Draft) bool { return d.ID == "fact.ML.P1622" })]
	files.Facts = append(files.Facts, content.Judgement{ID: rejected.ID, Status: content.StatusRejected, Hash: "0123456789ab", Reason: "dull"})
	if calls, _, err := planCalls(files, cat, mlScope, false); err != nil || len(calls) != 0 {
		t.Fatalf("without redraft: %d calls, error %v; want ML skipped", len(calls), err)
	}
	calls, _ := mustPlan(t, files, cat, mlScope, true)
	saved, log, err := ingest(t, files, calls, agentDir(t, calls, map[string]string{"ML": recorded(t, "ml-judged.json")}, true), true)
	if err != nil {
		t.Fatal(err)
	}
	files.Drafts, files.Calls = readSaved(t, saved)
	if want := []string{"fact.ML.P1622", "fact.ML.Q503823", "fact.ML.Q9427"}; !slices.Equal(draftIDs(files), want) {
		t.Fatalf("drafts %v, want %v", draftIDs(files), want)
	}
	if !reflect.DeepEqual(files.Drafts[0], rejected) {
		t.Errorf("the rejected draft became\n%+v\nwant\n%+v", files.Drafts[0], rejected)
	}
	wantLogLines(t, log, `anchor "P1622": the anchor is covered`, `anchor "Q9427": the anchor is covered`)
}

func testBatchIngestRefusesARedraftMismatch(t *testing.T) {
	files, cat := batchFixture()
	calls := plan(t, files, cat, mlScope)
	_, err := newReplyFiles(agentDir(t, calls, nil, false), calls, nil, true)
	if err == nil || !strings.Contains(err.Error(), "has redraft false, the ingest true") {
		t.Errorf("error %v, want the mismatch refused", err)
	}
}

func testBatchIngestScopeDiffersFromExport(t *testing.T) {
	for _, tt := range []struct {
		exported, ingested []string
		want               string
	}{
		{exported: []string{"ML", "DE"}, ingested: mlScope, want: "the scope leaves out DE"},
		{exported: mlScope, ingested: []string{"ML", "DE"}, want: "does not export DE"},
	} {
		files, cat := batchFixture()
		dir := agentDir(t, plan(t, files, cat, tt.exported), nil, false)
		_, err := newReplyFiles(dir, plan(t, files, cat, tt.ingested), nil, false)
		if err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("export %v, ingest %v: error %v, want %s", tt.exported, tt.ingested, err, tt.want)
		}
	}
}

func testBatchStoppedIngestResumes(t *testing.T) {
	files, cat := batchFixture()
	scope := []string{"ML", "DE"}
	first := plan(t, files, cat, scope)
	dir := agentDir(t, first, map[string]string{"ML": recorded(t, "ml-kept.json"), "DE": recorded(t, "de-truncated.json")}, false)
	saved, _, err := ingest(t, files, first, dir, false)
	if err == nil || !strings.Contains(err.Error(), "the call for DE failed") {
		t.Fatalf("error %v, want DE's call failed on its truncated reply", err)
	}
	files.Drafts, files.Calls = readSaved(t, saved)
	if err := os.WriteFile(filepath.Join(dir, "DE.json"), []byte(`{"drafts": []}`), 0o600); err != nil {
		t.Fatal(err)
	}
	calls, skipped := mustPlan(t, files, cat, scope, false)
	replies, err := newReplyFiles(dir, calls, skipped, false)
	if err != nil {
		t.Fatalf("the resumed ingest: %v", err)
	}
	saved, _, err = batchWith(files, calls, replies.draft)
	if err != nil {
		t.Fatal(err)
	}
	if _, records := readSaved(t, saved); len(records) != 2 {
		t.Errorf("call records %v, want ML's and DE's", records)
	}
}

func testBatchBadReplyFileStopsIngest(t *testing.T) {
	const valid = `{"drafts": [{"anchor": "P1622", "text": {"de": "Deutschland – Rechtsverkehr.", "en": "Germany – traffic keeps right."}, ` +
		`"refs": [{"subject": "Q183", "property": "P1622", "value": "Q14565199"}], "lead": ""}]}`
	files, cat := batchFixture()
	de := plan(t, files, cat, []string{"DE"})
	if _, _, err := ingest(t, files, de, agentDir(t, de, map[string]string{"DE": valid}, false), false); err != nil {
		t.Fatalf("a reply in the schema failed: %v", err)
	}
	for _, tt := range []struct {
		name, reply, want string
		changeAfterExport bool
	}{
		{name: "missing reply", want: "no such file"},
		{name: "empty text", want: "draft 1 of the reply lacks a de or en text",
			reply: `{"drafts": [{"anchor": "P1622", "text": {"de": "", "en": "Germany – traffic keeps right."}, ` +
				`"refs": [{"subject": "Q183", "property": "P1622", "value": "Q14565199"}], "lead": ""}]}`},
		{name: "no refs", want: "draft 1 of the reply cites no ref",
			reply: `{"drafts": [{"anchor": "P1622", "text": {"de": "Deutschland – Rechtsverkehr.", "en": "Germany – traffic keeps right."}, ` +
				`"refs": [], "lead": ""}]}`},
		{name: "lead of another call", want: `draft 1 of the reply names the lead "de:Q912", which the call did not send`,
			reply: `{"drafts": [{"anchor": "P1622", "text": {"de": "Deutschland – Rechtsverkehr.", "en": "Germany – traffic keeps right."}, ` +
				`"refs": [{"subject": "Q183", "property": "P1622", "value": "Q14565199"}], "lead": "de:Q912"}]}`},
		{name: "unknown key", want: `unknown object member name "note"`,
			reply: `{"drafts": [{"anchor": "P1622", "note": "extra", "text": {"de": "Deutschland – Rechtsverkehr.", "en": "Germany – traffic keeps right."}, ` +
				`"refs": [{"subject": "Q183", "property": "P1622", "value": "Q14565199"}], "lead": ""}]}`},
		{name: "missing lead", want: "draft 1 of the reply names no lead",
			reply: `{"drafts": [{"anchor": "P1622", "text": {"de": "Deutschland – Rechtsverkehr.", "en": "Germany – traffic keeps right."}, ` +
				`"refs": [{"subject": "Q183", "property": "P1622", "value": "Q14565199"}]}]}`},
		{name: "inputs changed since export", want: "inputs changed since export; re-export", reply: valid, changeAfterExport: true},
	} {
		files, cat := batchFixture()
		replies := map[string]string{"ML": recorded(t, "ml-kept.json")}
		if tt.reply != "" {
			replies["DE"] = tt.reply
		}
		dir := agentDir(t, plan(t, files, cat, []string{"ML", "DE"}), replies, false)
		if tt.changeAfterExport {
			i := slices.IndexFunc(files.Leads, func(l content.Lead) bool { return l.ID == "en:Q183" })
			files.Leads[i].Text = "Germany is a federal republic in Central Europe."
		}
		saved, _, err := ingest(t, files, plan(t, files, cat, []string{"ML", "DE"}), dir, false)
		if err == nil || !strings.Contains(err.Error(), "the call for DE failed") || !strings.Contains(err.Error(), tt.want) {
			t.Fatalf("%s: error %v, want DE's call failed: %s", tt.name, err, tt.want)
		}
		_, calls := readSaved(t, saved)
		if _, ok := calls["ML"]; !ok {
			t.Errorf("%s: the finished ML call is not recorded", tt.name)
		}
		if _, ok := calls["DE"]; ok {
			t.Errorf("%s: the failed DE call is recorded", tt.name)
		}
	}
}

func wantLogLines(t *testing.T, log string, lines ...string) {
	t.Helper()
	for _, line := range lines {
		if !strings.Contains(log, line) {
			t.Errorf("the log lacks %q:\n%s", line, log)
		}
	}
}
