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
	// PhraseSets holds each pool country's shipped phrase sets as PhraseSetsFor resolves them.
	PhraseSets map[string][]country.PhraseSet
	// Problems are the gate failures; while any remains, nothing but the derived files is written.
	Problems []string
}

// Resolve judges every generated item by its curated judgement and checks the shipped ones.
func Resolve(files Files, cat *country.Catalogue) Resolution {
	r := &resolver{
		cat: cat, pool: map[string]country.Country{}, guard: NewCardValueGuard(cat),
		res: Resolution{Facts: map[string][]country.Fact{}, PhraseSets: map[string][]country.PhraseSet{}},
	}
	for _, c := range cat.Pool() {
		r.pool[c.Code] = c
	}
	r.resolveKind(KindFact, DerivedFactsPath, files.DerivedFacts, files.Facts)
	r.resolveKind(KindPhrases, DerivedPhraseSetsPath, files.DerivedPhraseSets, files.PhraseSets)
	slices.SortFunc(r.res.Items, func(a, b Resolved) int { return strings.Compare(a.ID, b.ID) })
	for code, facts := range r.res.Facts {
		slices.SortFunc(facts, func(a, b country.Fact) int { return strings.Compare(a.ID, b.ID) })
		r.res.Facts[code] = facts
	}
	for _, c := range cat.Pool() {
		if sets := PhraseSetsFor(c, r.sets); len(sets) > 0 {
			r.res.PhraseSets[c.Code] = sets
		}
	}
	return r.res
}

type resolver struct {
	cat   *country.Catalogue
	pool  map[string]country.Country
	guard *CardValueGuard
	// curated is the curated file of the kind being resolved.
	curated string
	// sets holds every shipped phrase set.
	sets []country.PhraseSet
	res  Resolution
}

// resolveKind judges one kind's generated items by the judgements of its curated file.
func (r *resolver) resolveKind(kind, derived string, generated []Item, curated []Judgement) {
	r.curated = CuratedPath(kind)
	items := map[string]Item{}
	for _, it := range generated {
		if _, dup := items[it.ID]; dup {
			r.problem(derived, it.ID, "the id occurs twice")
			continue
		}
		items[it.ID] = it
	}
	judgements := map[string]Judgement{}
	for _, j := range curated {
		if pid, err := ParseID(j.ID); err == nil && pid.Kind != kind {
			r.problem(r.curated, j.ID, "a %s id in the %s file; move it to %s", pid.Kind, kind, CuratedPath(pid.Kind))
			continue
		}
		if _, dup := judgements[j.ID]; dup {
			r.problem(r.curated, j.ID, "the id occurs twice")
			continue
		}
		judgements[j.ID] = j
	}
	for _, id := range slices.Sorted(maps.Keys(items)) {
		j, judged := judgements[id]
		r.judge(derived, items[id], j, judged)
	}
	for _, id := range slices.Sorted(maps.Keys(judgements)) {
		if _, ok := items[id]; !ok {
			r.write(judgements[id])
		}
	}
}

func (r *resolver) problem(file, id, format string, args ...any) {
	r.res.Problems = append(r.res.Problems, fmt.Sprintf("%s: %s: %s", file, id, fmt.Sprintf(format, args...)))
}

// target returns the pool country a fact id names, reporting a malformed id or an unknown code.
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

// phraseSet returns the phrase set a generated item holds.
func (it Item) phraseSet() country.PhraseSet {
	return country.PhraseSet{ID: it.ID, Language: it.Language, Lang: it.Lang, Dir: it.Dir, Words: it.Words, Source: it.Source}
}

// shipping is one item's form as it would ship: a fact's text for its country, or a phrase set.
type shipping struct {
	text    country.Names
	country country.Country
	set     country.PhraseSet
	source  country.Source
}

// check returns why the form could not ship.
func (r *resolver) check(s shipping) []string {
	if s.set.ID != "" {
		return CheckPhraseSet(s.set, r.cat)
	}
	return checkShipped(r.guard, s.text, s.country)
}

func (r *resolver) ship(id string, s shipping) {
	if s.set.ID != "" {
		s.set.Source = s.source
		r.sets = append(r.sets, s.set)
		return
	}
	r.res.Facts[s.country.Code] = append(r.res.Facts[s.country.Code], country.Fact{ID: id, Text: s.text, Source: s.source})
}

