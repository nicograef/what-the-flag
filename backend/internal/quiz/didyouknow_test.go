package quiz

import (
	"testing"

	"github.com/nicograef/what-the-flag/internal/country"
)

func TestPickDidYouKnow(t *testing.T) {
	fact := func(id string) country.Fact {
		return country.Fact{ID: id, Text: country.Names{De: id, En: id}, Source: country.Source{Name: "S", URL: "https://example.org"}}
	}
	oneFact := &country.Country{Code: "AA", Facts: []country.Fact{fact("fact.AA.a")}}
	twoFacts := &country.Country{Code: "BB", Facts: []country.Fact{fact("fact.BB.a"), fact("fact.BB.b")}}
	runID := func(i int) RunID { return RunID{15: byte(i)} }
	picked := func(t *testing.T, target *country.Country, reason EndReason, id RunID) string {
		t.Helper()
		card := PickDidYouKnow(target, reason, id)
		if card == nil {
			return ""
		}
		if card.Fact == nil {
			t.Fatalf("PickDidYouKnow(%s, %s, %v) holds no fact", target.Code, reason, id)
		}
		return card.Fact.ID
	}
	tests := []struct {
		name string
		test func(t *testing.T)
	}{
		{"a target with one fact gets that fact", func(t *testing.T) {
			for _, reason := range []EndReason{EndWrong, EndTimeout} {
				if got := picked(t, oneFact, reason, runID(0)); got != "fact.AA.a" {
					t.Fatalf("%s: pick = %q, want fact.AA.a", reason, got)
				}
			}
		}},
		{"every fact of a two-fact target is picked", func(t *testing.T) {
			seen := map[string]bool{}
			for i := range 32 {
				seen[picked(t, twoFacts, EndWrong, runID(i))] = true
			}
			if len(seen) != 2 || !seen["fact.BB.a"] || !seen["fact.BB.b"] {
				t.Fatalf("picks over run ids 0-31 = %v, want fact.BB.a and fact.BB.b", seen)
			}
		}},
		{"the same run id gives the same pick twice", func(t *testing.T) {
			for i := range 32 {
				first := picked(t, twoFacts, EndWrong, runID(i))
				if first == "" {
					t.Fatalf("run id %d: no card", i)
				}
				if again := picked(t, twoFacts, EndWrong, runID(i)); again != first {
					t.Fatalf("run id %d: pick %q, then %q", i, first, again)
				}
			}
		}},
		{"a completed run gets no card", func(t *testing.T) {
			if card := PickDidYouKnow(oneFact, EndCompleted, runID(0)); card != nil {
				t.Fatalf("PickDidYouKnow = %+v, want nil", card)
			}
		}},
		{"a target without facts gets no card", func(t *testing.T) {
			if card := PickDidYouKnow(&country.Country{Code: "CC"}, EndWrong, runID(0)); card != nil {
				t.Fatalf("PickDidYouKnow = %+v, want nil", card)
			}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.test)
	}
}
