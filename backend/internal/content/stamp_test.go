package content

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/nicograef/what-the-flag/internal/country"
)

func TestStamp(t *testing.T) {
	cat := testCatalogue()
	mledoze := country.Source{Name: "mledoze/countries", URL: "https://github.com/mledoze/countries"}
	ratio := Item{
		ID:     "fact.DJ.area-vs-germany",
		Text:   country.Names{De: "Dschibuti – Fläche: Deutschland ist etwa 15-mal so groß.", En: "Djibouti – area: Germany is about 15 times its size."},
		Source: mledoze,
		Basis:  map[string]string{"area": "23200", "germanyArea": "357114", "ratio": "15.39284"},
	}
	landlocked := Item{
		ID:     "fact.AT.landlocked",
		Text:   country.Names{De: "Österreich – hat keinen Zugang zum Meer.", En: "Austria – has no access to the sea."},
		Source: mledoze,
		Basis:  map[string]string{"landlocked": "true"},
	}
	// capital names Berlin, a card value of DE, so it is invalid.
	capital := Item{
		ID:     "fact.DE.area-rank",
		Text:   country.Names{De: "Deutschland – Berlin liegt hier.", En: "Germany – Berlin is here."},
		Source: mledoze,
		Basis:  map[string]string{"area": "357114"},
	}
	passing := &country.Names{De: "Dschibuti – Fläche: Deutschland ist rund 15-mal so groß.", En: "Djibouti – area: Germany is about 15 times as large."}
	failing := &country.Names{De: "Dschibuti – Deutschland ist etwa 13-mal so groß.", En: "Djibouti – Germany is about 15 times its size."}
	// language names Arabic, a card value of DJ.
	language := &country.Names{De: "Dschibuti – spricht Arabisch; Deutschland ist rund 15-mal so groß.", En: "Djibouti – Germany is about 15 times its size."}
	edited := func(text *country.Names, hash string) Judgement {
		return Judgement{ID: ratio.ID, Status: StatusEdited, Hash: hash, Text: text, Reason: "rund reads better"}
	}

	tests := []struct {
		name       string
		judgements []Judgement
		status     Status
		pattern    string
		want       []Judgement // the judgements after stamping, nil when Stamp fails
		stamped    []string
		err        string // a substring of the wanted error
	}{
		{"glob stamps generated", nil, StatusAccepted, "fact.*.landlocked",
			[]Judgement{{ID: landlocked.ID, Status: StatusAccepted, Hash: landlocked.Hash()}}, []string{landlocked.ID}, ""},
		{"glob skips edited", []Judgement{edited(passing, "000000000000")}, StatusRejected, "fact.*",
			[]Judgement{
				{ID: landlocked.ID, Status: StatusRejected, Hash: landlocked.Hash()},
				{ID: capital.ID, Status: StatusRejected, Hash: capital.Hash()},
				edited(passing, "000000000000"),
			}, []string{landlocked.ID, capital.ID}, ""},
		{"glob keeps another judgement", []Judgement{{ID: landlocked.ID, Status: StatusRejected, Hash: landlocked.Hash(), Reason: "dull"}},
			StatusAccepted, "fact.[AD][TJ].*",
			[]Judgement{
				{ID: landlocked.ID, Status: StatusRejected, Hash: landlocked.Hash(), Reason: "dull"},
				{ID: ratio.ID, Status: StatusAccepted, Hash: ratio.Hash()},
			}, []string{ratio.ID}, ""},
		{"exact id restamps passing edit", []Judgement{edited(passing, "000000000000")}, StatusEdited, ratio.ID,
			[]Judgement{edited(passing, ratio.Hash())}, []string{ratio.ID}, ""},
		{"exact id refuses failing edit", []Judgement{edited(failing, "000000000000")}, StatusEdited, ratio.ID,
			nil, nil, `de "13" equals no basis value`},
		{"exact id refuses edit naming a card value", []Judgement{edited(language, "000000000000")}, StatusEdited, ratio.ID,
			nil, nil, `de names its official language "Arabisch"`},
		{"exact id flips accepted to rejected", []Judgement{{ID: ratio.ID, Status: StatusAccepted, Hash: ratio.Hash()}}, StatusRejected, ratio.ID,
			[]Judgement{{ID: ratio.ID, Status: StatusRejected, Hash: ratio.Hash()}}, []string{ratio.ID}, ""},
		{"refuses invalid", nil, StatusAccepted, "fact.*", nil, nil, "fact.DE.area-rank is invalid"},
		{"restamps stale accepted", []Judgement{{ID: landlocked.ID, Status: StatusAccepted, Hash: "000000000000"}}, StatusAccepted, "fact.*.landlocked",
			[]Judgement{{ID: landlocked.ID, Status: StatusAccepted, Hash: landlocked.Hash()}}, []string{landlocked.ID}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := Resolve(Files{DerivedFacts: []Item{ratio, landlocked, capital}, Facts: tt.judgements}, cat)
			got, stamped, err := Stamp(tt.judgements, res, cat, tt.status, tt.pattern)
			if tt.err != "" {
				wantErrContaining(t, err, tt.err)
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			slices.Sort(stamped)
			slices.Sort(tt.stamped)
			if !slices.Equal(stamped, tt.stamped) {
				t.Errorf("stamped %q, want %q", stamped, tt.stamped)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("judgements\n%+v\nwant\n%+v", got, tt.want)
			}
		})
	}

	t.Run("refuses unverified", func(t *testing.T) {
		files, draft := zugspitze()
		draft.Refs = []Ref{{"Q3375", PropElevation, "2963"}}
		files.Drafts = []Draft{draft}
		_, _, err := Stamp(nil, Resolve(files, cat), cat, StatusAccepted, "fact.DE.*")
		wantErrContaining(t, err, "fact.DE.Q3375 is an unverified draft")
	})
}

func wantErrContaining(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("error %v, want one with %q", err, want)
	}
}