func (r *resolver) status(id string, s Status, reasons ...string) {
	r.res.Items = append(r.res.Items, Resolved{ID: id, Status: s, Reasons: reasons})
}

// itemStatus records a generated item's status with the item and why its generated form cannot ship.
func (r *resolver) itemStatus(it Item, invalid []string, s Status, reasons ...string) {
	r.res.Items = append(r.res.Items, Resolved{ID: it.ID, Status: s, Reasons: reasons, Item: &it, Invalid: invalid})
}

// fieldRule names the fields a judgement status needs and those it takes. A fact's body is its text,
// a phrase set's its words; a written phrase set also needs its lang and dir.
func fieldRule(kind string, s Status) (needs, takes []string, ok bool) {
	body := "text"
	if kind == KindPhrases {
		body = "words"
	}
	switch s {
	case StatusAccepted:
		return []string{"hash"}, nil, true
	case StatusRejected:
		return []string{"hash", "reason"}, nil, true
	case StatusEdited:
		return []string{"hash", body, "reason"}, []string{"source"}, true
	case StatusWritten:
		if kind == KindPhrases {
			return []string{"words", "lang", "dir", "source"}, nil, true
		}
		return []string{"text", "source"}, nil, true
	case StatusGenerated, StatusStale, StatusInvalid:
	}
	return nil, nil, false
}

// checkFields reports a judgement that misses a field its status needs, carries one it does not take,
// or has a source that is not an https URL.
func (r *resolver) checkFields(kind string, j Judgement) bool {
	needs, takes, ok := fieldRule(kind, j.Status)
	if !ok {
		r.problem(r.curated, j.ID, "status %q is not accepted, edited, rejected or written", j.Status)
		return false
	}
	set := map[string]bool{
		"hash": j.Hash != "", "text": j.Text != nil, "words": j.Words != nil, "lang": j.Lang != "", "dir": j.Dir != "",
		"source": j.Source != nil, "reason": strings.TrimSpace(j.Reason) != "",
	}
	good := true
	for _, f := range slices.Sorted(maps.Keys(set)) {
		switch {
		case slices.Contains(needs, f) && !set[f]:
			r.problem(r.curated, j.ID, "a %s judgement needs a %s", j.Status, f)
			good = false
		case set[f] && !slices.Contains(needs, f) && !slices.Contains(takes, f):
			r.problem(r.curated, j.ID, "a %s judgement takes no %s", j.Status, f)
			good = false
		}
	}
	if j.Source != nil {
		if u, err := url.Parse(j.Source.URL); err != nil || u.Scheme != "https" || u.Host == "" || strings.TrimSpace(j.Source.Name) == "" {
			r.problem(r.curated, j.ID, "source %+v needs a name and an https URL", *j.Source)
			good = false
		}
	}
	return good
}

// generatedForm returns the form a generated item ships in, false after reporting an id that names no pool country.
func (r *resolver) generatedForm(derived string, it Item) (shipping, bool) {
	if pid, err := ParseID(it.ID); err == nil && pid.Kind == KindPhrases {
		return shipping{set: it.phraseSet(), source: it.Source}, true
	}
	c, err := r.target(derived, it.ID)
	return shipping{text: it.Text, country: c, source: it.Source}, err == nil
}

// edit returns the form an edited judgement ships in, and why it cannot ship.
func (r *resolver) edit(form shipping, it Item, j Judgement) (shipping, []string) {
	if j.Source != nil {
		form.source = *j.Source
	}
	if form.set.ID != "" {
		form.set.Words = j.Words
		return form, r.check(form)
	}
	form.text = *j.Text
	reasons := r.check(form)
	if j.Source == nil {
		// An edit with its own source is checked like a written item; one without keeps to the basis.
		reasons = append(reasons, NumberCheck(*j.Text, it.Basis)...)
	}
	return form, reasons
}

