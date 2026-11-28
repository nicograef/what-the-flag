package quiz

import (
	"slices"
	"strings"

	"github.com/nicograef/what-the-flag/internal/country"
)

// minRegion is the region size, target included, from which distractor countries come from the target's region first.
const minRegion = 8

// Case is one entry of the question space: a type, a target code and, for a PromptStored type, the shown code.
type Case struct {
	Type   QuestionType
	Target string
	Prompt string
}

// optionSets splits a case's candidate options by status. True holds the answers that hold the relation;
// Contested holds the answers a player could defend though they do not. False holds every other candidate, in
// ordered groups. TrueGroups, for a NOT case only, orders the true set by the same groups and, within a group
// of countries, by fame tier, the most famous first.
type optionSets struct {
	True       []string
	Contested  []string
	False      [][]string
	TrueGroups [][]string
}

// Cases enumerates the question space: every type with every pool target and, for a prompt type, every prompt.
func Cases(cat Catalogue) []Case {
	pool := cat.Pool()
	var cases []Case
	for _, t := range Types {
		for i := range pool {
			cases = append(cases, targetCases(cat, pool, t, &pool[i])...)
		}
	}
	return cases
}

// targetCases returns the cases of one type and target: one per prompt for a prompt type, else one,
// and none for a target the type would give away or that lies beyond its fame cap.
func targetCases(cat Catalogue, pool []country.Country, t QuestionType, target *country.Country) []Case {
	if !eligible(t, target) {
		return nil
	}
	switch t.Prompt {
	case AttrRegionalLanguage:
		cases := make([]Case, len(target.RegionalLanguages))
		for i, l := range target.RegionalLanguages {
			cases[i] = Case{Type: t, Target: target.Code, Prompt: l}
		}
		return cases
	case AttrCallingCode:
		if !t.valuePrompt() && !refers(pool, target.CallingCode) {
			return nil
		}
		if t.Answer == AttrNeighbour && len(neighbours(pool, target)) < neighboursNeeded(t) {
			return nil
		}
		return []Case{{Type: t, Target: target.Code, Prompt: target.CallingCode}}
	case AttrRegion:
		// A continent NOT asks about every continent the target lies in by no count.
		var cases []Case
		for _, r := range continents(pool) {
			if r != target.Region && !slices.Contains(target.OtherRegions, r) {
				cases = append(cases, Case{Type: t, Target: target.Code, Prompt: r})
			}
		}
		return cases
	case AttrCurrency:
		return currencyCases(cat, pool, t, target)
	case AttrName, AttrFlag, AttrCapital, AttrLanguage, AttrNeighbour:
	}
	if t.Answer == AttrNeighbour && len(neighbours(pool, target)) < neighboursNeeded(t) {
		return nil
	}
	if t.Not && t.Answer == AttrLanguage && (distinctFamilies(cat, target.Languages) < 3 || slices.Contains(languagesInOfficialUse, target.Code)) {
		return nil
	}
	return []Case{{Type: t, Target: target.Code}}
}

// languagesInOfficialUse holds the countries whose listed languages are only in official use, so a language NOT
// question about them is arguable: Montenegro's constitution, Art. 13, makes Montenegrin its one official language
// (https://www.constituteproject.org/constitution/Montenegro_2013).
var languagesInOfficialUse = []string{"ME"}

// distinctFamilies counts the language families among langs; a language without a family is its own.
func distinctFamilies(cat Catalogue, langs []string) int {
	n, seen := 0, map[string]bool{}
	for _, l := range langs {
		if f := cat.Family(country.LabelLanguage, l); f == "" || !seen[f] {
			seen[f] = f != ""
			n++
		}
	}
	return n
}

