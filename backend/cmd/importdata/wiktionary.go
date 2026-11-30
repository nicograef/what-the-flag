package main

import (
	"bytes"
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
	"golang.org/x/text/unicode/norm"

	"github.com/nicograef/what-the-flag/internal/content"
	"github.com/nicograef/what-the-flag/internal/country"
)

// phraseEntry pins a vendored Wiktionary entry: the word key its translations give and the gloss of the table that holds them.
type phraseEntry struct {
	entry, key, gloss string
}

// phraseEntries lists the five entries in card order. A gloss Wiktionary renames fails the derive stage.
var phraseEntries = []phraseEntry{
	{"hello", country.WordHello, "greeting"},
	{"thank-you", country.WordThanks, "an expression of gratitude"},
	{"goodbye", country.WordBye, "farewell"},
	{"yes", country.WordYes, "word used to indicate agreement or acceptance"},
	{"no", country.WordNo, "used to show disagreement or negation"},
}

const wiktionarySourceName = "Wiktionary"

// wiktionaryPage is one vendored entry: its manifest row and its rendered translations section.
type wiktionaryPage struct {
	entry, revision, url string
	html                 []byte
}

// phraseTerm is one listed translation: its rendered word, its script class, its rendered transliteration and the
// number of the table row (<li>) that lists it.
type phraseTerm struct {
	word, script, tr string
	row              int
}

// phraseTables holds the pinned tables' terms, keyed by Wiktionary language code, then by word key, in table order.
type phraseTables map[string]map[string][]phraseTerm

// extractPhrases reads the table with the pinned gloss from each page, keyed by entry. A page without exactly one
// such table fails, so a layout change upstream stops the derive stage.
func extractPhrases(pages map[string][]byte) (phraseTables, error) {
	tables := phraseTables{}
	for _, entry := range slices.Sorted(maps.Keys(pages)) {
		i := slices.IndexFunc(phraseEntries, func(e phraseEntry) bool { return e.entry == entry })
		if i < 0 {
			return nil, fmt.Errorf("wiktionary %s: no pinned entry", entry)
		}
		pin := phraseEntries[i]
		doc, err := html.Parse(bytes.NewReader(pages[entry]))
		if err != nil {
			return nil, fmt.Errorf("wiktionary %s: %w", entry, err)
		}
		var found []*html.Node
		for n := range doc.Descendants() {
			if n.DataAtom == atom.Table && hasClass(n, "translations") && attr(n, "data-gloss") == pin.gloss {
				found = append(found, n)
			}
		}
		if len(found) != 1 {
			return nil, fmt.Errorf("wiktionary %s: %d translation tables with the gloss %q, want 1; the page or its pinned gloss changed",
				entry, len(found), pin.gloss)
		}
		readTerms(found[0], pin.key, tables)
	}
	return tables, nil
}

// readTerms adds every term of a table under key. A transliteration belongs to the term before it in the same row,
// and to that term's variants before it, which a slash joins, such as 謝謝 / 谢谢. A term marked for checking is skipped.
func readTerms(table *html.Node, key string, tables phraseTables) {
	r := termReader{key: key, tables: tables}
	r.walk(table)
}

// termRef is the code and index of a term in a phraseTables.
type termRef struct {
	code string
	i    int
}

// termReader walks one translation table.
type termReader struct {
	key    string
	tables phraseTables
	// last holds each term a transliteration would belong to.
	last    []termRef
	variant bool
	row     int
}

func (r *termReader) walk(n *html.Node) {
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		switch {
		case c.Type != html.ElementNode:
		case hasClass(c, "ttbc"):
			r.last = nil
		case c.DataAtom == atom.Li || c.DataAtom == atom.Dd:
			if c.DataAtom == atom.Li {
				r.row++
			}
			r.last = nil
			r.walk(c)
			r.last = nil
		case c.DataAtom == atom.Span && hasClass(c, "tr"):
			r.addTransliteration(text(c))
		case c.DataAtom == atom.Span && hasClass(c, "Zsym") && strings.Contains(text(c), "/"):
			r.variant = len(r.last) > 0
		case c.DataAtom == atom.Span && attr(c, "lang") != "":
			r.addTerm(c)
		default:
			r.walk(c)
		}
	}
}

// addTransliteration gives tr to each term it belongs to that has none yet.
func (r *termReader) addTransliteration(tr string) {
	for _, ref := range r.last {
		if t := &r.tables[ref.code][r.key][ref.i]; t.tr == "" {
			t.tr = tr
		}
	}
	r.last = nil
}

// addTerm adds a term span's word, joining it to the terms before it when a slash made it their variant.
func (r *termReader) addTerm(c *html.Node) {
	code := attr(c, "lang")
	if r.tables[code] == nil {
		r.tables[code] = map[string][]phraseTerm{}
	}
	script, _, _ := strings.Cut(attr(c, "class"), " ")
	r.tables[code][r.key] = append(r.tables[code][r.key], phraseTerm{word: termWord(c), script: script, row: r.row})
	ref := termRef{code, len(r.tables[code][r.key]) - 1}
	if r.variant {
		r.last = append(r.last, ref)
	} else {
		r.last = []termRef{ref}
	}
	r.variant = false
}

func attr(n *html.Node, name string) string {
	for _, a := range n.Attr {
		if a.Key == name {
			return a.Val
		}
	}
	return ""
}

func hasClass(n *html.Node, class string) bool {
	return slices.Contains(strings.Fields(attr(n, "class")), class)
}

