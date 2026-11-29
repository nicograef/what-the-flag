package quiz

import (
	"fmt"
	"testing"

	"github.com/nicograef/what-the-flag/internal/country"
)

func TestPickDidYouKnow(t *testing.T) {
	fact := func(id string) country.Fact {
		return country.Fact{ID: id, Text: country.Names{De: id, En: id}, Source: country.Source{Name: "S", URL: "https://example.org"}}
	}
	oneFact := &country.Country{Code: "AA", Facts: []country.Fact{fact("fact.AA.a")}}
	twoFacts := &country.Country{Code: "BB", Facts: []country.Fact{fact("fact.BB.a"), fact("fact.BB.b")}}
	set := func(id string) country.PhraseSet {
		return country.PhraseSet{ID: id, Language: "xx", Lang: "xx", Dir: "ltr", Words: []country.Word{{Key: "hello", Word: "hi"}}}
	}
	oneSet := &country.Country{Code: "DD", PhraseSets: []country.PhraseSet{set("phrases.xx")}}
	factAndSet := &country.Country{Code: "EE", Facts: []country.Fact{fact("fact.EE.a")}, PhraseSets: []country.PhraseSet{set("phrases.xx")}}
	tenSets := &country.Country{Code: "FF", Facts: []country.Fact{fact("fact.FF.a")}}
	for i := range 10 {
		tenSets.PhraseSets = append(tenSets.PhraseSets, set(fmt.Sprintf("phrases.x%d", i)))
	}
	runID := func(i int) RunID { return RunID{15: byte(i)} }
	picked := func(t *testing.T, target *country.Country, reason EndReason, id RunID) string {
		t.Helper()
		card := PickDidYouKnow(target, reason, id)
		if card == nil {
			return ""
		}
		if (card.Fact == nil) == (card.Phrases == nil) {
			t.Fatalf("PickDidYouKnow(%s, %s, %v) = %+v, want exactly one of fact and phrases", target.Code, reason, id, card)
		}
		if card.Phrases != nil {
			return card.Phrases.ID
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
		{"a target with one phrase set gets that set", func(t *testing.T) {
			for _, reason := range []EndReason{EndWrong, EndTimeout} {
				if got := picked(t, oneSet, reason, runID(0)); got != "phrases.xx" {
					t.Fatalf("%s: pick = %q, want phrases.xx", reason, got)
				}
			}
		}},
		{"every candidate of a one-fact one-set target is picked", func(t *testing.T) {
			seen := map[string]bool{}
			for i := range 32 {
				seen[picked(t, factAndSet, EndWrong, runID(i))] = true
			}
			if len(seen) != 2 || !seen["fact.EE.a"] || !seen["phrases.xx"] {
				t.Fatalf("picks over run ids 0-31 = %v, want fact.EE.a and phrases.xx", seen)
			}
		}},
		{"one fact and ten phrase sets show the fact 35 to 65 times", func(t *testing.T) {
			facts := 0
			for i := range 100 {
				if picked(t, tenSets, EndWrong, runID(i)) == "fact.FF.a" {
					facts++
				}
			}
			if facts < 35 || facts > 65 {
				t.Fatalf("fact picks over run ids 0-99 = %d, want 35 to 65", facts)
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
		{"a target without shipped content gets no card", func(t *testing.T) {
			if card := PickDidYouKnow(&country.Country{Code: "CC"}, EndWrong, runID(0)); card != nil {
				t.Fatalf("PickDidYouKnow = %+v, want nil", card)
			}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.test)
	}
}
