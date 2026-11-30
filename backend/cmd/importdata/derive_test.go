package main

import (
	"testing"

	"github.com/nicograef/what-the-flag/internal/content"
	"github.com/nicograef/what-the-flag/internal/country"
)

func TestDeriveFacts(t *testing.T) {
	// The 11 largest and 11 smallest areas of a literal pool, with DE and AT between them.
	// Edges: RU leads CA, BR leads AU and SM leads LI by far; DZ leads CD by 1.2 %; MT trails GD by 8.9 %.
	pool := []struct {
		code        string
		area        float64
		landlocked  bool
		borders     []string
		currencies  []string
		callingCode string
	}{
		{"RU", 17098242, false, nil, []string{"RUB"}, "+7"},
		{"CA", 9984670, false, nil, []string{"CAD"}, "+1"},
		{"CN", 9706961, false, nil, []string{"CNY"}, ""},
		{"US", 9372610, false, nil, []string{"USD"}, "+1"},
		{"BR", 8515767, false, nil, []string{"BRL"}, ""},
		{"AU", 7692024, false, nil, []string{"AUD"}, ""},
		{"IN", 3287590, false, nil, nil, ""},
		{"AR", 2780400, false, nil, []string{"ARS", "USD"}, ""},
		{"KZ", 2724900, true, nil, nil, "+7"},
		{"DZ", 2499798, false, nil, nil, ""},
		{"CD", 2470000, false, nil, nil, ""},
		{"DE", 357114, false, []string{"AT"}, []string{"EUR"}, ""},
		{"AT", 83871, true, []string{"DE", "LI"}, []string{"EUR"}, ""},
		{"GD", 344, false, nil, []string{"XCD"}, "+1"},
		{"MT", 316, false, nil, []string{"EUR"}, ""},
		{"MV", 300, false, nil, nil, ""},
		{"KN", 261, false, nil, []string{"XCD"}, "+1"},
		{"MH", 181, false, nil, []string{"USD"}, ""},
		{"LI", 160, true, []string{"AT"}, nil, ""},
		{"SM", 61, false, nil, []string{"EUR"}, ""},
		{"TV", 26, false, nil, nil, ""},
		{"NR", 21, false, nil, nil, ""},
		{"MC", 2.02, false, nil, []string{"EUR"}, ""},
		{"VA", 0.44, false, nil, []string{"EUR"}, ""},
	}
	names := map[string]country.Names{
		"AR": {De: "Argentinien", En: "Argentina"}, "AT": {De: "Österreich", En: "Austria"}, "AU": {De: "Australien", En: "Australia"}, //nolint:misspell // Australien is the German name of Australia.
		"CA": {De: "Kanada", En: "Canada"}, "DZ": {De: "Algerien", En: "Algeria"}, "DE": {De: "Deutschland", En: "Germany"}, "KN": {De: "St. Kitts und Nevis", En: "Saint Kitts and Nevis"},
		"KZ": {De: "Kasachstan", En: "Kazakhstan"}, "LI": {De: "Liechtenstein", En: "Liechtenstein"}, "RU": {De: "Russland", En: "Russia"},
		"US": {De: "Vereinigte Staaten", En: "United States"}, "VA": {De: "Vatikanstadt", En: "Vatican City"},
	}
	var src sources
	var ds country.Dataset
	for _, c := range pool {
		src.mledoze = append(src.mledoze, mledozeCountry{Code: c.code, Area: c.area, Landlocked: c.landlocked})
		ds.Countries = append(ds.Countries, country.Country{
			Code: c.code, Name: names[c.code], Borders: c.borders, Currencies: c.currencies, CallingCode: c.callingCode,
		})
	}
	// AR's two driving sides, CA's two elevations of one point and AT's unlabelled point each give no fact.
	countryItems := map[string]string{"AR": "Q414", "AT": "Q40", "AU": "Q408", "CA": "Q16", "DE": "Q183", "KZ": "Q232", "RU": "Q159"}
	point := func(code, prop, qid, de, en, elevation string) content.GeographyRow {
		return content.GeographyRow{
			Code: code, Property: prop, Item: qid, Label: country.Names{De: de, En: en}, Elevation: elevation, Country: countryItems[code],
		}
	}
	src.content.Geography = []content.GeographyRow{
		point("DE", content.PropHighestPoint, "Q3375", "Zugspitze", "Zugspitze", "2962.06"),
		point("DE", content.PropLowestPoint, "Q514001", "Neuendorf-Sachsenbande", "Neuendorf-Sachsenbande", "5.0"),
		point("KZ", content.PropLowestPoint, "Q5484", "Kaspisches Meer", "Caspian Sea", "-28.0"),
		point("RU", content.PropLowestPoint, "Q2", "Tiefsee", "Deep", "-5269.0"),
		point("AU", content.PropDrivingSide, content.LeftHandTraffic, "links", "left", ""),
		point("AR", content.PropDrivingSide, content.LeftHandTraffic, "links", "left", ""),
		point("AR", content.PropDrivingSide, "Q14565199", "rechts", "right", ""),
		point("CA", content.PropHighestPoint, "Q1", "Mount Logan", "Mount Logan", "5956.0"),
		point("CA", content.PropHighestPoint, "Q1", "Mount Logan", "Mount Logan", "5959.0"),
		point("AT", content.PropHighestPoint, "Q4", "", "", "3798.0"),
	}
	items, _, problems := deriveFacts(src, ds)
	if len(problems) > 0 {
		t.Fatalf("problems %q", problems)
	}
	got := map[string]content.Item{}
	for _, it := range items {
		got[it.ID] = it
	}

	tests := []struct {
		name string
		id   string
		want *country.Names // nil: no such fact
	}{
		{"largest country", "fact.RU.area-rank", &country.Names{
			De: "Russland – Fläche: größtes Land der Welt.", En: "Russia – area: the largest country in the world."}},
		{"largest band", "fact.CA.area-rank", &country.Names{
			De: "Kanada – Fläche: eines der 5 größten Länder der Welt.", En: "Canada – area: one of the 5 largest countries in the world."}},
		{"edge gap under 5 %", "fact.AU.area-rank", nil},
		{"smallest band", "fact.LI.area-rank", &country.Names{
			De: "Liechtenstein – Fläche: eines der 10 kleinsten Länder der Welt.", En: "Liechtenstein – area: one of the 10 smallest countries in the world."}},
		{"de and en numbers", "fact.VA.area-vs-germany", &country.Names{
			De: "Vatikanstadt – Fläche: Deutschland ist etwa 810.000-mal so groß.", En: "Vatican City – area: Germany is about 810,000 times its size."}},
		{"one decimal below 10", "fact.KZ.area-vs-germany", &country.Names{
			De: "Kasachstan – Fläche: etwa 7,6-mal so groß wie Deutschland.", En: "Kazakhstan – area: about 7.6 times the size of Germany."}},
		{"zero decimal dropped", "fact.DZ.area-vs-germany", &country.Names{
			De: "Algerien – Fläche: etwa 7-mal so groß wie Deutschland.", En: "Algeria – area: about 7 times the size of Germany."}},
		{"neighbour of Germany", "fact.AT.area-vs-germany", nil},
		{"larger than Germany", "fact.RU.area-vs-germany", &country.Names{
			De: "Russland – Fläche: etwa 48-mal so groß wie Deutschland.", En: "Russia – area: about 48 times the size of Germany."}},
		{"Germany itself", "fact.DE.area-vs-germany", nil},
		{"doubly landlocked", "fact.LI.doubly-landlocked", &country.Names{
			De: "Liechtenstein – doppelter Binnenstaat: Auch alle Nachbarländer haben keinen Zugang zum offenen Meer.",
			En: "Liechtenstein – doubly landlocked: every neighbour is landlocked too."}},
		{"landlocked beside a coastal neighbour", "fact.AT.landlocked", &country.Names{
			De: "Österreich – Binnenstaat: kein Zugang zum offenen Meer.", En: "Austria – landlocked: no access to the open sea."}},
		{"not doubly beside a coastal neighbour", "fact.AT.doubly-landlocked", nil},
		{"currency (1) form", "fact.KN.currency-shared", &country.Names{
			De: "St. Kitts und Nevis – Währung: wird auch in einem weiteren Land verwendet.", En: "Saint Kitts and Nevis – currency: also used in one other country."}},
		{"currency (n) form", "fact.DE.currency-shared", &country.Names{
			De: "Deutschland – Währung: wird auch in 5 weiteren Ländern verwendet.", En: "Germany – currency: also used in 5 other countries."}},
		{"multi-currency holder counted", "fact.US.currency-shared", &country.Names{
			De: "Vereinigte Staaten – Währung: wird auch in 2 weiteren Ländern verwendet.", En: "United States – currency: also used in 2 other countries."}},
		{"two currencies", "fact.AR.currency-shared", nil},
		{"calling code (1) form", "fact.KZ.calling-code-shared", &country.Names{
			De: "Kasachstan – Landesvorwahl: geteilt mit einem weiteren Land.", En: "Kazakhstan – calling code: shared with one other country."}},
		{"calling code (n) form", "fact.US.calling-code-shared", &country.Names{
			De: "Vereinigte Staaten – Landesvorwahl: geteilt mit 3 weiteren Ländern.", En: "United States – calling code: shared with 3 other countries."}},
		{"highest point in whole metres", "fact.DE.highest-point", &country.Names{
			De: "Deutschland – höchster Punkt: Zugspitze, 2.962 m.", En: "Germany – highest point: Zugspitze, 2,962 m."}},
		{"lowest point below sea level", "fact.KZ.lowest-point", &country.Names{
			De: "Kasachstan – tiefster Punkt: Kaspisches Meer, 28 m unter dem Meeresspiegel.", En: "Kazakhstan – lowest point: Caspian Sea, 28 m below sea level."}},
		{"lowest point above sea level", "fact.DE.lowest-point", nil},
		{"undersea lowest point", "fact.RU.lowest-point", nil},
		{"left-hand traffic", "fact.AU.driving-side", &country.Names{
			De: "Australien – Straßenverkehr: Hier fährt man links.", En: "Australia – traffic: drives on the left."}}, //nolint:misspell // Australien is the German name of Australia.
		{"two truthy values", "fact.AR.driving-side", nil},
		{"two elevations", "fact.CA.highest-point", nil},
		{"a point without a label", "fact.AT.highest-point", nil},
	}
	// A point fact cites the point's Wikidata page, a driving-side fact the country's.
	wantURLs := map[string]string{
		"fact.DE.highest-point": "https://www.wikidata.org/wiki/Q3375",
		"fact.AU.driving-side":  "https://www.wikidata.org/wiki/Q408",
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			it, ok := got[tt.id]
			switch {
			case tt.want == nil && ok:
				t.Fatalf("got %+v, want no %s", it.Text, tt.id)
			case tt.want != nil && !ok:
				t.Fatalf("no %s", tt.id)
			case tt.want != nil && it.Text != *tt.want:
				t.Fatalf("got %+v, want %+v", it.Text, *tt.want)
			}
			if url, ok := wantURLs[tt.id]; ok && it.Source.URL != url {
				t.Fatalf("source %q, want %q", it.Source.URL, url)
			}
		})
	}
}
