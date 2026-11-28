package content

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"

	"github.com/nicograef/what-the-flag/internal/country"
)

// normalise folds a text for word matching: NFKC, lower case, every non-letter, non-digit as a space, whitespace collapsed.
func normalise(s string) string {
	s = strings.ToLower(norm.NFKC.String(s))
	s = strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.IsMark(r) {
			return r
		}
		return ' '
	}, s)
	return strings.Join(strings.Fields(s), " ")
}

// padded is a normalised text between spaces, so " word " matches whole words only.
type padded string

func pad(text string) padded { return padded(" " + normalise(text) + " ") }

// blank removes every whole-word occurrence of name, a trailing German "s" included.
func (p padded) blank(name string) padded {
	n := normalise(name)
	if n == "" {
		return p
	}
	s := string(p)
	for _, w := range []string{" " + n + " ", " " + n + "s "} {
		// Adjacent occurrences share a space, so one pass may leave the second.
		for strings.Contains(s, w) {
			s = strings.ReplaceAll(s, w, "  ")
		}
	}
	return padded(s)
}

// has reports a whole-word occurrence of label, a trailing German "s" allowed.
func (p padded) has(label string) bool {
	l := normalise(label)
	return l != "" && (strings.Contains(string(p), " "+l+" ") || strings.Contains(string(p), " "+l+"s "))
}

// CardValueGuard returns each learning-card value of the target that a text names: its capital, continents,
// official languages, currencies, calling code and neighbours, by their de and en labels.
// The target's own names are blanked first, so "Dschibuti – …" does not name the capital Dschibuti.
func CardValueGuard(text country.Names, target country.Country, cat *country.Catalogue) []string {
	type label struct {
		what  string
		names country.Names
	}
	labels := []label{{"capital", target.Capital}}
	for _, r := range append([]string{target.Region}, target.OtherRegions...) {
		n, _ := cat.Label(country.LabelRegion, r)
		labels = append(labels, label{"continent", n})
	}
	for _, l := range target.Languages {
		n, _ := cat.Label(country.LabelLanguage, l)
		labels = append(labels, label{"official language", n})
	}
	for _, c := range target.Currencies {
		n, _ := cat.Label(country.LabelCurrency, c)
		labels = append(labels, label{"currency", n})
	}
	names := map[string]country.Names{}
	for _, c := range cat.Pool() {
		names[c.Code] = c.Name
	}
	for _, b := range target.Borders {
		labels = append(labels, label{"neighbour", names[b]})
	}

	callingCode := regexp.MustCompile(regexp.QuoteMeta(target.CallingCode) + `(\D|$)`)
	var hits []string
	for _, t := range []struct{ lang, text string }{{"de", text.De}, {"en", text.En}} {
		p := pad(t.text).blank(target.Name.De).blank(target.Name.En)
		for _, l := range labels {
			for _, n := range []string{l.names.De, l.names.En} {
				if p.has(n) {
					hits = append(hits, fmt.Sprintf("%s names its %s %q", t.lang, l.what, n))
					break
				}
			}
		}
		// Normalising drops the "+", and a bare "1" is in every "1.000"; the card shows the code with its "+".
		if target.CallingCode != "" && callingCode.MatchString(norm.NFKC.String(t.text)) {
			hits = append(hits, fmt.Sprintf("%s names its calling code %q", t.lang, target.CallingCode))
		}
	}
	return hits
}
