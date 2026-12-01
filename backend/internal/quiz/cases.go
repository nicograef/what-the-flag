package quiz

import (
	"slices"
	"strings"

	"github.com/nicograef/what-the-flag/internal/country"
)

// Case is one entry of the question space: a type, a target code and, for a PromptStored type, the shown code.
type Case struct {
	Type   QuestionType
	Target string
	Prompt string
}

// Cases enumerates the question space: every type with every pool target and, for a prompt type, every prompt.
func Cases(cat Catalogue) []Case {
	pool := cat.Pool()
	cases := make([]Case, 0, len(Types)*len(pool))
	for _, t := range Types {
		for i := range pool {
			cases = append(cases, targetCases(cat, pool, t, &pool[i])...)
		}
	}
	return cases
}

// targetCases returns the cases of one type and target: one per prompt for a prompt type, else one,
// and none for a target the type would give away.
func targetCases(cat Catalogue, pool []country.Country, t QuestionType, target *country.Country) []Case {
	if !eligible(t, target) || (t.Answer == AttrNeighbour && len(neighbours(pool, target)) < neighboursNeeded(t)) {
		return nil
	}
	switch t.Prompt {
	case AttrRegionalLanguage:
		return promptCases(t, target, target.RegionalLanguages)
	case AttrCallingCode:
		if !t.valuePrompt() && !refers(pool, target.CallingCode) {
			return nil
		}
		return []Case{{Type: t, Target: target.Code, Prompt: target.CallingCode}}
	case AttrRegion:
		return regionCases(pool, t, target)
	case AttrCurrency:
		return currencyCases(cat, pool, t, target)
	case AttrName, AttrFlag, AttrCapital, AttrLanguage, AttrNeighbour:
	}
	if t.Not && t.Answer == AttrLanguage && (distinctFamilies(cat, target.Languages) < 3 || target.OfficialUseOnly) {
		return nil
	}
	return []Case{{Type: t, Target: target.Code}}
}

func promptCases(t QuestionType, target *country.Country, prompts []string) []Case {
	cases := make([]Case, len(prompts))
	for i, p := range prompts {
		cases[i] = Case{Type: t, Target: target.Code, Prompt: p}
	}
	return cases
}

// regionCases returns a continent prompt's cases: one per pool continent the target lies in by no count.
func regionCases(pool []country.Country, t QuestionType, target *country.Country) []Case {
	return promptCases(t, target, slices.DeleteFunc(continents(pool), func(r string) bool {
		return r == target.Region || slices.Contains(target.OtherRegions, r)
	}))
}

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

// currencyCases returns a currency prompt's cases: a positive one shows the target's first currency when the
// target pays with its unit. A NOT case shows the first code of each unit, in sort order, that the target does not
// arguably pay with and that at least three countries of the target's continent pay with.
func currencyCases(cat Catalogue, pool []country.Country, t QuestionType, target *country.Country) []Case {
	if !t.Not {
		if paysWith(cat, target, target.Currencies[0]) {
			return []Case{{Type: t, Target: target.Code, Prompt: target.Currencies[0]}}
		}
		return nil
	}
	var continent []*country.Country
	for i := range pool {
		if pool[i].Region == target.Region {
			continent = append(continent, &pool[i])
		}
	}
	var cases []Case
	for _, code := range unitCodes(cat, pool) {
		if contestsCurrency(cat, target, code) {
			continue
		}
		n := 0
		for _, c := range continent {
			if paysWith(cat, c, code) {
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

// eligible reports whether a type has a case for target: a regional-language prompt needs one of its regional
// languages, a calling-code type needs its calling code, and a name-capital pair skips a target whose name and
// capital share a word.
func eligible(t QuestionType, target *country.Country) bool {
	switch {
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
	return hasWordOf(labelWords(a), b)
}

func labelWords(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool { return r == ' ' || r == '-' })
}

// hasWordOf reports whether label holds one of words.
func hasWordOf(words []string, label string) bool {
	lw := labelWords(label)
	return slices.ContainsFunc(words, func(w string) bool { return slices.Contains(lw, w) })
}