// currencyCases returns a currency prompt's cases. A positive case shows the target's first currency when the
// target pays with its unit. A NOT case shows the first code of each unit, in sort order, that the target does not
// arguably pay with and that at least three countries of the target's continent pay with.
func currencyCases(cat Catalogue, pool []country.Country, t QuestionType, target *country.Country) []Case {
	if !t.Not {
		if paysWith(cat, target, target.Currencies[0]) {
			return []Case{{Type: t, Target: target.Code, Prompt: target.Currencies[0]}}
		}
		return nil
	}
	var cases []Case
	for _, code := range unitCodes(cat, pool) {
		if contestsCurrency(cat, target, code) {
			continue
		}
		n := 0
		for i := range pool {
			if pool[i].Region == target.Region && paysWith(cat, &pool[i], code) {
				n++
			}
		}
		if n >= 3 {
			cases = append(cases, Case{Type: t, Target: target.Code, Prompt: code})
		}
	}
	return cases
}

// unitCodes returns the first currency code, in sort order, of each distinct unit label the pool uses.
func unitCodes(cat Catalogue, pool []country.Country) []string {
	var codes []string
	for i := range pool {
		codes = append(codes, pool[i].Currencies...)
	}
	slices.Sort(codes)
	var out []string
	var seen []country.Names
	for _, code := range slices.Compact(codes) {
		if l, ok := cat.Label(country.LabelCurrency, code); ok && !slices.Contains(seen, l) {
			seen = append(seen, l)
			out = append(out, code)
		}
	}
	return out
}

// paysWith reports whether every currency of c carries the unit label of code, in de and en.
func paysWith(cat Catalogue, c *country.Country, code string) bool {
	unit, _ := cat.Label(country.LabelCurrency, code)
	return len(c.Currencies) > 0 && !slices.ContainsFunc(c.Currencies, func(own string) bool {
		l, _ := cat.Label(country.LabelCurrency, own)
		return l != unit
	})
}

// contestsCurrency reports whether c holds a currency with the unit label or in the family of code.
func contestsCurrency(cat Catalogue, c *country.Country, code string) bool {
	unit, _ := cat.Label(country.LabelCurrency, code)
	family := cat.Family(country.LabelCurrency, code)
	return slices.ContainsFunc(c.Currencies, func(own string) bool {
		l, _ := cat.Label(country.LabelCurrency, own)
		return l == unit || (family != "" && cat.Family(country.LabelCurrency, own) == family)
	})
}

// refers reports whether a calling code names one country: exactly one pool country holds it and none blocks it.
// So +1, +7, +39, +377, +381, +386 and +972 never refer.
func refers(pool []country.Country, code string) bool {
	holders := 0
	for i := range pool {
		if slices.Contains(pool[i].BlockedCallingCodes, code) {
			return false
		}
		if pool[i].CallingCode == code {
			holders++
		}
	}
	return holders == 1
}

// neighboursNeeded is the number of true neighbours a neighbour case needs: one, or three for a NOT case.
func neighboursNeeded(t QuestionType) int {
	if t.Not {
		return 3
	}
	return 1
}

// neighbours returns the target's true neighbours: its borders but those sharing a name word with it,
// such as Congo for DR Congo.
func neighbours(pool []country.Country, target *country.Country) []string {
	return slices.DeleteFunc(slices.Clone(target.Borders), func(code string) bool {
		return sharesNameWord(target, countryOf(pool, code))
	})
}

// eligible reports whether a type has a case for target: the target lies within the type's fame cap,
// a regional-language prompt needs one of its regional languages, a calling-code type needs its calling code,
// and a name-capital pair skips a target whose name and capital share a word.
func eligible(t QuestionType, target *country.Country) bool {
	switch {
	case target.Fame > t.FameCap:
		return false
	case t.Prompt == AttrRegionalLanguage:
		return len(target.RegionalLanguages) > 0
	case t.Prompt == AttrCallingCode || t.Answer == AttrCallingCode:
		return target.CallingCode != ""
	case t.Answer == AttrNeighbour:
		return len(target.Borders) >= neighboursNeeded(t)
	case t.Prompt == AttrCurrency:
		return len(target.Currencies) > 0
	case t.Not && t.Answer == AttrLanguage:
		return len(target.Languages) >= 3
	case (t.Prompt == AttrName && t.Answer == AttrCapital) || (t.Prompt == AttrCapital && t.Answer == AttrName):
		return !giveaway(target)
	}
	return true
}

