package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadCapitalsRejects(t *testing.T) {
	tests := []struct {
		name string
		row  string
		want string
	}{
		{"capital is no Wikidata item", "FR,https://example.org/Q90,Paris,Paris", `capitals.csv:2: capital "https://example.org/Q90" is no Wikidata item`},
		{"code is not alpha-2", "fra,http://www.wikidata.org/entity/Q90,Paris,Paris", `capitals.csv:2: iso2 "fra" is not two capital letters`},
		{"code without a capital is not alpha-2", "fr,,,", `capitals.csv:2: iso2 "fr" is not two capital letters`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, filepath.FromSlash(capitalsPath))
			if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(capitalsHeader+"\n"+tt.row+"\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			root, err := os.OpenRoot(dir)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = root.Close() }()
			if _, err := readCapitals(root); err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error %v, want %q", err, tt.want)
			}
		})
	}
}
