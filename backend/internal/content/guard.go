package content

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"

	"github.com/nicograef/what-the-flag/internal/country"
)

// normalise folds a text for word matching: NFKD without diacritics, lower case, every non-letter, non-digit as a space,
// whitespace collapsed. So "Sao Tome" matches "São Tomé".
func normalise(s string) string {
	s = strings.ToLower(norm.NFKD.String(s))
	s = strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Mn, r) {
			return -1
		}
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

// callingCodeRe finds a "+"-prefixed code that no digit and no decimal separator before a digit continues,
// so "+1" is in "+1 und" but not in "+12" or "+1,5".
var callingCodeRe = regexp.MustCompile(`\+([0-9]+)(?:$|[^0-9.,]|[.,](?:$|[^0-9]))`)

type cardValueGuard struct {
	cat   *country.Catalogue
	names map[string]country.Names // by pool code
}

func newCardValueGuard(cat *country.Catalogue) *cardValueGuard {
	names := map[string]country.Names{}
	for _, c := range cat.Pool() {
		names[c.Code] = c.Name
	}
	return &cardValueGuard{cat: cat, names: names}
}

// Check matches the de text against de labels only and the en text against en ones, as an English "sum" is no Uzbek
// Sum. The target's own names are blanked first, so "Dschibuti – …" does not name the capital Dschibuti.
func (g *cardValueGuard) Check(text country.Names, target country.Country) []string {
	type label struct {
		what  string
		names country.Names
	}
	labels := make([]label, 0, 2+len(target.OtherRegions)+len(target.Languages)+len(target.Currencies)+len(target.Borders))
	labels = append(labels, label{"capital", target.Capital})
	for _, r := range append([]string{target.Region}, target.OtherRegions...) {
		n, _ := g.cat.Label(country.LabelRegion, r)
		labels = append(labels, label{"continent", n})
	}
	for _, l := range target.Languages {
		n, _ := g.cat.Label(country.LabelLanguage, l)
		labels = append(labels, label{"official language", n})
	}
	for _, c := range target.Currencies {
		n, _ := g.cat.Label(country.LabelCurrency, c)
		labels = append(labels, label{"currency", n})
	}
	for _, b := range target.Borders {
		labels = append(labels, label{"neighbour", g.names[b]})
	}

	var hits []string
	for _, t := range []struct {
		lang, text string
		label      func(country.Names) string
	}{
		{"de", text.De, func(n country.Names) string { return n.De }},
		{"en", text.En, func(n country.Names) string { return n.En }},
	} {
		p := pad(t.text).blank(target.Name.De).blank(target.Name.En)
		for _, l := range labels {
			if n := t.label(l.names); p.has(n) {
				hits = append(hits, fmt.Sprintf("%s names its %s %q", t.lang, l.what, n))
			}
		}
		// Normalising drops the "+", and a bare "1" is in every "1.000"; the card shows the code with its "+".
		for _, m := range callingCodeRe.FindAllStringSubmatch(norm.NFKC.String(t.text), -1) {
			if "+"+m[1] == target.CallingCode {
				hits = append(hits, fmt.Sprintf("%s names its calling code %q", t.lang, target.CallingCode))
				break
			}
		}
	}
	return hits
}

// copyRun is the number of consecutive normalised words a text may not share with its lead.
const copyRun = 8

// CopyGuard returns each text that shares copyRun consecutive normalised words with a lead in its own language,
// so a fact keeps no CC BY-SA sentence of a lead it was drafted from.
func CopyGuard(text country.Names, leads []Lead) []string {
	return copyGuard(text, padLeads(leads))
}

// paddedLead is a lead with its text padded once, as the copy guard checks it against every text of its country.
type paddedLead struct {
	id, lang string
	text     padded
}

func padLeads(leads []Lead) []paddedLead {
	out := make([]paddedLead, len(leads))
	for i, l := range leads {
		out[i] = paddedLead{id: l.ID, lang: l.Lang, text: pad(l.Text)}
	}
	return out
}

func copyGuard(text country.Names, leads []paddedLead) []string {
	var hits []string
	for _, t := range []struct{ lang, text string }{{"de", text.De}, {"en", text.En}} {
		words := strings.Fields(normalise(t.text))
		for _, l := range leads {
			if l.lang != t.lang {
				continue
			}
			for i := 0; i+copyRun <= len(words); i++ {
				if run := strings.Join(words[i:i+copyRun], " "); strings.Contains(string(l.text), " "+run+" ") {
					hits = append(hits, fmt.Sprintf("%s shares %d consecutive words with lead %s: %q", t.lang, copyRun, l.id, run))
					break
				}
			}
		}
	}
	return hits
}