// giveaway reports whether a country's name and primary capital share a word in de or en,
// as Guatemala and Guatemala-Stadt do.
func giveaway(c *country.Country) bool {
	return sharesWord(c.Name.De, c.Capital.De) || sharesWord(c.Name.En, c.Capital.En)
}

// sharesNameWord reports whether two countries' names share a word in de or en, as Sudan and South Sudan do.
func sharesNameWord(a, b *country.Country) bool {
	return sharesWord(a.Name.De, b.Name.De) || sharesWord(a.Name.En, b.Name.En)
}

// sharesWord reports whether two labels share a word, words split at spaces and hyphens.
func sharesWord(a, b string) bool {
	words := func(s string) []string {
		return strings.FieldsFunc(s, func(r rune) bool { return r == ' ' || r == '-' })
	}
	bw := words(b)
	return slices.ContainsFunc(words(a), func(w string) bool { return slices.Contains(bw, w) })
}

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

// candidates returns c's true, contested and false sets. The false set holds three candidate groups, each in
// pool order: at levels 1 to 3 the target's continent within the level's fame ceiling, the rest of the continent,
// then the rest of the pool; from level 4 the target's subregion, the rest of the continent, then the rest.
// A continent of fewer than minRegion countries falls into the rest. A value candidate belongs to the best group
// of any country holding it.
func candidates(cat Catalogue, pool []country.Country, c Case, level int) optionSets {
	target := countryOf(pool, c.Target)
	if target == nil {
		return optionSets{}
	}
	continent := regionSize(pool, target.Region) >= minRegion
	group := func(o *country.Country) int {
		switch {
		case !continent || o.Region != target.Region:
			return 2
		case level <= 3 && o.Fame <= fameCeiling(level), level > 3 && o.Subregion == target.Subregion:
			return 0
		}
		return 1
	}
	answer := c.Type.Answer
	var sets optionSets
	if answer == AttrNeighbour {
		return neighbourSets(pool, target, c.Type.Not)
	}
	if answer.identifiesCountry() {
		// A subject or referring prompt names the target, the one true answer; a value prompt's answers hold it.
		prompt := c.Type.Prompt
		if !c.Type.valuePrompt() {
			prompt = AttrName
		}
		switch prompt {
		case AttrRegionalLanguage:
			for i := range pool {
				if slices.Contains(pool[i].RegionalLanguages, c.Prompt) {
					sets.True = append(sets.True, pool[i].Code)
				} else if holdsLanguage(cat, &pool[i], c.Prompt) {
					sets.Contested = append(sets.Contested, pool[i].Code)
				}
			}
		case AttrCallingCode:
			// A country without a calling code, or blocking the prompt, could be argued to answer it.
			for i := range pool {
				o := &pool[i]
				switch {
				case o.CallingCode == c.Prompt:
					sets.True = append(sets.True, o.Code)
				case o.CallingCode == "" || slices.Contains(o.BlockedCallingCodes, c.Prompt):
					sets.Contested = append(sets.Contested, o.Code)
				}
			}
		case AttrCurrency:
			for i := range pool {
				switch o := &pool[i]; {
				case paysWith(cat, o, c.Prompt):
					sets.True = append(sets.True, o.Code)
				case contestsCurrency(cat, o, c.Prompt):
					sets.Contested = append(sets.Contested, o.Code)
				}
			}
		case AttrRegion:
			// A country counted in a second continent is contested, so a NOT question never offers it as one
			// that lies on the prompt continent.
			for i := range pool {
				o := &pool[i]
				switch {
				case o.Region == c.Prompt && len(o.OtherRegions) == 0:
					sets.True = append(sets.True, o.Code)
				case o.Region == c.Prompt || slices.Contains(o.OtherRegions, c.Prompt):
					sets.Contested = append(sets.Contested, o.Code)
				}
			}
		case AttrName, AttrFlag, AttrCapital, AttrLanguage, AttrNeighbour:
			sets.True = []string{target.Code}
		}
		if flagType(c.Type) {
			sets.Contested = append(sets.Contested, target.Lookalikes...)
		}
		sets.False = make([][]string, 3)
		if c.Type.Not {
			sets.TrueGroups = make([][]string, 3*len(sets.False))
		}
		for i := range pool {
			code := pool[i].Code
			switch g := group(&pool[i]); {
			case slices.Contains(sets.True, code):
				if c.Type.Not {
					r := 3*g + pool[i].Fame - 1
					sets.TrueGroups[r] = append(sets.TrueGroups[r], code)
				}
			case !slices.Contains(sets.Contested, code):
				sets.False[g] = append(sets.False[g], code)
			}
		}
		return sets
	}

	sets.True = slices.Clone(values(target, answer))
	var direct []string
	switch answer {
	case AttrRegion:
		direct = slices.Clone(target.OtherRegions)
	case AttrLanguage:
		direct = slices.Concat(target.RegionalLanguages, target.BlockedLanguages)
	case AttrName, AttrFlag, AttrCapital, AttrCurrency, AttrRegionalLanguage, AttrCallingCode, AttrNeighbour:
	}
	if c.Type.Prompt == AttrFlag {
		for _, code := range target.Lookalikes {
			direct = append(direct, values(countryOf(pool, code), answer)...)
		}
	}
	kind := answer.LabelKind()
	families := map[string]bool{}
	for _, v := range slices.Concat(sets.True, direct) {
		if f := cat.Family(kind, v); f != "" {
			families[f] = true
		}
	}
	// index maps each value to its entry in order and groups; a true or contested value maps to -1.
	// trueGroup holds the best group of any country holding each true value.
	index := make(map[string]int, 2*len(pool))
	trueGroup := map[string]int{}
	for _, v := range sets.True {
		index[v] = -1
	}
	contest := func(v string) {
		if _, ok := index[v]; !ok {
			index[v] = -1
			sets.Contested = append(sets.Contested, v)
		}
	}
	for _, v := range direct {
		contest(v)
	}
	if len(families) > 0 {
		for i := range pool {
			for _, list := range valueLists(&pool[i], answer) {
				for _, v := range list {
					if families[cat.Family(kind, v)] {
						contest(v)
					}
				}
			}
		}
	}
	// order and groups hold the false values in pool order and the best group of any country holding each.
	order := make([]string, 0, 2*len(pool))
	groups := make([]int, 0, 2*len(pool))
	for i := range pool {
		g := group(&pool[i])
		for _, v := range values(&pool[i], answer) {
			switch k, ok := index[v]; {
			case slices.Contains(sets.True, v):
				if best, seen := trueGroup[v]; !seen || g < best {
					trueGroup[v] = g
				}
			case !ok:
				index[v] = len(order)
				order = append(order, v)
				groups = append(groups, g)
			case k >= 0 && g < groups[k]:
				groups[k] = g
			}
		}
	}
	sets.False = make([][]string, 3)
	for k, v := range order {
		sets.False[groups[k]] = append(sets.False[groups[k]], v)
	}
	if c.Type.Not {
		sets.TrueGroups = make([][]string, len(sets.False))
		for _, v := range sets.True {
			sets.TrueGroups[trueGroup[v]] = append(sets.TrueGroups[trueGroup[v]], v)
		}
	}
	return sets
}

