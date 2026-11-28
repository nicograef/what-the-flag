// Package quiz is the domain core: question generation, name rules, the run state machine
// and the service over its ports. It imports neither HTTP nor database code.
package quiz

import "github.com/nicograef/what-the-flag/internal/country"

// Attr is one attribute a question prompts with or asks for.
type Attr string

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
// A NOT type asks for the one option that does not hold the relation. FameCap, 1 to 3, is the least famous
// fame tier the type allows for its targets at any level.
type QuestionType struct {
	Prompt, Answer Attr
	Not            bool
	Tier           int
	FameCap        int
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

// Types holds every question type; the tiers run from 1 to 10.
var Types = []QuestionType{
	{Prompt: AttrFlag, Answer: AttrName, Tier: 1, FameCap: 3},
	{Prompt: AttrName, Answer: AttrFlag, Tier: 1, FameCap: 3},
	{Prompt: AttrName, Answer: AttrRegion, Tier: 1, FameCap: 3},
	{Prompt: AttrName, Answer: AttrCapital, Tier: 2, FameCap: 3},
	{Prompt: AttrCapital, Answer: AttrName, Tier: 2, FameCap: 3},
	{Prompt: AttrFlag, Answer: AttrRegion, Tier: 2, FameCap: 3},
	{Prompt: AttrName, Answer: AttrCurrency, Tier: 3, FameCap: 3},
	{Prompt: AttrName, Answer: AttrNeighbour, Tier: 3, FameCap: 3},
	{Prompt: AttrCapital, Answer: AttrRegion, Tier: 3, FameCap: 3},
	{Prompt: AttrFlag, Answer: AttrCapital, Tier: 4, FameCap: 3},
	{Prompt: AttrCapital, Answer: AttrFlag, Tier: 4, FameCap: 3},
	{Prompt: AttrName, Answer: AttrLanguage, Tier: 4, FameCap: 3},
	{Prompt: AttrName, Answer: AttrCallingCode, Tier: 5, FameCap: 1},
	{Prompt: AttrCallingCode, Answer: AttrName, Tier: 5, FameCap: 1},
	{Prompt: AttrRegion, Answer: AttrName, Not: true, Tier: 5, FameCap: 3},
	{Prompt: AttrFlag, Answer: AttrCurrency, Tier: 6, FameCap: 3},
	{Prompt: AttrCurrency, Answer: AttrName, Tier: 6, FameCap: 3},
	{Prompt: AttrName, Answer: AttrNeighbour, Not: true, Tier: 6, FameCap: 3},
	{Prompt: AttrCapital, Answer: AttrCurrency, Tier: 7, FameCap: 3},
	{Prompt: AttrCapital, Answer: AttrNeighbour, Tier: 7, FameCap: 3},
	{Prompt: AttrCurrency, Answer: AttrName, Not: true, Tier: 7, FameCap: 3},
	{Prompt: AttrFlag, Answer: AttrLanguage, Tier: 8, FameCap: 3},
	{Prompt: AttrCapital, Answer: AttrLanguage, Tier: 8, FameCap: 3},
	{Prompt: AttrCallingCode, Answer: AttrCapital, Tier: 8, FameCap: 1},
	{Prompt: AttrName, Answer: AttrLanguage, Not: true, Tier: 8, FameCap: 1},
	{Prompt: AttrRegionalLanguage, Answer: AttrName, Tier: 9, FameCap: 3},
	{Prompt: AttrCapital, Answer: AttrNeighbour, Not: true, Tier: 9, FameCap: 2},
	{Prompt: AttrCallingCode, Answer: AttrNeighbour, Tier: 9, FameCap: 1},
	{Prompt: AttrCallingCode, Answer: AttrNeighbour, Not: true, Tier: 10, FameCap: 1},
}

// Question asks about Target, an alpha-2 code. Options are alpha-2 codes for a
// country-valued answer and attribute codes otherwise; Options[Correct] is the true one.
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
