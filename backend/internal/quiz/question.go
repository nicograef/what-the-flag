// Package quiz is the domain core: question generation, name rules, the run state machine
// and the service over its ports. It imports neither HTTP nor database code.
package quiz

import "github.com/nicograef/what-the-flag/internal/country"

// Attr is one attribute a question prompts with or asks for.
type Attr string

// The attributes a question can show or ask for.
const (
	AttrName     Attr = "name"
	AttrFlag     Attr = "flag"
	AttrCapital  Attr = "capital"
	AttrRegion   Attr = "region"
	AttrLanguage Attr = "language"
	AttrCurrency Attr = "currency"
	// AttrRegionalLanguage prompts with one of the target's regional languages.
	AttrRegionalLanguage Attr = "regional_language"
	// AttrCallingCode is a country's ITU country code, such as +49.
	AttrCallingCode Attr = "calling_code"
	// AttrNeighbour answers with a country sharing a land border with the target, shown by its name.
	AttrNeighbour Attr = "neighbour"
)

// identifiesCountry reports whether an answer of this attribute is a country, not an attribute code.
func (a Attr) identifiesCountry() bool {
	return a == AttrName || a == AttrFlag || a == AttrCapital
}

// countryOption reports whether an option of this answer attribute is a country code: the target itself
// or, for a neighbour, another country.
func (a Attr) countryOption() bool { return a.identifiesCountry() || a == AttrNeighbour }

// QuestionType pairs a prompt attribute with an answer attribute under a polarity; Tier 1 is the easiest.
// A NOT type asks for the one option that does not hold the relation.
type QuestionType struct {
	Prompt, Answer Attr
	Not            bool
	Tier           int
}

// ID is the type's wire name, such as flag_capital, or region_not_name for a NOT type.
func (t QuestionType) ID() string {
	if t.Not {
		return string(t.Prompt) + "_not_" + string(t.Answer)
	}
	return string(t.Prompt) + "_" + string(t.Answer)
}

// valuePrompt reports whether the type shows a value whose answer is a country, such as a calling code
// whose holder it asks for.
func (t QuestionType) valuePrompt() bool {
	return !t.Prompt.identifiesCountry() && t.Answer == AttrName
}

// PromptStored reports whether a question of the type stores the code its prompt shows:
// true for every prompt attribute but name, flag and capital, which show the target itself.
func (t QuestionType) PromptStored() bool { return !t.Prompt.identifiesCountry() }

// maxTier is the hardest type tier.
const maxTier = 10

// rank is how hard a subject is to know, from 1; a type's tier starts at the higher rank of its two attributes.
var rank = map[Attr]int{
	AttrName: 1, AttrFlag: 1, AttrRegion: 1,
	AttrCapital:          2,
	AttrNeighbour:        3,
	AttrLanguage:         4,
	AttrCurrency:         5,
	AttrCallingCode:      7,
	AttrRegionalLanguage: 8,
}

// newType returns the type with its tier: the higher subject rank, plus 2 for a referring prompt, whose prompt and
// answer are both not the name, plus 1 for NOT.
func newType(prompt, answer Attr, not bool) QuestionType {
	tier := max(rank[prompt], rank[answer])
	if prompt != AttrName && answer != AttrName {
		tier += 2
	}
	if not {
		tier++
	}
	return QuestionType{Prompt: prompt, Answer: answer, Not: not, Tier: tier}
}

// Types holds every question type, easiest first; the tiers run from 1 to maxTier.
var Types = []QuestionType{
	newType(AttrFlag, AttrName, false),
	newType(AttrName, AttrFlag, false),
	newType(AttrName, AttrRegion, false),
	newType(AttrName, AttrCapital, false),
	newType(AttrCapital, AttrName, false),
	newType(AttrRegion, AttrName, true),
	newType(AttrName, AttrNeighbour, false),
	newType(AttrFlag, AttrRegion, false),
	newType(AttrName, AttrLanguage, false),
	newType(AttrName, AttrNeighbour, true),
	newType(AttrCapital, AttrRegion, false),
	newType(AttrFlag, AttrCapital, false),
	newType(AttrCapital, AttrFlag, false),
	newType(AttrName, AttrCurrency, false),
	newType(AttrCurrency, AttrName, false),
	newType(AttrName, AttrLanguage, true),
	newType(AttrCapital, AttrNeighbour, false),
	newType(AttrCurrency, AttrName, true),
	newType(AttrFlag, AttrLanguage, false),
	newType(AttrCapital, AttrLanguage, false),
	newType(AttrCapital, AttrNeighbour, true),
	newType(AttrName, AttrCallingCode, false),
	newType(AttrCallingCode, AttrName, false),
	newType(AttrFlag, AttrCurrency, false),
	newType(AttrCapital, AttrCurrency, false),
	newType(AttrRegionalLanguage, AttrName, false),
	newType(AttrCallingCode, AttrCapital, false),
	newType(AttrCallingCode, AttrNeighbour, false),
	newType(AttrCallingCode, AttrNeighbour, true),
}

// Question asks about Target, an alpha-2 code; Options are alpha-2 codes for a country-valued answer and
// attribute codes otherwise, and Options[Correct] is the true one.
// Prompt is the code a PromptStored type shows, such as a language code or +49, empty for every other type.
type Question struct {
	Type    QuestionType
	Target  string
	Prompt  string
	Options [4]string
	Correct int
}

// answerText is what a country option displays; a flag displays its flag key, a neighbour its name.
// A value-valued attribute has no country text.
func answerText(c *country.Country, a Attr) country.Names {
	switch a {
	case AttrName, AttrNeighbour:
		return c.Name
	case AttrCapital:
		return c.Capital
	case AttrFlag:
		return country.Names{De: c.FlagKey, En: c.FlagKey}
	case AttrRegion, AttrLanguage, AttrCurrency, AttrRegionalLanguage, AttrCallingCode:
	}
	return country.Names{}
}

// values returns the attribute codes a country has for a value-valued attribute, nil for a country-valued one.
func values(c *country.Country, a Attr) []string {
	switch a {
	case AttrRegion:
		return []string{c.Region}
	case AttrLanguage:
		return c.Languages
	case AttrCurrency:
		return c.Currencies
	case AttrRegionalLanguage:
		return c.RegionalLanguages
	case AttrCallingCode:
		if c.CallingCode != "" {
			return []string{c.CallingCode}
		}
	case AttrName, AttrFlag, AttrCapital, AttrNeighbour:
	}
	return nil
}

// LabelKind is the label kind of a value-valued attribute, empty for a country-valued one.
func (a Attr) LabelKind() country.LabelKind {
	switch a {
	case AttrRegion:
		return country.LabelRegion
	case AttrLanguage, AttrRegionalLanguage:
		return country.LabelLanguage
	case AttrCurrency:
		return country.LabelCurrency
	case AttrCallingCode:
		return country.LabelCallingCode
	case AttrName, AttrFlag, AttrCapital, AttrNeighbour:
	}
	return ""
}
