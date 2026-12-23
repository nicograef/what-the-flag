package main

import (
	"encoding/json"
	"io/fs"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/nicograef/what-the-flag/internal/country"
)

func TestExport(t *testing.T) {
	files, cat := batchFixture()
	calls, _, err := planCalls(files, cat, []string{"ML", "DE"}, false)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	var out strings.Builder
	if err := export(&out, dir, calls, []call{{Code: "FR"}}, false); err != nil {
		t.Fatal(err)
	}
	if err := export(&out, dir, calls, nil, false); err == nil || !strings.Contains(err.Error(), "already holds files") {
		t.Errorf("a second export into %s: error %v, want the directory refused", dir, err)
	}
	var index struct{ Countries []string }
	readJSON(t, dir, "index.json", &index)
	if want := []string{"ML", "DE"}; !reflect.DeepEqual(index.Countries, want) {
		t.Errorf("index countries %v, want %v", index.Countries, want)
	}
	if !strings.Contains(out.String(), "skip FR") {
		t.Errorf("the output lacks the skipped call:\n%s", out.String())
	}
	for _, c := range calls {
		var got struct {
			System, User string
			Schema       any
			MaxTokens    int
		}
		readJSON(t, dir, c.Code+".request.json", &got)
		schema, err := json.Marshal(c.Request.Schema)
		if err != nil {
			t.Fatal(err)
		}
		var wantSchema any
		if err := json.Unmarshal(schema, &wantSchema); err != nil {
			t.Fatal(err)
		}
		if got.System != c.Request.System || got.User != c.Request.User {
			t.Errorf("%s: the exported system or user message differs from the planned call's", c.Code)
		}
		if !reflect.DeepEqual(got.Schema, wantSchema) || got.MaxTokens != 4000 {
			t.Errorf("%s: schema %v and max tokens %d, want the planned call's %v and 4000", c.Code, got.Schema, got.MaxTokens, wantSchema)
		}
	}
}

func readJSON(t *testing.T, dir, name string, v any) {
	t.Helper()
	raw, err := fs.ReadFile(os.DirFS(dir), name)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, v); err != nil {
		t.Fatal(err)
	}
}

func TestCompileSchema(t *testing.T) {
	if _, err := compileSchema(factSchema([]string{"de:Q912"}), "schema"); err != nil {
		t.Fatalf("the fact schema does not compile: %v", err)
	}
	// at walks the schema's nested objects along keys.
	at := func(s map[string]any, keys ...string) map[string]any {
		t.Helper()
		for _, k := range keys {
			next, ok := s[k].(map[string]any)
			if !ok {
				t.Fatalf("the schema has no object at %q", k)
			}
			s = next
		}
		return s
	}
	draft := func(s map[string]any) map[string]any { return at(s, "properties", "drafts", "items") }
	for _, tt := range []struct {
		name, want string
		edit       func(s map[string]any)
	}{
		{"keyword without check, where no reply reaches", `schema.drafts[]: the schema keyword "maxItems" has no check`,
			func(s map[string]any) { draft(s)["maxItems"] = 3 }},
		{"keyword value of another type", `schema.drafts[].text.de: the schema keyword "minLength" has a value of type float64`,
			func(s map[string]any) {
				at(draft(s), "properties", "text", "properties")["de"] = map[string]any{"type": "string", "minLength": 1.0}
			}},
		{"enum of another type", `schema.drafts[].lead: the schema keyword "enum" has a value of type []interface {}`,
			func(s map[string]any) {
				at(draft(s), "properties")["lead"] = map[string]any{"type": "string", "enum": []any{""}}
			}},
	} {
		s := factSchema(nil)
		tt.edit(s)
		if _, err := compileSchema(s, "schema"); err == nil || err.Error() != tt.want {
			t.Errorf("%s: error %v, want %s", tt.name, err, tt.want)
		}
	}
}

func TestPrintCounts(t *testing.T) {
	cat := country.NewCatalogue(country.Dataset{Countries: []country.Country{
		{Code: "DE", Name: country.Names{De: "Deutschland", En: "Germany"}},
		{Code: "FR", Name: country.Names{De: "Frankreich", En: "France"}},
		{Code: "ML", Name: country.Names{De: "Mali", En: "Mali"}},
		{Code: "NE", Name: country.Names{De: "Niger", En: "Niger"}},
	}})
	shipped := map[string][]country.Fact{
		"DE": {{ID: "fact.DE.a"}, {ID: "fact.DE.b"}, {ID: "fact.DE.c"}},
		"FR": {{ID: "fact.FR.a"}},
		"ML": {{ID: "fact.ML.a"}, {ID: "fact.ML.b"}, {ID: "fact.ML.c"}, {ID: "fact.ML.d"}},
	}
	var out strings.Builder
	if err := printCounts(&out, cat, shipped, 3); err != nil {
		t.Fatal(err)
	}
	want := `NE 0
FR 1
DE 3
ML 4
below 3 (2 of 4): NE FR
`
	if out.String() != want {
		t.Errorf("output:\n%s\nwant:\n%s", out.String(), want)
	}
}
