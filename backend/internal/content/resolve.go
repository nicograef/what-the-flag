package content

import (
	"fmt"
	"maps"
	"net/url"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/nicograef/what-the-flag/internal/country"
)

// maxTextLen is the most characters a shipped text holds per language.
const maxTextLen = 140

// Resolved is one item's or written judgement's status, with the reasons an invalid or stale one has.
type Resolved struct {
	ID      string
	Status  Status
	Reasons []string
	// Item is the generated item, nil for a written judgement.
	Item *Item
	// Invalid holds why the generated text cannot ship, so only an edit ships it.
	Invalid []string
}

// Resolution is the judged state of every content item.
type Resolution struct {
	Items []Resolved // sorted by id
	// Facts holds each pool country's shipped facts, sorted by id.
	Facts map[string][]country.Fact
	// Problems are the gate failures; while any remains, nothing but the derived files is written.
	Problems []string
}

// Resolve judges every generated item by its curated judgement and checks the shipped ones.
func Resolve(files Files, cat *country.Catalogue) Resolution {
	r := &resolver{pool: map[string]country.Country{}, guard: NewCardValueGuard(cat), res: Resolution{Facts: map[string][]country.Fact{}}}
	for _, c := range cat.Pool() {
		r.pool[c.Code] = c
	}
	items := map[string]Item{}
	for _, it := range files.DerivedFacts {
		if _, dup := items[it.ID]; dup {
			r.problem(DerivedFactsPath, it.ID, "the id occurs twice")
			continue
		}
		items[it.ID] = it
	}
	judgements := map[string]Judgement{}
	for _, j := range files.Facts {
		if _, dup := judgements[j.ID]; dup {
			r.problem(CuratedFactsPath, j.ID, "the id occurs twice")
			continue
		}
		judgements[j.ID] = j
	}
	for _, id := range slices.Sorted(maps.Keys(items)) {
		j, judged := judgements[id]
		r.judge(items[id], j, judged)
	}
	for _, id := range slices.Sorted(maps.Keys(judgements)) {
		if _, ok := items[id]; !ok {
			r.write(judgements[id])
		}
	}
	slices.SortFunc(r.res.Items, func(a, b Resolved) int { return strings.Compare(a.ID, b.ID) })
	for code, facts := range r.res.Facts {
		slices.SortFunc(facts, func(a, b country.Fact) int { return strings.Compare(a.ID, b.ID) })
		r.res.Facts[code] = facts
	}
	return r.res
}

type resolver struct {
	pool  map[string]country.Country
	guard *CardValueGuard
	res   Resolution
}

func (r *resolver) problem(file, id, format string, args ...any) {
	r.res.Problems = append(r.res.Problems, fmt.Sprintf("%s: %s: %s", file, id, fmt.Sprintf(format, args...)))
}

// target returns the pool country an id names, reporting a malformed id or an unknown code.
func (r *resolver) target(file, id string) (country.Country, error) {
	pid, err := ParseID(id)
	if err != nil {
		r.problem(file, id, "%v", err)
		return country.Country{}, err
	}
	c, ok := r.pool[pid.Code]
	if !ok {
		err := fmt.Errorf("unknown pool code %s", pid.Code)
		r.problem(file, id, "%v", err)
		return country.Country{}, err
	}
	return c, nil
}

func (r *resolver) checkShipped(text country.Names, c country.Country) []string {
	return checkShipped(r.guard, text, c)
}

// checkShipped returns why a text could not ship for its country: a missing language, its length, the card-value guard.
func checkShipped(guard *CardValueGuard, text country.Names, c country.Country) []string {
	var reasons []string
	for _, t := range []struct{ lang, text string }{{"de", text.De}, {"en", text.En}} {
		switch n := utf8.RuneCountInString(t.text); {
		case strings.TrimSpace(t.text) == "":
			reasons = append(reasons, "no "+t.lang+" text")
		case n > maxTextLen:
			reasons = append(reasons, fmt.Sprintf("%s text has %d characters, over %d", t.lang, n, maxTextLen))
		}
	}
	return append(reasons, guard.Check(text, c)...)
}

func (r *resolver) ship(c country.Country, id string, text country.Names, source country.Source) {
	r.res.Facts[c.Code] = append(r.res.Facts[c.Code], country.Fact{ID: id, Text: text, Source: source})
}

func (r *resolver) status(id string, s Status, reasons ...string) {
	r.res.Items = append(r.res.Items, Resolved{ID: id, Status: s, Reasons: reasons})
}

// itemStatus records a generated item's status with the item and why its generated text cannot ship.
func (r *resolver) itemStatus(it Item, invalid []string, s Status, reasons ...string) {
	r.res.Items = append(r.res.Items, Resolved{ID: it.ID, Status: s, Reasons: reasons, Item: &it, Invalid: invalid})
}

// fieldRule names the fields a judgement status needs and those it takes.
var fieldRule = map[Status]struct{ needs, takes []string }{
	StatusAccepted: {needs: []string{"hash"}},
	StatusRejected: {needs: []string{"hash", "reason"}},
	StatusEdited:   {needs: []string{"hash", "text", "reason"}, takes: []string{"source"}},
	StatusWritten:  {needs: []string{"text", "source"}},
}

