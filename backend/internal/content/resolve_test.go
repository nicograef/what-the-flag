package content

import (
	"strings"
	"testing"

	"github.com/nicograef/what-the-flag/internal/country"
)

func TestResolve(t *testing.T) {
	cat := testCatalogue()
	mledoze := country.Source{Name: "mledoze/countries", URL: "https://github.com/mledoze/countries"}
	ratio := Item{
		ID:     "fact.DJ.area-vs-germany",
		Text:   country.Names{De: "Dschibuti – Fläche: Deutschland ist etwa 15-mal so groß.", En: "Djibouti – area: Germany is about 15 times its size."},
		Source: mledoze,
		Basis:  map[string]string{"area": "23200", "germanyArea": "357114", "ratio": "15.39284"},
	}
	// capital names Berlin, a card value of DE, so only an edit ships it.
	capital := Item{
		ID:     "fact.DE.area-rank",
		Text:   country.Names{De: "Deutschland – Berlin liegt hier.", En: "Germany – Berlin is here."},
		Source: mledoze,
		Basis:  map[string]string{"area": "357114"},
	}
	edit := &country.Names{De: "Dschibuti – Fläche: Deutschland ist rund 15-mal so groß.", En: "Djibouti – area: Germany is about 15 times as large."}
	written := &country.Names{De: "Deutschland – hat über 1.500 Brauereien.", En: "Germany – has over 1,500 breweries."}
	brewers := &country.Source{Name: "Deutscher Brauer-Bund", URL: "https://brauer-bund.de"}
	long := &country.Names{De: "Dschibuti – " + strings.Repeat("sehr ", 30) + "klein.", En: "Djibouti – small."}
	files := func(js ...Judgement) Files {
		return Files{DerivedFacts: []Item{ratio, capital}, Facts: js}
	}
	ar := arabic()
	phrases := Item{ID: ar.ID, Language: ar.Language, Lang: ar.Lang, Dir: ar.Dir, Words: ar.Words, Source: ar.Source,
		Basis: map[string]string{"hello": "1"}}
	phraseFiles := func(js ...Judgement) Files {
		return Files{DerivedPhraseSets: []Item{phrases}, PhraseSets: js}
	}
	limited := arabic()
	vendored, verified := zugspitze()
	unverified := verified
	unverified.Refs = []Ref{{"Q3375", PropElevation, "2963"}}
	unverified.Text = country.Names{De: "Deutschland – die Zugspitze ragt 2.963 m auf.", En: "Germany – the Zugspitze rises 2,963 m."}
	copied := verified
	copied.Lead = "" // a draft is guarded against every lead of its country, cited or not
	copied.Text = country.Names{De: "Deutschland – mit 2962 Metern über dem Meeresspiegel der höchste Gipfel.", En: "Germany – the Zugspitze rises 2,962 m."}
	draftFiles := func(d Draft, js ...Judgement) Files {
		f := vendored
		f.Drafts, f.Facts = []Draft{d}, js
		return f
	}
	dav := &country.Source{Name: "Deutscher Alpenverein", URL: "https://www.alpenverein.de"}

	tests := []struct {
		name  string
		files Files
		id    string
		// status is the id's wanted status; problem, when set, a substring of a wanted gate problem.
		status  Status
		problem string
		// ships is the de text the id ships, empty for none.
		ships string
	}{
		{"status generated", files(), ratio.ID, StatusGenerated, "", ""},
		{"status accepted", files(Judgement{ID: ratio.ID, Status: StatusAccepted, Hash: ratio.Hash()}), ratio.ID, StatusAccepted, "", ratio.Text.De},
		{"status edited", files(Judgement{ID: ratio.ID, Status: StatusEdited, Hash: ratio.Hash(), Text: edit, Reason: "rund reads better"}),
			ratio.ID, StatusEdited, "", edit.De},
		{"status rejected", files(Judgement{ID: ratio.ID, Status: StatusRejected, Hash: ratio.Hash(), Reason: "dull"}), ratio.ID, StatusRejected, "", ""},
		{"status written", files(Judgement{ID: "fact.DE.breweries", Status: StatusWritten, Text: written, Source: brewers}),
			"fact.DE.breweries", StatusWritten, "", written.De},
		{"status stale", files(Judgement{ID: ratio.ID, Status: StatusAccepted, Hash: "000000000000"}), ratio.ID, StatusStale, "stale: judged hash 000000000000", ""},
		{"status invalid", files(), capital.ID, StatusInvalid, "", ""},

		{"unknown id", files(Judgement{ID: "fact.DJ.landlocked", Status: StatusAccepted, Hash: ratio.Hash()}),
			"fact.DJ.landlocked", "", "unknown id", ""},
		{"duplicate id", files(
			Judgement{ID: ratio.ID, Status: StatusRejected, Hash: ratio.Hash(), Reason: "dull"},
			Judgement{ID: ratio.ID, Status: StatusAccepted, Hash: ratio.Hash()},
		), ratio.ID, StatusRejected, "data/facts.json: fact.DJ.area-vs-germany: the id occurs twice", ""},
		{"written id a generator holds", files(Judgement{ID: ratio.ID, Status: StatusWritten, Text: written, Source: brewers}),
			ratio.ID, StatusInvalid, "a written id must be one no generator holds", ""},
		{"written key Q42", files(Judgement{ID: "fact.DE.Q42", Status: StatusWritten, Text: written, Source: brewers}),
			"fact.DE.Q42", "", "written key Q42 is a Wikidata anchor", ""},
		{"over 140 characters", files(Judgement{ID: ratio.ID, Status: StatusEdited, Hash: ratio.Hash(), Text: long, Reason: "longer"}),
			ratio.ID, StatusInvalid, "de text has 168 characters, over 140", ""},
		{"unknown pool code", files(Judgement{ID: "fact.XX.breweries", Status: StatusWritten, Text: written, Source: brewers}),
			"fact.XX.breweries", "", "unknown pool code XX", ""},
		{"accepted invalid item", files(Judgement{ID: capital.ID, Status: StatusAccepted, Hash: capital.Hash()}),
			capital.ID, StatusInvalid, "an invalid item cannot be accepted", ""},
		{"edit fails number check", files(Judgement{ID: ratio.ID, Status: StatusEdited, Hash: ratio.Hash(), Reason: "old figure",
			Text: &country.Names{De: "Dschibuti – Deutschland ist etwa 13-mal so groß.", En: "Djibouti – Germany is about 15 times its size."}}),
			ratio.ID, StatusInvalid, `de "13" equals no basis value`, ""},
		{"missing field", files(Judgement{ID: ratio.ID, Status: StatusRejected, Hash: ratio.Hash()}),
			ratio.ID, StatusInvalid, "a rejected judgement needs a reason", ""},

		{"status unverified", draftFiles(unverified), unverified.ID, StatusUnverified, "", ""},
		{"accepted draft", draftFiles(verified, Judgement{ID: verified.ID, Status: StatusAccepted, Hash: verified.Hash()}),
			verified.ID, StatusAccepted, "", verified.Text.De},
		{"accepted unverified draft", draftFiles(unverified, Judgement{ID: unverified.ID, Status: StatusAccepted, Hash: unverified.Hash()}),
			unverified.ID, StatusUnverified, "an unverified draft cannot be accepted", ""},
		{"edit of unverified draft needs a source", draftFiles(unverified, Judgement{ID: unverified.ID, Status: StatusEdited, Hash: unverified.Hash(),
			Text: &verified.Text, Reason: "refetched elevation"}), unverified.ID, StatusInvalid, "an edit of an unverified draft needs its own https source", ""},
		{"edit of unverified draft with a source", draftFiles(unverified, Judgement{ID: unverified.ID, Status: StatusEdited, Hash: unverified.Hash(),
			Text: &verified.Text, Source: dav, Reason: "refetched elevation"}), unverified.ID, StatusEdited, "", verified.Text.De},
		{"accepted draft copies a lead", draftFiles(copied, Judgement{ID: copied.ID, Status: StatusAccepted, Hash: copied.Hash()}),
			copied.ID, StatusInvalid, "de shares 8 consecutive words with lead de:Q183", ""},

		{"id of another kind", files(Judgement{ID: phrases.ID, Status: StatusAccepted, Hash: phrases.Hash()}),
			phrases.ID, "", "data/facts.json: phrases.ar: a phrases id in the fact file; move it to data/phrase-sets.json", ""},
		{"phrase set accepted", phraseFiles(Judgement{ID: phrases.ID, Status: StatusAccepted, Hash: phrases.Hash()}),
			phrases.ID, StatusAccepted, "", "سلام"},
		{"phrase set edited", phraseFiles(Judgement{ID: phrases.ID, Status: StatusEdited, Hash: phrases.Hash(), Reason: "everyday greeting",
			Words: append([]country.Word{{Key: "hello", Word: "مرحبا", Transliteration: "marḥaban"}}, ar.Words[1:]...)}),
			phrases.ID, StatusEdited, "", "مرحبا"},
		{"phrase set edit fails a check", phraseFiles(Judgement{ID: phrases.ID, Status: StatusEdited, Hash: phrases.Hash(), Reason: "shorter",
			Words: ar.Words[:3]}), phrases.ID, StatusInvalid, "the edited set cannot ship: 3 words, under 4", ""},
		{"written limited phrase set", phraseFiles(Judgement{ID: "phrases.ar.DJ", Status: StatusWritten, Words: limited.Words,
			Lang: "ar", Dir: "rtl", Source: &wiktionary}), "phrases.ar.DJ", StatusWritten, "", "سلام"},
		{"written phrase set limited where neither official nor regional", phraseFiles(Judgement{ID: "phrases.ar.UZ", Status: StatusWritten, Words: limited.Words,
			Lang: "ar", Dir: "rtl", Source: &wiktionary}), "phrases.ar.UZ", StatusInvalid, "limited to UZ, where ar is neither official nor regional", ""},
		{"written phrase set without dir", phraseFiles(Judgement{ID: "phrases.ar.DJ", Status: StatusWritten, Words: limited.Words,
			Lang: "ar", Source: &wiktionary}), "phrases.ar.DJ", "", "a written judgement needs a dir", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := Resolve(tt.files, cat)
			if got := resolvedStatus(res, tt.id); got != tt.status {
				t.Errorf("status of %s = %q, want %q", tt.id, got, tt.status)
			}
			switch {
			case tt.problem == "" && len(res.Problems) > 0:
				t.Errorf("problems %q, want none", res.Problems)
			case tt.problem != "" && !strings.Contains(strings.Join(res.Problems, "\n"), tt.problem):
				t.Errorf("problems %q lack %q", res.Problems, tt.problem)
			}
			if ships := shipped(res, tt.id); ships != tt.ships {
				t.Errorf("ships %q, want %q", ships, tt.ships)
			}
		})
	}
}

