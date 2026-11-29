package main

import (
	"context"
	"encoding/json"
	"io/fs"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/nicograef/what-the-flag/internal/country"
)

// fakeModel counts tokens from a table keyed by the request's user message and records every draft call.
type fakeModel struct {
	tokens  map[string]int64
	counted int
	drafted int
}

func (m *fakeModel) countTokens(_ context.Context, req request) (int64, error) {
	m.counted++
	return m.tokens[req.User], nil
}

func (m *fakeModel) draft(context.Context, request) (string, error) {
	m.drafted++
	return `{"drafts": []}`, nil
}

func TestDryRun(t *testing.T) {
	m := &fakeModel{tokens: map[string]int64{"ml input": 8123, "de input": 9000}}
	calls := []call{
		{Code: "ML", Covered: []string{"P610", "Q1454300"}, Request: request{User: "ml input"}},
		{Code: "DE", Request: request{User: "de input"}},
	}
	var out strings.Builder
	if err := dryRun(context.Background(), &out, "claude-opus-5-5", m, calls, []call{{Code: "FR"}}); err != nil {
		t.Fatal(err)
	}
	want := `model: claude-opus-5-5
call ML: 8123 input tokens; covered: P610 Q1454300
call DE: 9000 input tokens; covered: none
skip FR: inputs unchanged since its recorded call
2 calls, 1 skipped
input tokens: 17123
worst-case output tokens: 8000 (2 calls × 4000, thinking included)
`
	if out.String() != want {
		t.Errorf("output:\n%s\nwant:\n%s", out.String(), want)
	}
	if m.counted != 2 {
		t.Errorf("counted %d calls, want 2", m.counted)
	}
	if m.drafted != 0 {
		t.Errorf("draft called %d times, want 0", m.drafted)
	}
}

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
		paid, err := json.Marshal(messageParams("claude-opus-5-5", c.Request))
		if err != nil {
			t.Fatal(err)
		}
		var sent struct {
			System       []struct{ Text string }
			Messages     []struct{ Content []struct{ Text string } }
			OutputConfig struct{ Format struct{ Schema any } } `json:"output_config"`
			MaxTokens    int                                   `json:"max_tokens"`
		}
		if err := json.Unmarshal(paid, &sent); err != nil {
			t.Fatal(err)
		}
		if got.System != sent.System[0].Text || got.User != sent.Messages[0].Content[0].Text {
			t.Errorf("%s: the exported system or user message differs from the paid call's", c.Code)
		}
		if !reflect.DeepEqual(got.Schema, sent.OutputConfig.Format.Schema) || got.MaxTokens != sent.MaxTokens {
			t.Errorf("%s: schema %v and max tokens %d, want the paid call's %v and %d",
				c.Code, got.Schema, got.MaxTokens, sent.OutputConfig.Format.Schema, sent.MaxTokens)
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
	draft := func(s map[string]any) map[string]any {
		return s["properties"].(map[string]any)["drafts"].(map[string]any)["items"].(map[string]any)
	}
	for _, tt := range []struct {
		name, want string
		edit       func(s map[string]any)
	}{
		{"keyword without check, where no reply reaches", `schema.drafts[]: the schema keyword "maxItems" has no check`,
			func(s map[string]any) { draft(s)["maxItems"] = 3 }},
		{"keyword value of another type", `schema.drafts[].text.de: the schema keyword "minLength" has a value of type float64`,
			func(s map[string]any) {
				draft(s)["properties"].(map[string]any)["text"].(map[string]any)["properties"].(map[string]any)["de"] =
					map[string]any{"type": "string", "minLength": 1.0}
			}},
		{"enum of another type", `schema.drafts[].lead: the schema keyword "enum" has a value of type []interface {}`,
			func(s map[string]any) {
				draft(s)["properties"].(map[string]any)["lead"] = map[string]any{"type": "string", "enum": []any{""}}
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
