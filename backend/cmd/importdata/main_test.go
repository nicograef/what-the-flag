package main

import (
	"bytes"
	"crypto/sha256"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestJudgeFailureWritesOnlyDerived(t *testing.T) {
	// A stale judgement fails the gate.
	stale := `{"judgements": [{"id": "fact.ML.landlocked", "status": "accepted", "hash": "000000000000"}]}`
	tests := []struct {
		name  string
		check bool
		want  []string // the files run adds or changes
	}{
		{"judge failure", false, []string{"data/generated/facts.derived.json"}},
		{"check", true, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			if err := os.CopyFS(filepath.Join(root, "data"), os.DirFS("../../../data")); err != nil {
				t.Fatal(err)
			}
			if err := os.RemoveAll(filepath.Join(root, "data", "generated")); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(root, "data", "facts.json"), []byte(stale), 0o600); err != nil {
				t.Fatal(err)
			}
			before := snapshot(t, root)
			var stderr bytes.Buffer
			if code := run(root, tt.check, &stderr); code != 1 {
				t.Fatalf("exit %d, want 1; stderr:\n%s", code, stderr.String())
			}
			if !strings.Contains(stderr.String(), "fact.ML.landlocked: stale") {
				t.Errorf("stderr lacks the stale judgement:\n%s", stderr.String())
			}
			after := snapshot(t, root)
			var changed []string
			for name, sum := range after {
				if before[name] != sum {
					changed = append(changed, name)
				}
			}
			slices.Sort(changed)
			if !slices.Equal(changed, tt.want) || len(after) != len(before)+len(tt.want) {
				t.Fatalf("run changed %q of %d files, want %q", changed, len(after), tt.want)
			}
		})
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