// resolvedStatus returns the status res gives id, empty when it holds no such item.
func resolvedStatus(res Resolution, id string) Status {
	var got Status
	for _, it := range res.Items {
		if it.ID == id {
			got = it.Status
		}
	}
	return got
}

// shipped returns the fact's de text, or the phrase set's first word, that res ships under id in any country.
func shipped(res Resolution, id string) string {
	var ships string
	for _, facts := range res.Facts {
		for _, f := range facts {
			if f.ID == id {
				ships = f.Text.De
			}
		}
	}
	for _, sets := range res.PhraseSets {
		for _, s := range sets {
			if s.ID == id {
				ships = s.Words[0].Word
			}
		}
	}
	return ships
}

// zugspitze returns vendored inputs that state the Zugspitze's elevation, with the German lead of Germany, and a draft resting on them.
func zugspitze() (Files, Draft) {
	files := Files{
		Sitelinks: []SitelinkRow{{Code: "DE", Item: "Q183"}},
		Geography: []GeographyRow{{Code: "DE", Property: PropHighestPoint, Item: "Q3375",
			Label: country.Names{De: "Zugspitze", En: "Zugspitze"}, Elevation: "2962", Country: "Q183"}},
		Leads: []Lead{{ID: "de:Q183", Lang: "de", Entity: "Q183", Revision: "1",
			URL:  "https://de.wikipedia.org/wiki/Deutschland",
			Text: "Deutschlands Zugspitze ist mit 2962 Metern über dem Meeresspiegel der höchste Gipfel des Wettersteingebirges."}},
	}
	draft := Draft{Item: Item{
		ID:     "fact.DE.Q3375",
		Text:   country.Names{De: "Deutschland – die Zugspitze ragt 2.962 m auf.", En: "Germany – the Zugspitze rises 2,962 m."},
		Source: country.Source{Name: "Wikipedia", URL: "https://de.wikipedia.org/wiki/Deutschland"},
		Basis:  map[string]string{"Q3375 P2044": "2962", "lead": "de:Q183", "leadRevision": "1"},
		Refs:   []Ref{{"Q3375", PropElevation, "2962"}},
	}, Lead: "de:Q183"}
	return files, draft
}
