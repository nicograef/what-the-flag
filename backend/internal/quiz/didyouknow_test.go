package quiz

import (
	"fmt"
	"maps"
	"slices"
	"testing"

	"github.com/nicograef/what-the-flag/internal/country"
)

func dykFact(id string) country.Fact {
	return country.Fact{ID: id, Text: country.Names{De: id, En: id}, Source: country.Source{Name: "S", URL: "https://example.org"}}
}

func dykSet(id string) country.PhraseSet {
	return country.PhraseSet{ID: id, Language: "xx", Lang: "xx", Dir: "ltr", Words: []country.Word{{Key: "hello", Word: "hi"}}}
}

func dykRunID(i int) RunID { return RunID{15: byte(i)} }

// picked returns the ID of the card PickDidYouKnow gives target in run id, "" for no card.
func picked(t *testing.T, target *country.Country, id RunID) string {
	t.Helper()
	card := PickDidYouKnow(target, id)
	if card == nil {
		return ""
	}
	if (card.Fact == nil) == (card.Phrases == nil) {
		t.Fatalf("PickDidYouKnow(%s, %v) = %+v, want exactly one of fact and phrases", target.Code, id, card)
	}
	if card.Phrases != nil {
		return card.Phrases.ID
	}
	return card.Fact.ID
}

func TestPickDidYouKnow(t *testing.T) {
	tests := []struct {
		name   string
		target *country.Country
		want   string
	}{
		{"a target with one fact gets that fact", &country.Country{Code: "AA", Facts: []country.Fact{dykFact("fact.AA.a")}}, "fact.AA.a"},
		{"a target with one phrase set gets that set", &country.Country{Code: "DD", PhraseSets: []country.PhraseSet{dykSet("phrases.xx")}}, "phrases.xx"},
		{"a target without shipped content gets no card", &country.Country{Code: "CC"}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := picked(t, tt.target, dykRunID(0)); got != tt.want {
				t.Fatalf("pick = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestPickDidYouKnowPicksEveryCandidate(t *testing.T) {
	tests := []struct {
		name   string
		target *country.Country
		want   []string
	}{
		{"two facts", &country.Country{Code: "BB", Facts: []country.Fact{dykFact("fact.BB.a"), dykFact("fact.BB.b")}},
			[]string{"fact.BB.a", "fact.BB.b"}},
		{"one fact and one set", &country.Country{Code: "EE", Facts: []country.Fact{dykFact("fact.EE.a")}, PhraseSets: []country.PhraseSet{dykSet("phrases.xx")}},
			[]string{"fact.EE.a", "phrases.xx"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			seen := map[string]bool{}
			for i := range 32 {
				seen[picked(t, tt.target, dykRunID(i))] = true
			}
			if got := slices.Sorted(maps.Keys(seen)); !slices.Equal(got, tt.want) {
				t.Fatalf("picks over run ids 0-31 = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPickDidYouKnowWeighsAFactAgainstTenPhraseSets(t *testing.T) {
	target := &country.Country{Code: "FF", Facts: []country.Fact{dykFact("fact.FF.a")}}
	for i := range 10 {
		target.PhraseSets = append(target.PhraseSets, dykSet(fmt.Sprintf("phrases.x%d", i)))
	}
	facts := 0
	for i := range 100 {
		if picked(t, target, dykRunID(i)) == "fact.FF.a" {
			facts++
		}
	}
	if facts < 35 || facts > 65 {
		t.Fatalf("fact picks over run ids 0-99 = %d, want 35 to 65", facts)
	}
}

func TestPickDidYouKnowRepeatsForARunID(t *testing.T) {
	target := &country.Country{Code: "BB", Facts: []country.Fact{dykFact("fact.BB.a"), dykFact("fact.BB.b")}}
	for i := range 32 {
		first := picked(t, target, dykRunID(i))
		if first == "" {
			t.Fatalf("run id %d: no card", i)
		}
		if again := picked(t, target, dykRunID(i)); again != first {
			t.Fatalf("run id %d: pick %q, then %q", i, first, again)
		}
	}
}
