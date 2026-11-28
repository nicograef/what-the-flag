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
	// maxDerivedLen is the most characters a derived text holds per language.
	maxDerivedLen = 140
)

// areaBands are the area-rank bands, smallest first; band 1 is the largest or smallest country itself.
var areaBands = []int{1, 5, 10}

var mledozeSource = country.Source{Name: "mledoze/countries", URL: "https://github.com/mledoze/countries"}

// deriveFacts renders the catalogue-derived facts. It reads only the dataset and the mledoze areas and
// landlocked flags, so equal inputs give equal facts.
func deriveFacts(src sources, ds country.Dataset) ([]content.Item, []string) {
	var p problems
	mledoze := map[string]mledozeCountry{}
	for _, m := range src.mledoze {
		mledoze[m.Code] = m
	}
	byCode := map[string]country.Country{}
	for _, c := range ds.Countries {
		byCode[c.Code] = c
		if mledoze[c.Code].Area <= 0 {
			p.add("%s: mledoze gives no area", c.Code)
		}
	}
	germany, ok := byCode["DE"]
	if !ok {
		p.add("DE is not in the pool, so no area compares with it")
	}
	if len(p) > 0 {
		return nil, p
	}

	var items []content.Item
	add := func(c country.Country, kind, de, en string, basis map[string]string) {
		items = append(items, content.Item{
			ID:     "fact." + c.Code + "." + kind,
			Text:   country.Names{De: c.Name.De + " – " + de, En: c.Name.En + " – " + en},
			Source: mledozeSource,
			Basis:  basis,
		})
	}
	areaText := func(area float64) string { return strconv.FormatFloat(area, 'f', -1, 64) }
	ranks := areaRanks(ds.Countries, mledoze)
	for _, c := range ds.Countries {
		m := mledoze[c.Code]
		if m.Landlocked {
			add(c, content.KindLandlocked, "Binnenstaat: kein Zugang zum offenen Meer.", "landlocked: no access to the open sea.",
				map[string]string{"landlocked": "true"})
			doubly := len(c.Borders) > 0
			for _, b := range c.Borders {
				doubly = doubly && mledoze[b].Landlocked
			}
			if doubly {
				add(c, content.KindDoublyLandlocked,
					"doppelter Binnenstaat: Auch alle Nachbarländer haben keinen Zugang zum offenen Meer.",
					"doubly landlocked: every neighbour is landlocked too.",
					map[string]string{"landlocked": "true", "landlockedNeighbours": strings.Join(c.Borders, " ")})
			}
		}

		if r, ok := ranks[c.Code]; ok {
			basis := map[string]string{"area": areaText(m.Area), r.order + "Rank": strconv.Itoa(r.rank), "band": strconv.Itoa(r.band)}
			de, en := map[string]string{"largest": "größte", "smallest": "kleinste"}[r.order], r.order
			if r.band == 1 {
				add(c, content.KindAreaRank, "Fläche: "+de+"s Land der Welt.", "area: the "+en+" country in the world.", basis)
			} else {
				add(c, content.KindAreaRank,
					fmt.Sprintf("Fläche: eines der %s %sn Länder der Welt.", content.FormatNumber("de", float64(r.band), 0), de),
					fmt.Sprintf("area: one of the %s %s countries in the world.", content.FormatNumber("en", float64(r.band), 0), en), basis)
			}
		}

		// A neighbour's text names Germany, a learning-card value of it, so the card-value guard would block it.
		if c.Code != germany.Code && !slices.Contains(c.Borders, germany.Code) {
			ratio := m.Area / mledoze[germany.Code].Area
			basis := map[string]string{"area": areaText(m.Area), "germanyArea": areaText(mledoze[germany.Code].Area)}
			switch {
			case ratio >= 2:
				basis["ratio"] = strconv.FormatFloat(ratio, 'f', 4, 64)
				add(c, content.KindAreaVsGermany,
					"Fläche: etwa "+ratioText("de", ratio)+"-mal so groß wie Deutschland.",
					"area: about "+ratioText("en", ratio)+" times the size of Germany.", basis)
			case ratio <= 0.5:
				basis["ratio"] = strconv.FormatFloat(1/ratio, 'f', 4, 64)
				add(c, content.KindAreaVsGermany,
					"Fläche: Deutschland ist etwa "+ratioText("de", 1/ratio)+"-mal so groß.",
					"area: Germany is about "+ratioText("en", 1/ratio)+" times its size.", basis)
			}
		}

		if len(c.Currencies) == 1 {
			cur := c.Currencies[0]
			others := otherHolders(ds.Countries, c.Code, func(o country.Country) bool { return slices.Contains(o.Currencies, cur) })
			if n := len(others); n > 0 {
				de, en := shared(n, "wird auch in einem weiteren Land verwendet.", "wird auch in %s weiteren Ländern verwendet.",
					"also used in one other country.", "also used in %s other countries.")
				add(c, content.KindCurrencyShared, "Währung: "+de, "currency: "+en,
					map[string]string{"currency": cur, "alsoIn": strings.Join(others, " "), "count": strconv.Itoa(n)})
			}
		}

		if c.CallingCode != "" {
			others := otherHolders(ds.Countries, c.Code, func(o country.Country) bool { return o.CallingCode == c.CallingCode })
			if n := len(others); n > 0 {
				de, en := shared(n, "geteilt mit einem weiteren Land.", "geteilt mit %s weiteren Ländern.",
					"shared with one other country.", "shared with %s other countries.")
				add(c, content.KindCallingCodeShared, "Landesvorwahl: "+de, "calling code: "+en,
					map[string]string{"callingCode": c.CallingCode, "sharedWith": strings.Join(others, " "), "count": strconv.Itoa(n)})
			}
		}
	}

	for _, it := range items {
		for _, t := range []struct{ lang, text string }{{"de", it.Text.De}, {"en", it.Text.En}} {
			if n := utf8.RuneCountInString(t.text); n > maxDerivedLen {
				p.add("%s: the %s text has %d characters, over %d", it.ID, t.lang, n, maxDerivedLen)
			}
		}
	}
	slices.SortFunc(items, func(a, b content.Item) int { return strings.Compare(a.ID, b.ID) })
	return items, p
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
