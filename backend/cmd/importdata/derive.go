package main

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/nicograef/what-the-flag/internal/content"
	"github.com/nicograef/what-the-flag/internal/country"
)

const (
	// areaEdgeGap is the least lead the last country of an area band needs over the first one outside it.
	areaEdgeGap = 1.05
	// landFloor is the lowest elevation in metres a lowest point on land can have; the Dead Sea shore lies near −440 m.
	landFloor = -500.0
)

// areaBands are the area-rank bands, smallest first; band 1 is the largest or smallest country itself.
var areaBands = []int{1, 5, 10}

var mledozeSource = country.Source{Name: "mledoze/countries", URL: "https://github.com/mledoze/countries"}

// deriveFacts renders the catalogue-derived facts. It reads only the dataset, the mledoze areas and
// landlocked flags and the vendored Wikidata geography, so equal inputs give equal facts.
// It returns the warn lines of the geography values it skips, and the problems that fail the derive stage.
func deriveFacts(src sources, ds country.Dataset) ([]content.Item, []string, []string) {
	mledoze, p := mledozeAreas(src, ds)
	if len(p) > 0 {
		return nil, nil, p
	}

	items, warnings := deriveGeography(src.content.Geography, ds.Countries)
	ranks := areaRanks(ds.Countries, mledoze)
	for _, c := range ds.Countries {
		m := mledoze[c.Code]
		if m.Landlocked {
			items = append(items, landlockedFacts(c, mledoze)...)
		}
		if r, ok := ranks[c.Code]; ok {
			items = append(items, areaRankFact(c, m, r))
		}
		// A neighbour's text names Germany, a learning-card value of it, so the card-value guard would block it.
		if c.Code != "DE" && !slices.Contains(c.Borders, "DE") {
			items = append(items, areaVsGermanyFacts(c, m, mledoze["DE"])...)
		}
		items = append(items, sharedFacts(c, ds.Countries)...)
	}

	for _, it := range items {
		for _, t := range []struct{ lang, text string }{{"de", it.Text.De}, {"en", it.Text.En}} {
			if n := utf8.RuneCountInString(t.text); n > content.MaxTextLen {
				p.add("%s: the %s text has %d characters, over %d", it.ID, t.lang, n, content.MaxTextLen)
			}
		}
	}
	slices.SortFunc(items, func(a, b content.Item) int { return strings.Compare(a.ID, b.ID) })
	return items, warnings, p
}

// mledozeAreas indexes mledoze by code and reports a pool country without an area, or a pool without Germany.
func mledozeAreas(src sources, ds country.Dataset) (map[string]mledozeCountry, problems) {
	var p problems
	mledoze := map[string]mledozeCountry{}
	for _, m := range src.mledoze {
		mledoze[m.Code] = m
	}
	hasGermany := false
	for _, c := range ds.Countries {
		hasGermany = hasGermany || c.Code == "DE"
		if mledoze[c.Code].Area <= 0 {
			p.add("%s: mledoze gives no area", c.Code)
		}
	}
	if !hasGermany {
		p.add("DE is not in the pool, so no area compares with it")
	}
	return mledoze, p
}

func areaText(area float64) string { return strconv.FormatFloat(area, 'f', -1, 64) }

// landlockedFacts renders a landlocked country's landlocked fact and, when every neighbour is landlocked too,
// its doubly-landlocked fact.
func landlockedFacts(c country.Country, mledoze map[string]mledozeCountry) []content.Item {
	items := []content.Item{newFact(c, content.KindLandlocked, "Binnenstaat: kein Zugang zum offenen Meer.",
		"landlocked: no access to the open sea.", mledozeSource, map[string]string{"landlocked": "true"})}
	doubly := len(c.Borders) > 0
	for _, b := range c.Borders {
		doubly = doubly && mledoze[b].Landlocked
	}
	if doubly {
		items = append(items, newFact(c, content.KindDoublyLandlocked,
			"doppelter Binnenstaat: Auch alle Nachbarländer haben keinen Zugang zum offenen Meer.",
			"doubly landlocked: every neighbour is landlocked too.", mledozeSource,
			map[string]string{"landlocked": "true", "landlockedNeighbours": strings.Join(c.Borders, " ")}))
	}
	return items
}