// neighbourSets returns a neighbour case's sets. True holds the target's true neighbours; contested holds its
// blocked borders, itself and every country sharing a name word with it. The false groups hold, at every level,
// the two-hop neighbours, the rest of the subregion, the rest of the continent and the rest of the pool; a
// continent of fewer than minRegion countries falls into the rest.
func neighbourSets(pool []country.Country, target *country.Country, not bool) optionSets {
	sets := optionSets{True: neighbours(pool, target), Contested: slices.Clone(target.BlockedBorders)}
	twoHop := map[string]bool{}
	for _, code := range target.Borders {
		for _, far := range countryOf(pool, code).Borders {
			twoHop[far] = true
		}
	}
	continent := regionSize(pool, target.Region) >= minRegion
	group := func(o *country.Country) int {
		switch {
		case twoHop[o.Code] && !slices.Contains(target.Borders, o.Code):
			return 0
		case continent && o.Subregion == target.Subregion:
			return 1
		case continent && o.Region == target.Region:
			return 2
		}
		return 3
	}
	sets.False = make([][]string, 4)
	if not {
		sets.TrueGroups = make([][]string, 3*len(sets.False))
	}
	for i := range pool {
		o := &pool[i]
		switch g := group(o); {
		case slices.Contains(sets.True, o.Code):
			if not {
				r := 3*g + o.Fame - 1
				sets.TrueGroups[r] = append(sets.TrueGroups[r], o.Code)
			}
		case o.Code == target.Code || sharesNameWord(target, o):
			if !slices.Contains(sets.Contested, o.Code) {
				sets.Contested = append(sets.Contested, o.Code)
			}
		case !slices.Contains(sets.Contested, o.Code):
			sets.False[g] = append(sets.False[g], o.Code)
		}
	}
	return sets
}

