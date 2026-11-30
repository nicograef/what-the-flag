package main

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/nicograef/what-the-flag/internal/content"
	"github.com/nicograef/what-the-flag/internal/country"
)

func planFixture() (content.Files, *country.Catalogue) {
	cat := country.NewCatalogue(country.Dataset{Countries: []country.Country{
		{Code: "DE", Name: country.Names{De: "Deutschland", En: "Germany"}},
		{Code: "ML", Name: country.Names{De: "Mali", En: "Mali"}},
	}})
	files := content.Files{
		Sitelinks: []content.SitelinkRow{{Code: "DE", Item: "Q183"}, {Code: "ML", Item: "Q912"}},
		Geography: []content.GeographyRow{
			{Code: "ML", Property: content.PropHighestPoint, Item: "Q1454300",
				Label: country.Names{De: "Hombori Tondo", En: "Mount Hombori"}, Elevation: "1153.0", Country: "Q912"},
			{Code: "ML", Property: content.PropDrivingSide, Item: "Q14565199",
				Label: country.Names{De: "rechts", En: "right"}, Country: "Q912"},
		},
		Heritage: []content.HeritageRow{
			{Code: "ML", Site: "Q9427", Label: country.Names{De: "Timbuktu", En: "Timbuktu"}, Sitelinks: 90},
			{Code: "ML", Site: "Q503823", Label: country.Names{De: "Grabmal von Askia", En: "Tomb of Askia"}, Sitelinks: 40},
		},
		DerivedFacts: []content.Item{{ID: "fact.ML.highest-point"}, {ID: "fact.ML.landlocked"}},
		Drafts:       []content.Draft{{Item: content.Item{ID: "fact.ML.Q9427"}}, {Item: content.Item{ID: "fact.ML.Q503823"}}},
		Facts:        []content.Judgement{{ID: "fact.ML.Q9427", Status: content.StatusAccepted, Hash: "0123456789ab"}},
		Leads: []content.Lead{
			{ID: "de:Q912", Lang: "de", Entity: "Q912", Title: "Mali", Text: "Mali ist ein Binnenstaat in Westafrika."},
			{ID: "en:Q9427", Lang: "en", Entity: "Q9427", Title: "Timbuktu", Text: "Timbuktu is a city in Mali."},
			{ID: "en:Q183", Lang: "en", Entity: "Q183", Title: "Germany", Text: "Germany is a country in Central Europe."},
		},
		Calls: map[string]content.CallRecord{},
	}
	return files, cat
}

func byCode(calls []call, code string) call {
	i := slices.IndexFunc(calls, func(c call) bool { return c.Code == code })
	if i < 0 {
		panic(code + " has no call")
	}
	return calls[i]
}

func TestPlanCalls(t *testing.T) {
	t.Run("scope over 200 calls fails", testPlanScopeOver200CallsFails)
	t.Run("covered anchors reach the call", testPlanCoveredAnchorsReachTheCall)
	t.Run("unchanged inputs hash skips", testPlanUnchangedInputsHashSkips)
	t.Run("redraft plans an unchanged call", testPlanRedraftPlansAnUnchangedCall)
	t.Run("judging a draft leaves the hash unchanged", testPlanJudgingADraftLeavesTheHashUnchanged)
	t.Run("changed lead changes only its country's hash", testPlanChangedLeadChangesOnlyItsCountrySHash)
}

func testPlanScopeOver200CallsFails(t *testing.T) {
	files, cat := planFixture()
	scope := make([]string, 0, 201)
	for i := range 201 {
		scope = append(scope, fmt.Sprintf("%c%c", 'A'+i/26, 'A'+i%26))
	}
	_, _, err := planCalls(files, cat, scope, false)
	if err == nil || !strings.Contains(err.Error(), "at most 200 calls") {
		t.Fatalf("err = %v, want the 200-call cap", err)
	}
}