// areaRankFact renders a country's place among the largest or smallest countries.
func areaRankFact(c country.Country, m mledozeCountry, r areaRank) content.Item {
	basis := map[string]string{"area": areaText(m.Area), r.order + "Rank": strconv.Itoa(r.rank), "band": strconv.Itoa(r.band)}
	de, en := map[string]string{"largest": "größte", "smallest": "kleinste"}[r.order], r.order
	if r.band == 1 {
		return newFact(c, content.KindAreaRank, "Fläche: "+de+"s Land der Welt.", "area: the "+en+" country in the world.", mledozeSource, basis)
	}
	return newFact(c, content.KindAreaRank,
		fmt.Sprintf("Fläche: eines der %s %sn Länder der Welt.", content.FormatNumber("de", float64(r.band), 0), de),
		fmt.Sprintf("area: one of the %s %s countries in the world.", content.FormatNumber("en", float64(r.band), 0), en),
		mledozeSource, basis)
}

// areaVsGermanyFacts compares a country's area with Germany's when one is at least twice the other.
func areaVsGermanyFacts(c country.Country, m, germany mledozeCountry) []content.Item {
	ratio := m.Area / germany.Area
	basis := map[string]string{"area": areaText(m.Area), "germanyArea": areaText(germany.Area)}
	switch {
	case ratio >= 2:
		basis["ratio"] = strconv.FormatFloat(ratio, 'f', 4, 64)
		return []content.Item{newFact(c, content.KindAreaVsGermany,
			"Fläche: etwa "+ratioText("de", ratio)+"-mal so groß wie Deutschland.",
			"area: about "+ratioText("en", ratio)+" times the size of Germany.", mledozeSource, basis)}
	case ratio <= 0.5:
		basis["ratio"] = strconv.FormatFloat(1/ratio, 'f', 4, 64)
		return []content.Item{newFact(c, content.KindAreaVsGermany,
			"Fläche: Deutschland ist etwa "+ratioText("de", 1/ratio)+"-mal so groß.",
			"area: Germany is about "+ratioText("en", 1/ratio)+" times its size.", mledozeSource, basis)}
	}
	return nil
}

// sharedFacts renders the facts of a sole currency and a calling code that other pool countries share.
func sharedFacts(c country.Country, countries []country.Country) []content.Item {
	var items []content.Item
	if len(c.Currencies) == 1 {
		cur := c.Currencies[0]
		others := otherHolders(countries, c.Code, func(o country.Country) bool { return slices.Contains(o.Currencies, cur) })
		if n := len(others); n > 0 {
			de, en := shared(n, "wird auch in einem weiteren Land verwendet.", "wird auch in %s weiteren Ländern verwendet.",
				"also used in one other country.", "also used in %s other countries.")
			items = append(items, newFact(c, content.KindCurrencyShared, "Währung: "+de, "currency: "+en, mledozeSource,
				map[string]string{"currency": cur, "alsoIn": strings.Join(others, " "), "count": strconv.Itoa(n)}))
		}
	}
	if c.CallingCode != "" {
		others := otherHolders(countries, c.Code, func(o country.Country) bool { return o.CallingCode == c.CallingCode })
		if n := len(others); n > 0 {
			de, en := shared(n, "geteilt mit einem weiteren Land.", "geteilt mit %s weiteren Ländern.",
				"shared with one other country.", "shared with %s other countries.")
			items = append(items, newFact(c, content.KindCallingCodeShared, "Landesvorwahl: "+de, "calling code: "+en, mledozeSource,
				map[string]string{"callingCode": c.CallingCode, "sharedWith": strings.Join(others, " "), "count": strconv.Itoa(n)}))
		}
	}
	return items
}