// termWord returns a term's entry title where it differs from the rendered form only in combining marks, such as the
// stress in приве́т or the vowel marks of Arabic; else the rendered form, such as an inflected захваљујем whose title
// is the infinitive. The title is the everyday spelling; the marks are dictionary aids.
func termWord(span *html.Node) string {
	shown := text(span)
	var links []*html.Node
	for d := range span.Descendants() {
		if d.DataAtom == atom.A {
			links = append(links, d)
		}
	}
	if len(links) != 1 {
		return shown
	}
	if title := norm.NFC.String(attr(links[0], "title")); title != "" && withoutMarks(title) == withoutMarks(shown) {
		return title
	}
	return shown
}

// withoutMarks decomposes s and drops its combining marks.
func withoutMarks(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Mn, r) {
			return -1
		}
		return r
	}, norm.NFD.String(s))
}

// text returns a node's text content with its whitespace collapsed.
func text(n *html.Node) string {
	var b strings.Builder
	for d := range n.Descendants() {
		if d.Type == html.TextNode {
			b.WriteString(d.Data)
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

// wiktionaryCode returns the code and script Wiktionary lists a catalogue language under.
func wiktionaryCode(codes map[string]content.WiktionaryCode, lang string) content.WiktionaryCode {
	if wc, ok := codes[lang]; ok {
		return wc
	}
	return content.WiktionaryCode{Code: lang}
}

// phraseWords returns the first listed term per word key, in card order, of a Wiktionary code in its script, if it names one.
// A Cyrillic term without a transliteration takes the Latin term its row lists at the same position, as Serbo-Croatian
// lists both alphabets.
func phraseWords(tables phraseTables, wc content.WiktionaryCode) []country.Word {
	var words []country.Word
	for _, e := range phraseEntries {
		terms := tables[wc.Code][e.key]
		for i, t := range terms {
			if !inScript(t.script, wc.Script) {
				continue
			}
			if t.tr == "" && wc.Script == "Cyrl" {
				t.tr = pairedLatin(terms, i)
			}
			words = append(words, country.Word{Key: e.key, Word: t.word, Transliteration: t.tr})
			break
		}
	}
	return words
}

// inScript reports whether a term's script class is the wanted script, if any. Hani, which Simplified and Traditional
// Chinese share, counts as either.
func inScript(script, want string) bool {
	return want == "" || script == want || script == "Hani" && (want == "Hans" || want == "Hant")
}

// pairedLatin returns the Latin term at term i's position among its row's terms in its script, empty when the row
// lists a different number of Latin terms.
func pairedLatin(terms []phraseTerm, i int) string {
	var same, latin []string
	pos := 0
	for j, t := range terms {
		switch {
		case t.row != terms[i].row:
		case t.script == terms[i].script:
			if j == i {
				pos = len(same)
			}
			same = append(same, t.word)
		case t.script == "Latn":
			latin = append(latin, t.word)
		}
	}
	if len(same) != len(latin) {
		return ""
	}
	return latin[pos]
}

// checkWiktionaryCodes reports a wiktionaryCodes entry that maps a code to itself, or to a code and script no table
// holds, as problems, and the languages without a table row as one warn line.
func checkWiktionaryCodes(codes map[string]content.WiktionaryCode, tables phraseTables, languages []string) (warnings, problems []string) {
	for _, lang := range slices.Sorted(maps.Keys(codes)) {
		wc := codes[lang]
		switch {
		case wc.Code == lang:
			problems = append(problems, fmt.Sprintf("%s: wiktionaryCodes maps %s to itself; drop the entry", content.CuratedPhraseSetsPath, lang))
		case len(phraseWords(tables, wc)) == 0:
			target := wc.Code
			if wc.Script != "" {
				target += " in " + wc.Script
			}
			problems = append(problems, fmt.Sprintf("%s: wiktionaryCodes maps %s to %s, which no Wiktionary table holds",
				content.CuratedPhraseSetsPath, lang, target))
		}
	}
	var missing []string
	for _, lang := range languages {
		if len(phraseWords(tables, wiktionaryCode(codes, lang))) == 0 {
			missing = append(missing, lang)
		}
	}
	if len(missing) > 0 {
		warnings = append(warnings, fmt.Sprintf("%d languages have no Wiktionary row: %s", len(missing), strings.Join(missing, " ")))
	}
	return warnings, problems
}

// derivePhraseSets renders one phrase set per language with at least one word. Its dir follows the mapped script, else the
// language's likely script; a script without metadata is a problem.
func derivePhraseSets(src sources, tables phraseTables, languages []string) ([]content.Item, []string) {
	var p problems
	basis := map[string]string{}
	var hello string
	for _, page := range src.wiktionary {
		basis[page.entry] = page.revision
		if page.entry == phraseEntries[0].entry {
			hello = page.url
		}
	}
	var items []content.Item
	for _, lang := range languages {
		wc := wiktionaryCode(src.content.WiktionaryCodes, lang)
		words := phraseWords(tables, wc)
		if len(words) == 0 {
			continue
		}
		script := wc.Script
		if script == "" {
			script = src.likelyScripts[lang]
		}
		if script == "" {
			base, _, _ := strings.Cut(lang, "-")
			script = src.likelyScripts[base]
		}
		dir, ok := src.scriptDirs[script]
		if !ok {
			p.add("phrases.%s: script %q has no CLDR script metadata", lang, script)
			continue
		}
		items = append(items, content.Item{
			ID: content.KindPhrases + "." + lang, Language: lang, Lang: lang, Dir: dir, Words: words,
			Source: country.Source{Name: wiktionarySourceName, URL: hello}, Basis: maps.Clone(basis),
		})
	}
	return items, p
}

// phraseLanguages returns the pool's official and regional languages, sorted.
func phraseLanguages(ds country.Dataset) []string {
	set := map[string]bool{}
	for _, c := range ds.Countries {
		for _, l := range content.PhraseLanguages(c) {
			set[l] = true
		}
	}
	return slices.Sorted(maps.Keys(set))
}