func testPlanCoveredAnchorsReachTheCall(t *testing.T) {
	files, cat := planFixture()
	calls, _ := mustPlan(t, files, cat, []string{"ML"}, false)
	ml := byCode(calls, "ML")
	// The highest point's property and point, and the judged draft; neither the unjudged draft nor P1622,
	// which has no derived fact.
	if want := []string{"P610", "Q1454300", "Q9427"}; !slices.Equal(ml.Covered, want) {
		t.Errorf("Covered = %v, want %v", ml.Covered, want)
	}
	if want := "<covered>P610 Q1454300 Q9427</covered>"; !strings.Contains(ml.Request.User, want) {
		t.Errorf("the request lacks %q:\n%s", want, ml.Request.User)
	}
}

func testPlanUnchangedInputsHashSkips(t *testing.T) {
	files, cat := planFixture()
	first, _ := mustPlan(t, files, cat, []string{"DE", "ML"}, false)
	files.Calls["ML"] = content.CallRecord{InputsHash: byCode(first, "ML").InputsHash}
	calls, skipped := mustPlan(t, files, cat, []string{"DE", "ML"}, false)
	if len(calls) != 1 || calls[0].Code != "DE" || len(skipped) != 1 || skipped[0].Code != "ML" {
		t.Errorf("calls %v, skipped %v; want a call for DE and ML skipped", codes(calls), codes(skipped))
	}
}

func testPlanRedraftPlansAnUnchangedCall(t *testing.T) {
	files, cat := planFixture()
	first, _ := mustPlan(t, files, cat, []string{"ML"}, false)
	files.Calls["ML"] = content.CallRecord{InputsHash: first[0].InputsHash}
	calls, skipped := mustPlan(t, files, cat, []string{"ML"}, true)
	if len(calls) != 1 || len(skipped) != 0 || calls[0].InputsHash != first[0].InputsHash {
		t.Errorf("calls %v, skipped %v; want ML planned with its recorded hash", codes(calls), codes(skipped))
	}
}

func testPlanJudgingADraftLeavesTheHashUnchanged(t *testing.T) {
	files, cat := planFixture()
	before, _ := mustPlan(t, files, cat, []string{"ML"}, false)
	files.Facts = append(files.Facts, content.Judgement{ID: "fact.ML.Q503823", Status: content.StatusRejected, Hash: "0123456789ab"})
	after, _ := mustPlan(t, files, cat, []string{"ML"}, false)
	if before[0].InputsHash != after[0].InputsHash {
		t.Error("judging a draft changed ML's inputs hash")
	}
	if !slices.Contains(after[0].Covered, "Q503823") {
		t.Errorf("Covered = %v lacks the judged draft Q503823", after[0].Covered)
	}
}

func testPlanChangedLeadChangesOnlyItsCountrySHash(t *testing.T) {
	files, cat := planFixture()
	before, _ := mustPlan(t, files, cat, []string{"DE", "ML"}, false)
	files.Leads[1].Text = "Timbuktu is an ancient city in Mali."
	after, _ := mustPlan(t, files, cat, []string{"DE", "ML"}, false)
	if byCode(before, "ML").InputsHash == byCode(after, "ML").InputsHash {
		t.Error("ML's inputs hash ignores its heritage site's lead")
	}
	if byCode(before, "DE").InputsHash != byCode(after, "DE").InputsHash {
		t.Error("DE's inputs hash changed with ML's lead")
	}
}

func mustPlan(t *testing.T, files content.Files, cat *country.Catalogue, scope []string, redraft bool) (calls, skipped []call) {
	t.Helper()
	calls, skipped, err := planCalls(files, cat, scope, redraft)
	if err != nil {
		t.Fatal(err)
	}
	return calls, skipped
}

func codes(calls []call) []string {
	out := make([]string, len(calls))
	for i, c := range calls {
		out[i] = c.Code
	}
	return out
}