// newFact returns a derived fact whose text opens with the country's name before a dash.
func newFact(c country.Country, kind, de, en string, source country.Source, basis map[string]string) content.Item {
	return content.Item{
		ID:     "fact." + c.Code + "." + kind,
		Text:   country.Names{De: c.Name.De + " – " + de, En: c.Name.En + " – " + en},
		Source: source,
		Basis:  basis,
	}
}

// wikidataSource cites an item's Wikidata page.
func wikidataSource(qid string) country.Source {
	return country.Source{Name: "Wikidata", URL: "https://www.wikidata.org/wiki/" + qid}
}

// deriveGeography renders the highest-point, lowest-point and driving-side facts of the pool countries.
// It skips a property with several values or a point with several elevations, a lowest point below landFloor,
// which lies under the sea, and a point without a de or en label, and returns one warn line per kind of skip.
func deriveGeography(rows []content.GeographyRow, countries []country.Country) (items []content.Item, warnings []string) {
	var skips geographySkips
	byKey := map[[2]string][]content.GeographyRow{}
	for _, r := range rows {
		k := [2]string{r.Code, r.Property}
		byKey[k] = append(byKey[k], r)
	}
	for _, c := range countries {
		for _, prop := range []string{content.PropHighestPoint, content.PropLowestPoint, content.PropDrivingSide} {
			if it, ok := skips.fact(c, prop, byKey[[2]string{c.Code, prop}]); ok {
				items = append(items, it)
			}
		}
	}
	return items, skips.lines()
}

// geographySkips collects the geography values deriveGeography skips, by kind of skip.
type geographySkips struct {
	several, undersea, unlabelled []string
}

// fact renders a country's fact from its rows of one geography property, or records why it gives none.
func (s *geographySkips) fact(c country.Country, prop string, rs []content.GeographyRow) (content.Item, bool) {
	if len(rs) == 0 {
		return content.Item{}, false
	}
	if len(rs) > 1 {
		what := c.Code + " " + prop
		if !slices.ContainsFunc(rs, func(r content.GeographyRow) bool { return r.Item != rs[0].Item }) {
			what += " elevation"
		}
		s.several = append(s.several, what)
		return content.Item{}, false
	}
	r := rs[0]
	if prop == content.PropDrivingSide {
		if r.Item != content.LeftHandTraffic {
			return content.Item{}, false
		}
		return newFact(c, content.KindDrivingSide, "Straßenverkehr: Hier fährt man links.",
			"traffic: drives on the left.", wikidataSource(r.Country), map[string]string{"drivingSide": r.Item}), true
	}
	if r.Elevation == "" {
		return content.Item{}, false
	}
	elevation, err := strconv.ParseFloat(r.Elevation, 64)
	if err != nil {
		panic(err) // content.ReadGeography parsed it
	}
	// Elevations show as whole metres, so a lowest point needs one whole metre below sea level.
	metres := math.Round(elevation)
	if prop == content.PropLowestPoint && metres >= 0 {
		return content.Item{}, false
	}
	if prop == content.PropLowestPoint && elevation < landFloor {
		s.undersea = append(s.undersea, c.Code+" "+prop+" "+r.Item+" ("+r.Elevation+" m)")
		return content.Item{}, false
	}
	if r.Label.De == "" || r.Label.En == "" {
		s.unlabelled = append(s.unlabelled, c.Code+" "+prop+" "+r.Item)
		return content.Item{}, false
	}
	basis := map[string]string{"point": r.Item, "elevation": r.Elevation}
	if prop == content.PropHighestPoint {
		return newFact(c, content.KindHighestPoint,
			"höchster Punkt: "+r.Label.De+", "+content.FormatNumber("de", metres, 0)+" m.",
			"highest point: "+r.Label.En+", "+content.FormatNumber("en", metres, 0)+" m.", wikidataSource(r.Item), basis), true
	}
	basis["belowSeaLevel"] = strconv.FormatFloat(-elevation, 'f', -1, 64)
	return newFact(c, content.KindLowestPoint,
		"tiefster Punkt: "+r.Label.De+", "+content.FormatNumber("de", -metres, 0)+" m unter dem Meeresspiegel.",
		"lowest point: "+r.Label.En+", "+content.FormatNumber("en", -metres, 0)+" m below sea level.", wikidataSource(r.Item), basis), true
}