// judge resolves a generated item under its judgement, if it has one.
func (r *resolver) judge(derived string, it Item, j Judgement, judged bool) {
	form, ok := r.generatedForm(derived, it)
	if !ok {
		return
	}
	kind := KindFact
	if form.set.ID != "" {
		kind = KindPhrases
	}
	invalid := r.check(form)
	if !judged {
		if len(invalid) > 0 {
			r.itemStatus(it, invalid, StatusInvalid, invalid...)
		} else {
			r.itemStatus(it, invalid, StatusGenerated)
		}
		return
	}
	if j.Status == StatusWritten {
		r.problem(r.curated, j.ID, "a written id must be one no generator holds; judge the generated item instead")
		r.itemStatus(it, invalid, StatusInvalid, "written over a generated id")
		return
	}
	if !r.checkFields(kind, j) {
		r.itemStatus(it, invalid, StatusInvalid, "the judgement breaks its status rule")
		return
	}
	if h := it.Hash(); j.Hash != h {
		r.problem(r.curated, j.ID, "stale: judged hash %s, item hash %s; re-judge it", j.Hash, h)
		r.itemStatus(it, invalid, StatusStale, "judged hash "+j.Hash+", item hash "+h)
		return
	}
	switch j.Status {
	case StatusAccepted:
		if len(invalid) > 0 {
			r.problem(r.curated, j.ID, "an invalid item cannot be accepted, only edited: %s", strings.Join(invalid, "; "))
			r.itemStatus(it, invalid, StatusInvalid, invalid...)
			return
		}
		r.ship(it.ID, form)
	case StatusEdited:
		edited, reasons := r.edit(form, it, j)
		if len(reasons) > 0 {
			r.problem(r.curated, j.ID, "the edited %s cannot ship: %s", map[string]string{KindFact: "text", KindPhrases: "set"}[kind], strings.Join(reasons, "; "))
			r.itemStatus(it, invalid, StatusInvalid, reasons...)
			return
		}
		r.ship(it.ID, edited)
	case StatusRejected, StatusWritten, StatusGenerated, StatusStale, StatusInvalid:
	}
	r.itemStatus(it, invalid, j.Status)
}

// write resolves a judgement whose id no generated file holds: only a written item may have one.
func (r *resolver) write(j Judgement) {
	if j.Status != StatusWritten {
		r.problem(r.curated, j.ID, "unknown id: no generated file holds it, and it is not written")
		return
	}
	pid, err := ParseID(j.ID)
	if err != nil {
		r.problem(r.curated, j.ID, "%v", err)
		return
	}
	if pid.Kind == KindPhrases {
		r.writePhraseSet(pid, j)
		return
	}
	c, err := r.target(r.curated, j.ID)
	if err != nil {
		return
	}
	switch {
	case slices.Contains(derivedFactKinds, pid.Key):
		r.problem(r.curated, j.ID, "written key %s is a derived kind", pid.Key)
		return
	case pid.Key[0] == 'Q' || pid.Key[0] == 'P':
		r.problem(r.curated, j.ID, "written key %s is a Wikidata anchor; drafts take those", pid.Key)
		return
	}
	if !r.checkFields(KindFact, j) {
		return
	}
	form := shipping{text: *j.Text, country: c, source: *j.Source}
	if reasons := r.check(form); len(reasons) > 0 {
		r.problem(r.curated, j.ID, "the written text cannot ship: %s", strings.Join(reasons, "; "))
		r.status(j.ID, StatusInvalid, reasons...)
		return
	}
	r.ship(j.ID, form)
	r.status(j.ID, StatusWritten)
}

// writePhraseSet resolves a written phrase set, whose language is its id's.
func (r *resolver) writePhraseSet(pid ID, j Judgement) {
	if !r.checkFields(KindPhrases, j) {
		return
	}
	form := shipping{
		set:    country.PhraseSet{ID: j.ID, Language: pid.Lang, Lang: j.Lang, Dir: j.Dir, Words: j.Words, Source: *j.Source},
		source: *j.Source,
	}
	if reasons := r.check(form); len(reasons) > 0 {
		r.problem(r.curated, j.ID, "the written set cannot ship: %s", strings.Join(reasons, "; "))
		r.status(j.ID, StatusInvalid, reasons...)
		return
	}
	r.ship(j.ID, form)
	r.status(j.ID, StatusWritten)
}
