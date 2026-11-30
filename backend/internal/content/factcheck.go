package content

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/nicograef/what-the-flag/internal/country"
)

// FactCheck returns why a draft's text does not rest on its refs: it cites none, a ref is not among the country's
// vendored statements, or a number of the text equals no cited value at its shown precision.
func FactCheck(text country.Names, refs []Ref, statements []Statement) []string {
	if len(refs) == 0 {
		return []string{"cites no statement"}
	}
	var values []float64
	var bad []string
	for _, ref := range refs {
		if !slices.ContainsFunc(statements, func(s Statement) bool { return s.Ref == ref }) {
			bad = append(bad, fmt.Sprintf("ref %s %s %s is no vendored statement", ref.Subject, ref.Property, ref.Value))
			continue
		}
		if v, err := strconv.ParseFloat(ref.Value, 64); err == nil {
			values = append(values, v)
		}
	}
	for _, t := range []struct{ lang, text string }{{"de", text.De}, {"en", text.En}} {
		for _, n := range NumbersIn(t.lang, t.text) {
			if !slices.ContainsFunc(values, n.Shows) {
				bad = append(bad, fmt.Sprintf("%s %q equals no cited value", t.lang, n.Text))
			}
		}
	}
	return bad
}
