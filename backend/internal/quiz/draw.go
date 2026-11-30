package quiz

import (
	"slices"

	"github.com/nicograef/what-the-flag/internal/country"
)

// Draw builds one question for c at a run level, or reports false when its options do not fit.
// A positive question's correct option is the target when the true set holds it, else a uniform draw from the
// true set, and three false candidates join it. A NOT question's three wrong options come from the true set;
// its correct option is the target of a value prompt, else a false candidate. The level orders the groups.
func Draw(cat Catalogue, c Case, level int, rnd Rand) (Question, bool) {
	return draw(cat, cat.Pool(), c, level, nil, rnd)
}

// draw is Draw over a pool the caller already holds, since Catalogue.Pool clones it.
// A drawn correct option avoids the codes in avoid; a correct option only avoid holds draws no question.
func draw(cat Catalogue, pool []country.Country, c Case, level int, avoid map[string]bool, rnd Rand) (Question, bool) {
	sets := candidates(cat, pool, c, level)
	if c.Type.Not {
		return drawNot(cat, pool, c, sets, avoid, rnd)
	}
	correct := c.Target
	if !slices.Contains(sets.True, correct) {
		fresh := sets.True
		if len(avoid) > 0 {
			fresh = slices.DeleteFunc(slices.Clone(fresh), func(v string) bool { return avoid[v] })
		}
		if len(fresh) == 0 {
			return Question{}, false
		}
		correct = fresh[rnd.IntN(len(fresh))]
	}
	f := newFitter(cat, pool, c.Type)
	// The true and contested sets are marked, so no false candidate repeats their text or family.
	for _, v := range slices.Concat(sets.True, sets.Contested) {
		f.mark(v)
	}
	f.picked = []string{correct}
	for _, group := range sets.False {
		for _, v := range shuffle(group, rnd) {
			if f.fits(v) {
				f.take(v)
				if len(f.picked) == 4 {
					return f.question(c, rnd), true
				}
			}
		}
	}
	return Question{}, false
}

// drawNot draws a NOT question: three wrong options over the true groups, then the correct option, which must
// not repeat the text or family of any true or contested value.
func drawNot(cat Catalogue, pool []country.Country, c Case, sets optionSets, avoid map[string]bool, rnd Rand) (Question, bool) {
	f := newFitter(cat, pool, c.Type)
	f.picked = []string{""}
	for _, group := range sets.TrueGroups {
		for _, v := range shuffle(group, rnd) {
			if len(f.picked) < 4 && f.fits(v) {
				f.take(v)
			}
		}
	}
	if len(f.picked) < 4 {
		return Question{}, false
	}
	for _, v := range slices.Concat(sets.True, sets.Contested) {
		f.mark(v)
	}
	groups := sets.False
	if c.Type.valuePrompt() {
		groups = [][]string{{c.Target}}
	}
	for _, group := range groups {
		for _, v := range shuffle(group, rnd) {
			if !avoid[v] && f.fits(v) {
				f.picked[0] = v
				return f.question(c, rnd), true
			}
		}
	}
	return Question{}, false
}

// shuffle returns a shuffled copy of codes.
func shuffle(codes []string, rnd Rand) []string {
	codes = slices.Clone(codes)
	rnd.Shuffle(len(codes), func(i, j int) { codes[i], codes[j] = codes[j], codes[i] })
	return codes
}

// fitter collects a question's options, the correct one first, and rejects a candidate that breaks a rule
// between options: no shared text in de or en, no shared family, no look-alike flags.
type fitter struct {
	cat        Catalogue
	pool       []country.Country
	answer     Attr
	kind       country.LabelKind
	lookalikes bool
	texts      []country.Names
	families   map[string]bool
	picked     []string
}

func newFitter(cat Catalogue, pool []country.Country, t QuestionType) *fitter {
	return &fitter{
		cat: cat, pool: pool, answer: t.Answer, kind: t.Answer.LabelKind(),
		lookalikes: flagType(t) && t.Answer.identifiesCountry(), families: map[string]bool{},
	}
}

// mark records v's text and family, so no later candidate repeats them.
func (f *fitter) mark(v string) {
	if l, ok := optionText(f.cat, f.pool, f.answer, v); ok {
		f.texts = append(f.texts, l)
	}
	if fam := f.cat.Family(f.kind, v); f.kind != "" && fam != "" {
		f.families[fam] = true
	}
}

// fits reports whether v has de and en text and clashes with no marked value and no picked option.
func (f *fitter) fits(v string) bool {
	l, ok := optionText(f.cat, f.pool, f.answer, v)
	if !ok || l.De == "" || l.En == "" {
		return false
	}
	if slices.ContainsFunc(f.texts, func(t country.Names) bool { return t.De == l.De || t.En == l.En }) {
		return false
	}
	if f.kind != "" && f.families[f.cat.Family(f.kind, v)] {
		return false
	}
	return !f.lookalikes || !slices.ContainsFunc(f.picked, func(p string) bool {
		o := countryOf(f.pool, p)
		return o != nil && slices.Contains(o.Lookalikes, v)
	})
}

func (f *fitter) take(v string) {
	f.mark(v)
	f.picked = append(f.picked, v)
}

// question shuffles the four picked options into c's question.
func (f *fitter) question(c Case, rnd Rand) Question {
	q := shuffled(c.Type, c.Target, f.picked, rnd)
	q.Prompt = c.Prompt
	return q
}

// shuffled builds the question from options whose first entry is the correct one.
func shuffled(t QuestionType, target string, options []string, rnd Rand) Question {
	order := [4]int{0, 1, 2, 3}
	rnd.Shuffle(4, func(i, j int) { order[i], order[j] = order[j], order[i] })
	q := Question{Type: t, Target: target}
	for i, o := range order {
		q.Options[i] = options[o]
		if o == 0 {
			q.Correct = i
		}
	}
	return q
}