// checkFields reports a judgement that misses a field its status needs, carries one it does not take,
// or has a source that is not an https URL.
func (r *resolver) checkFields(j Judgement) bool {
	rule, ok := fieldRule[j.Status]
	if !ok {
		r.problem(CuratedFactsPath, j.ID, "status %q is not accepted, edited, rejected or written", j.Status)
		return false
	}
	set := map[string]bool{"hash": j.Hash != "", "text": j.Text != nil, "source": j.Source != nil, "reason": strings.TrimSpace(j.Reason) != ""}
	good := true
	for _, f := range slices.Sorted(maps.Keys(set)) {
		switch {
		case slices.Contains(rule.needs, f) && !set[f]:
			r.problem(CuratedFactsPath, j.ID, "a %s judgement needs a %s", j.Status, f)
			good = false
		case set[f] && !slices.Contains(rule.needs, f) && !slices.Contains(rule.takes, f):
			r.problem(CuratedFactsPath, j.ID, "a %s judgement takes no %s", j.Status, f)
			good = false
		}
	}
	if j.Source != nil {
		if u, err := url.Parse(j.Source.URL); err != nil || u.Scheme != "https" || u.Host == "" || strings.TrimSpace(j.Source.Name) == "" {
			r.problem(CuratedFactsPath, j.ID, "source %+v needs a name and an https URL", *j.Source)
			good = false
		}
	}
	return good
}

// judge resolves a generated item under its judgement, if it has one.
func (r *resolver) judge(it Item, j Judgement, judged bool) {
	c, err := r.target(DerivedFactsPath, it.ID)
	if err != nil {
		return
	}
	invalid := r.checkShipped(it.Text, c)
	if !judged {
		if len(invalid) > 0 {
			r.itemStatus(it, invalid, StatusInvalid, invalid...)
		} else {
			r.itemStatus(it, invalid, StatusGenerated)
		}
		return
	}
	if j.Status == StatusWritten {
		r.problem(CuratedFactsPath, j.ID, "a written id must be one no generator holds; judge the generated item instead")
		r.itemStatus(it, invalid, StatusInvalid, "written over a generated id")
		return
	}
	if !r.checkFields(j) {
		r.itemStatus(it, invalid, StatusInvalid, "the judgement breaks its status rule")
		return
	}
	if h := it.Hash(); j.Hash != h {
		r.problem(CuratedFactsPath, j.ID, "stale: judged hash %s, item hash %s; re-judge it", j.Hash, h)
		r.itemStatus(it, invalid, StatusStale, "judged hash "+j.Hash+", item hash "+h)
		return
	}
	switch j.Status {
	case StatusAccepted:
		if len(invalid) > 0 {
			r.problem(CuratedFactsPath, j.ID, "an invalid item cannot be accepted, only edited: %s", strings.Join(invalid, "; "))
			r.itemStatus(it, invalid, StatusInvalid, invalid...)
			return
		}
		r.ship(c, it.ID, it.Text, it.Source)
	case StatusEdited:
		source := it.Source
		reasons := r.checkShipped(*j.Text, c)
		if j.Source != nil {
			source = *j.Source
		} else {
			// An edit with its own source is checked like a written item; one without keeps to the basis.
			reasons = append(reasons, NumberCheck(*j.Text, it.Basis)...)
		}
		if len(reasons) > 0 {
			r.problem(CuratedFactsPath, j.ID, "the edited text cannot ship: %s", strings.Join(reasons, "; "))
			r.itemStatus(it, invalid, StatusInvalid, reasons...)
			return
		}
		r.ship(c, it.ID, *j.Text, source)
	case StatusRejected, StatusWritten, StatusGenerated, StatusStale, StatusInvalid:
	}
	r.itemStatus(it, invalid, j.Status)
}

// write resolves a judgement whose id no generated file holds: only a written item may have one.
func (r *resolver) write(j Judgement) {
	if j.Status != StatusWritten {
		r.problem(CuratedFactsPath, j.ID, "unknown id: no generated file holds it, and it is not written")
		return
	}
	c, err := r.target(CuratedFactsPath, j.ID)
	if err != nil {
		return
	}
	pid, _ := ParseID(j.ID)
	switch {
	case slices.Contains(derivedFactKinds, pid.Key):
		r.problem(CuratedFactsPath, j.ID, "written key %s is a derived kind", pid.Key)
		return
	case pid.Key[0] == 'Q' || pid.Key[0] == 'P':
		r.problem(CuratedFactsPath, j.ID, "written key %s is a Wikidata anchor; drafts take those", pid.Key)
		return
	}
	if !r.checkFields(j) {
		return
	}
	if reasons := r.checkShipped(*j.Text, c); len(reasons) > 0 {
		r.problem(CuratedFactsPath, j.ID, "the written text cannot ship: %s", strings.Join(reasons, "; "))
		r.status(j.ID, StatusInvalid, reasons...)
		return
	}
	r.ship(c, j.ID, *j.Text, *j.Source)
	r.status(j.ID, StatusWritten)
}
