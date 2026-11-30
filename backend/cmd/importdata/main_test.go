package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/nicograef/what-the-flag/internal/content"
)

// committed stands for the derived file the fresh pipeline renders.
const committed = "committed"

func TestJudgeFailureWritesOnlyDerived(t *testing.T) {
	// A stale judgement fails the gate.
	stale := `{"judgements": [{"id": "fact.ML.landlocked", "status": "accepted", "hash": "000000000000"}]}`
	tests := []struct {
		name    string
		curated string
		derived string // the committed derived file, empty for none, committed for the fresh one
		opts    options
		code    int
		stderr  string
		// data lists the files under data/ that run adds or changes; owned, whether it writes the dataset and flags.
		data  []string
		owned bool
	}{
		{"judge failure", stale, "", options{}, 1, "fact.ML.landlocked: stale", []string{"data/generated/facts.derived.json"}, false},
		{"check", stale, "", options{check: true}, 1, "fact.ML.landlocked: stale", nil, false},
		{"hand-edited derived file", `{"judgements": []}`, `{"items": [{"id": "fact.ML.landlocked", "hash": "edited"`, options{}, 0, "",
			[]string{"data/generated/facts.derived.json"}, true},
		// -judge stamps from the resolution even while the gate fails, and writes only the curated file.
		{"judge restamps despite gate failure", stale, committed, options{judge: "accepted", ids: "fact.ML.landlocked"}, 0, "",
			[]string{"data/facts.json"}, false},
		{"judge glob matching nothing", stale, committed, options{judge: "accepted", ids: "fact.*.no-such-kind"}, 1, "match no generated item", nil, false},
		{"judge over a stale derived file", stale, "", options{judge: "accepted", ids: "fact.ML.landlocked"}, 1, "run `make data` first", nil, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := copyData(t)
			replaceDerived(t, root, tt.derived)
			if err := os.WriteFile(filepath.Join(root, "data", "facts.json"), []byte(tt.curated), 0o600); err != nil {
				t.Fatal(err)
			}
			before := snapshot(t, root)
			var stderr bytes.Buffer
			if code := run(root, tt.opts, io.Discard, &stderr); code != tt.code || !strings.Contains(stderr.String(), tt.stderr) {
				t.Fatalf("exit %d, want %d with %q; stderr:\n%s", code, tt.code, tt.stderr, stderr.String())
			}
			after := snapshot(t, root)
			data, owned := changes(before, after)
			if !slices.Equal(data, tt.data) || owned != tt.owned {
				t.Fatalf("run changed %q under data/ and wrote the dataset and flags: %t; want %q and %t", data, owned, tt.data, tt.owned)
			}
			for name := range before {
				if _, ok := after[name]; !ok {
					t.Errorf("run deleted %s", name)
				}
			}
		})
	}
}

func TestRunRejectsFlags(t *testing.T) {
	tests := []struct {
		name   string
		opts   options
		stderr string
	}{
		{"pattern without a kind", options{judge: "accepted", ids: "*"}, `-ids "*" must start with fact. or phrases.`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stderr bytes.Buffer
			if code := run(filepath.Join(t.TempDir(), "missing"), tt.opts, io.Discard, &stderr); code != 1 || !strings.Contains(stderr.String(), tt.stderr) {
				t.Fatalf("exit %d, want 1 with %q; stderr:\n%s", code, tt.stderr, stderr.String())
			}
		})
	}
}

func TestJudgePhraseSetIntoItsOwnFile(t *testing.T) {
	const ids = "phrases.hu"
	root := copyData(t)
	clearJudgements(t, root, "data/facts.json", "data/phrase-sets.json")
	before := snapshot(t, root)
	var stderr bytes.Buffer
	if code := run(root, options{judge: "accepted", ids: ids}, io.Discard, &stderr); code != 0 {
		t.Fatalf("exit %d, want 0; stderr:\n%s", code, stderr.String())
	}
	var changed []string
	for name, sum := range snapshot(t, root) {
		if before[name] != sum {
			changed = append(changed, name)
		}
	}
	if want := []string{"data/phrase-sets.json"}; !slices.Equal(changed, want) {
		t.Fatalf("run changed %q, want %q", changed, want)
	}
	var file struct {
		Judgements      []content.Judgement        `json:"judgements"`
		WiktionaryCodes map[string]json.RawMessage `json:"wiktionaryCodes"`
	}
	raw, err := fs.ReadFile(os.DirFS(root), "data/phrase-sets.json")
	if err == nil {
		err = json.Unmarshal(raw, &file)
	}
	if err != nil {
		t.Fatal(err)
	}
	var committed struct {
		WiktionaryCodes map[string]json.RawMessage `json:"wiktionaryCodes"`
	}
	if raw, err = os.ReadFile("../../../data/phrase-sets.json"); err == nil {
		err = json.Unmarshal(raw, &committed)
	}
	if err != nil {
		t.Fatal(err)
	}
	if len(file.Judgements) != 1 || file.Judgements[0].ID != ids || file.Judgements[0].Status != content.StatusAccepted {
		t.Errorf("judgements %+v, want %s accepted", file.Judgements, ids)
	}
	if len(committed.WiktionaryCodes) == 0 || !reflect.DeepEqual(file.WiktionaryCodes, committed.WiktionaryCodes) {
		t.Errorf("wiktionaryCodes %s, want the committed %s", file.WiktionaryCodes, committed.WiktionaryCodes)
	}
}

// copyData returns a temporary root holding a copy of the committed data directory.
func copyData(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if err := os.CopyFS(filepath.Join(root, "data"), os.DirFS("../../../data")); err != nil {
		t.Fatal(err)
	}
	return root
}

// replaceDerived replaces the derived fact file under root with derived: none when empty, the committed one for committed.
func replaceDerived(t *testing.T, root, derived string) {
	t.Helper()
	const name = "data/generated/facts.derived.json"
	r, err := os.OpenRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = r.Close() }()
	fresh, err := r.ReadFile(name)
	if err == nil {
		err = r.Remove(name)
	}
	if err != nil {
		t.Fatal(err)
	}
	if derived == committed {
		derived = string(fresh)
	}
	if derived == "" {
		return
	}
	if err := r.WriteFile(name, []byte(derived), 0o600); err != nil {
		t.Fatal(err)
	}
}

// changes returns the sorted files under data/ whose hash differs between the snapshots, and whether after holds a file outside data/.
func changes(before, after map[string][32]byte) (data []string, owned bool) {
	for name, sum := range after {
		switch {
		case !strings.HasPrefix(name, "data/"):
			owned = true
		case before[name] != sum:
			data = append(data, name)
		}
	}
	slices.Sort(data)
	return data, owned
}

// clearJudgements empties the judgements of curated files under root, so a test stamps
// against no judgement whatever the committed data holds.
func clearJudgements(t *testing.T, root string, names ...string) {
	t.Helper()
	r, err := os.OpenRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = r.Close() }()
	for _, name := range names {
		var file map[string]json.RawMessage
		raw, err := r.ReadFile(name)
		if err == nil {
			err = json.Unmarshal(raw, &file)
		}
		if err == nil {
			file["judgements"] = json.RawMessage("[]")
			raw, err = json.Marshal(file)
		}
		if err == nil {
			err = r.WriteFile(name, raw, 0o600)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
}

// snapshot maps each file under root to its content's hash.
func snapshot(t *testing.T, root string) map[string][32]byte {
	t.Helper()
	files := map[string][32]byte{}
	fsys := os.DirFS(root)
	err := fs.WalkDir(fsys, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		raw, err := fs.ReadFile(fsys, name)
		files[name] = sha256.Sum256(raw)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}