// lines returns one warn line per kind of skip.
func (s *geographySkips) lines() []string {
	var lines []string
	if len(s.several) > 0 {
		lines = append(lines, fmt.Sprintf("%d Wikidata geography values have several rows and give no fact: %s",
			len(s.several), strings.Join(s.several, ", ")))
	}
	if len(s.undersea) > 0 {
		lines = append(lines, fmt.Sprintf("%d Wikidata lowest points lie below the %v m floor of dry land and give no fact: %s",
			len(s.undersea), landFloor, strings.Join(s.undersea, ", ")))
	}
	if len(s.unlabelled) > 0 {
		lines = append(lines, fmt.Sprintf("%d Wikidata points lack a de or en label and give no fact: %s",
			len(s.unlabelled), strings.Join(s.unlabelled, ", ")))
	}
	return lines
}

// areaRank places a country in an area band: the 1, 5 or 10 largest or smallest of the pool.
type areaRank struct {
	order string // "largest" or "smallest"
	rank  int
	band  int
}

// areaRanks returns the area band of each country in one. A country takes the smallest band it is in
// whose last country leads the first one outside it by areaEdgeGap; ties in area rank by code.
func areaRanks(countries []country.Country, mledoze map[string]mledozeCountry) map[string]areaRank {
	largest := make([]string, len(countries))
	for i, c := range countries {
		largest[i] = c.Code
	}
	area := func(code string) float64 { return mledoze[code].Area }
	slices.SortFunc(largest, func(a, b string) int { return cmp.Or(cmp.Compare(area(b), area(a)), cmp.Compare(a, b)) })
	smallest := slices.Clone(largest)
	slices.SortFunc(smallest, func(a, b string) int { return cmp.Or(cmp.Compare(area(a), area(b)), cmp.Compare(a, b)) })

	ranks := map[string]areaRank{}
	for _, list := range []struct {
		order string
		codes []string
	}{{"largest", largest}, {"smallest", smallest}} {
		for i, code := range list.codes {
			if _, ranked := ranks[code]; ranked {
				continue
			}
			for _, band := range areaBands {
				if i >= band || band >= len(list.codes) {
					continue
				}
				in, out := area(list.codes[band-1]), area(list.codes[band])
				if max(in, out) >= areaEdgeGap*min(in, out) {
					ranks[code] = areaRank{order: list.order, rank: i + 1, band: band}
					break
				}
			}
		}
	}
	return ranks
}

// ratioText renders an area ratio of at least 1: one decimal below 10, dropped when it is 0, else two significant digits.
func ratioText(lang string, r float64) string {
	if d := math.Round(r*10) / 10; d < 10 {
		if d == math.Trunc(d) {
			return content.FormatNumber(lang, d, 0)
		}
		return content.FormatNumber(lang, d, 1)
	}
	unit := math.Pow(10, math.Floor(math.Log10(r))-1)
	return content.FormatNumber(lang, math.Round(r/unit)*unit, 0)
}

// otherHolders returns the codes of the countries other than code that hold a value, in pool order.
func otherHolders(countries []country.Country, code string, holds func(country.Country) bool) []string {
	var others []string
	for _, o := range countries {
		if o.Code != code && holds(o) {
			others = append(others, o.Code)
		}
	}
	return others
}

// shared picks a count template's (1) or (n) form, as the frontend's message functions do.
func shared(n int, deOne, deMany, enOne, enMany string) (string, string) {
	if n == 1 {
		return deOne, enOne
	}
	return fmt.Sprintf(deMany, content.FormatNumber("de", float64(n), 0)), fmt.Sprintf(enMany, content.FormatNumber("en", float64(n), 0))
}
