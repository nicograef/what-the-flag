package main

import (
	"context"
	"strings"
	"testing"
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
