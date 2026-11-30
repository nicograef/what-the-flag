package quiz

import (
	"slices"

	"github.com/nicograef/what-the-flag/internal/country"
)

// minRegion is the region size, target included, from which distractor countries come from the target's region first.
const minRegion = 8

// optionSets splits a case's candidate options by status. True holds the answers that hold the relation;
// Contested holds the answers a player could defend though they do not. False holds every other candidate, in
// ordered groups. TrueGroups, for a NOT case only, orders the true set by the same groups.
type optionSets struct {
	True       []string
	Contested  []string
	False      [][]string
	TrueGroups [][]string
}

// candidates returns c's true, contested and false sets. The false set holds three candidate groups, each in
// pool order: the target's subregion from level 4 or its continent at levels 1 to 3, the rest of the continent,
// which is empty at levels 1 to 3, then the rest of the pool. A continent of fewer than minRegion countries falls
// into the rest. A value candidate belongs to the best group of any country holding it. A neighbour case's sets
// come from neighbourSets.
func candidates(cat Catalogue, pool []country.Country, c Case, level int) optionSets {
	target := countryOf(pool, c.Target)
	if target == nil {
		return optionSets{}
	}
	if c.Type.Answer == AttrNeighbour {
		return neighbourSets(pool, target, c.Type.Not)
	}
	group := distractorGroup(pool, target, level)
	if c.Type.Answer.identifiesCountry() {
		return countrySets(cat, pool, c, target, group)
	}
	return valueSets(cat, pool, c, target, group)
}

// distractorGroup returns the candidate group of a pool country, as candidates describes.
func distractorGroup(pool []country.Country, target *country.Country, level int) func(*country.Country) int {
	continent := regionSize(pool, target.Region) >= minRegion
	return func(o *country.Country) int {
		switch {
		case !continent || o.Region != target.Region:
			return 2
		case level > 3 && o.Subregion != target.Subregion:
			return 1
		}
		return 0
	}
}

// countrySets returns the sets of a case whose answer identifies a country.
func countrySets(cat Catalogue, pool []country.Country, c Case, target *country.Country, group func(*country.Country) int) optionSets {
	var sets optionSets
	sets.True, sets.Contested = promptSets(cat, pool, c, target)
	if flagType(c.Type) {
		sets.Contested = append(sets.Contested, target.Lookalikes...)
	}
	sets.False = make([][]string, 3)
	if c.Type.Not {
		sets.TrueGroups = make([][]string, len(sets.False))
	}
	for i := range pool {
		code := pool[i].Code
		switch g := group(&pool[i]); {
		case slices.Contains(sets.True, code):
			if c.Type.Not {
				sets.TrueGroups[g] = append(sets.TrueGroups[g], code)
			}
		case !slices.Contains(sets.Contested, code):
			sets.False[g] = append(sets.False[g], code)
		}
	}
	return sets
}

// promptSets returns the countries that answer a country case's prompt and those that arguably do.
// A subject or referring prompt names the target, the one true answer; a value prompt's answers hold it.
func promptSets(cat Catalogue, pool []country.Country, c Case, target *country.Country) (trueSet, contested []string) {
	prompt := c.Type.Prompt
	if !c.Type.valuePrompt() {
		prompt = AttrName
	}
	switch prompt {
	case AttrRegionalLanguage:
		for i := range pool {
			if slices.Contains(pool[i].RegionalLanguages, c.Prompt) {
				trueSet = append(trueSet, pool[i].Code)
			} else if holdsLanguage(cat, &pool[i], c.Prompt) {
				contested = append(contested, pool[i].Code)
			}
		}
	case AttrCallingCode:
		// A country without a calling code, or blocking the prompt, could be argued to answer it.
		for i := range pool {
			o := &pool[i]
			switch {
			case o.CallingCode == c.Prompt:
				trueSet = append(trueSet, o.Code)
			case o.CallingCode == "" || slices.Contains(o.BlockedCallingCodes, c.Prompt):
				contested = append(contested, o.Code)
			}
		}
	case AttrCurrency:
		for i := range pool {
			switch o := &pool[i]; {
			case paysWith(cat, o, c.Prompt):
				trueSet = append(trueSet, o.Code)
			case contestsCurrency(cat, o, c.Prompt):
				contested = append(contested, o.Code)
			}
		}
	case AttrRegion:
		// A country counted in a second continent is contested, so a NOT question never offers it as one
		// that lies on the prompt continent.
		for i := range pool {
			o := &pool[i]
			switch {
			case o.Region == c.Prompt && len(o.OtherRegions) == 0:
				trueSet = append(trueSet, o.Code)
			case o.Region == c.Prompt || slices.Contains(o.OtherRegions, c.Prompt):
				contested = append(contested, o.Code)
			}
		}
	case AttrName, AttrFlag, AttrCapital, AttrLanguage, AttrNeighbour:
		trueSet = []string{target.Code}
	}
	return trueSet, contested
}

// valueSets returns the sets of a case whose answer is a value of the target.
func valueSets(cat Catalogue, pool []country.Country, c Case, target *country.Country, group func(*country.Country) int) optionSets {
	answer := c.Type.Answer
	var sets optionSets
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
	sets.Contested = contestedValues(cat, pool, answer, sets.True, direct)
	// index maps each value to its entry in order and groups; a true or contested value maps to -1.
	// trueGroup holds the best group of any country holding each true value.
	index := make(map[string]int, 2*len(pool))
	for _, v := range slices.Concat(sets.True, sets.Contested) {
		index[v] = -1
	}
	trueGroup := map[string]int{}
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

// contestedValues returns, in first-seen order and without the true values, the direct values and every pool
// value in the family of a true or direct value.
func contestedValues(cat Catalogue, pool []country.Country, answer Attr, trueSet, direct []string) []string {
	kind := answer.LabelKind()
	families := map[string]bool{}
	for _, v := range slices.Concat(trueSet, direct) {
		if f := cat.Family(kind, v); f != "" {
			families[f] = true
		}
	}
	seen := map[string]bool{}
	for _, v := range trueSet {
		seen[v] = true
	}
	var contested []string
	contest := func(v string) {
		if !seen[v] {
			seen[v] = true
			contested = append(contested, v)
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
	return contested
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
		sets.TrueGroups = make([][]string, len(sets.False))
	}
	for i := range pool {
		o := &pool[i]
		switch g := group(o); {
		case slices.Contains(sets.True, o.Code):
			if not {
				sets.TrueGroups[g] = append(sets.TrueGroups[g], o.Code)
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
