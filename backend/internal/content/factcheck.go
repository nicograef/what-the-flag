package content

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"

	"github.com/nicograef/what-the-flag/internal/country"
)

// dateRe reads the year of a Wikidata date value, such as 1988-12-09 or +1988-12-09T00:00:00Z.
var dateRe = regexp.MustCompile(`^\+?(\d{4})-\d{2}-\d{2}`)

// FactCheck returns why a draft's text does not rest on its refs: it cites none, a ref is not among the country's
// vendored statements, or a number of the text equals no cited value at its shown precision and no cited date's year.
func FactCheck(text country.Names, refs []Ref, statements []Statement) []string {
	if len(refs) == 0 {
		return []string{"cites no statement"}
	}
	var values, years []float64
	var bad []string
	for _, ref := range refs {
		if !slices.ContainsFunc(statements, func(s Statement) bool { return s.Ref == ref }) {
			bad = append(bad, fmt.Sprintf("ref %s %s %s is no vendored statement", ref.Subject, ref.Property, ref.Value))
			continue
		}
		if m := dateRe.FindStringSubmatch(ref.Value); m != nil {
			y, _ := strconv.ParseFloat(m[1], 64)
			years = append(years, y)
		} else if v, err := strconv.ParseFloat(ref.Value, 64); err == nil {
			values = append(values, v)
		}
	}
	for _, t := range []struct{ lang, text string }{{"de", text.De}, {"en", text.En}} {
		for _, n := range NumbersIn(t.lang, t.text) {
			if !slices.ContainsFunc(values, n.Shows) && !slices.Contains(years, n.Value) {
				bad = append(bad, fmt.Sprintf("%s %q equals no cited value", t.lang, n.Text))
			}
		}
	}
	return bad
}