// holdsLanguage reports whether any of c's language lists holds lang or a language of its family.
func holdsLanguage(cat Catalogue, c *country.Country, lang string) bool {
	family := cat.Family(country.LabelLanguage, lang)
	match := func(l string) bool {
		return l == lang || (family != "" && cat.Family(country.LabelLanguage, l) == family)
	}
	return slices.ContainsFunc(c.Languages, match) || slices.ContainsFunc(c.RegionalLanguages, match) || slices.ContainsFunc(c.BlockedLanguages, match)
}

// flagType reports whether a type shows a flag as its prompt or its options.
func flagType(t QuestionType) bool { return t.Prompt == AttrFlag || t.Answer == AttrFlag }

// valueLists returns c's lists that hold codes of an answer attribute's kind, whatever their status.
func valueLists(c *country.Country, a Attr) [][]string {
	switch a {
	case AttrRegion:
		return [][]string{{c.Region}, c.OtherRegions}
	case AttrLanguage:
		return [][]string{c.Languages, c.RegionalLanguages, c.BlockedLanguages}
	case AttrCurrency:
		return [][]string{c.Currencies}
	case AttrName, AttrFlag, AttrCapital, AttrRegionalLanguage, AttrCallingCode, AttrNeighbour:
	}
	return nil
}

// optionText is what an option displays: a country's answer text or an attribute label.
func optionText(cat Catalogue, pool []country.Country, a Attr, option string) (country.Names, bool) {
	if a.countryOption() {
		c := countryOf(pool, option)
		if c == nil {
			return country.Names{}, false
		}
		return answerText(c, a), true
	}
	return cat.Label(a.LabelKind(), option)
}

// countryOf returns the pool country with code, or nil.
func countryOf(pool []country.Country, code string) *country.Country {
	for i := range pool {
		if pool[i].Code == code {
			return &pool[i]
		}
	}
	return nil
}

// continents returns the pool's continents, sorted.
func continents(pool []country.Country) []string {
	var out []string
	for i := range pool {
		if !slices.Contains(out, pool[i].Region) {
			out = append(out, pool[i].Region)
		}
	}
	slices.Sort(out)
	return out
}

func regionSize(pool []country.Country, region string) int {
	n := 0
	for i := range pool {
		if pool[i].Region == region {
			n++
		}
	}
	return n
}
