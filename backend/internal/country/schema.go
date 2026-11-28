// Package country describes the pool of countries the game asks about.
package country

import (
	"crypto/sha256"
	"encoding/hex"
)

// Names holds one label in both UI languages; the frontend picks the reader's.
type Names struct {
	De string `json:"de"`
	En string `json:"en"`
}

// Country is one pool entry of dataset/countries.json, its fields in file order.
type Country struct {
	Code                string      `json:"code"`
	Name                Names       `json:"name"`
	Capital             Names       `json:"capital"`
	Region              string      `json:"region"`
	Subregion           string      `json:"subregion"`         // mledoze's subregion within Region, such as Western Europe
	OtherRegions        []string    `json:"otherRegions"`      // regions the country is also counted in, never a wrong option for it
	Languages           []string    `json:"languages"`         // official at national level, or the de facto national language
	OfficialUseOnly     bool        `json:"officialUseOnly"`   // Languages are only in official use beside an official language the catalogue cannot name, so no language NOT asks about it
	RegionalLanguages   []string    `json:"regionalLanguages"` // regional, minority, creole or indigenous languages established here and not official
	BlockedLanguages    []string    `json:"blockedLanguages"`  // languages with a lesser status or a community here, never asked about it nor a wrong option for it
	Currencies          []string    `json:"currencies"`
	CallingCode         string      `json:"callingCode"`         // ITU country code such as +49; empty for a country excluded from calling-code questions
	BlockedCallingCodes []string    `json:"blockedCallingCodes"` // codes an excluded country uses in practice; never a referent, and the country is never an option for them
	Borders             []string    `json:"borders"`             // pool countries sharing a land border both states agree on; sorted, symmetric
	BlockedBorders      []string    `json:"blockedBorders"`      // pool countries whose land border with this one a player could argue either way; sorted, symmetric
	Fame                int         `json:"fame"`
	FlagKey             string      `json:"flagKey"`
	Lookalikes          []string    `json:"lookalikes"`
	Facts               []Fact      `json:"facts"`      // shipped did-you-know facts, sorted by id
	PhraseSets          []PhraseSet `json:"phraseSets"` // shipped phrase sets, at most one per official language, sorted by id
}

// Fact is a shipped did-you-know sentence about a country.
type Fact struct {
	ID     string `json:"id"`
	Text   Names  `json:"text"`
	Source Source `json:"source"`
}

// PhraseSet is a shipped set of everyday words in one official language.
type PhraseSet struct {
	// ID is phrases.<lang>, or phrases.<lang>.<CC> for a set limited to one pool country.
	ID       string `json:"id"`
	Language string `json:"language"` // the catalogue language code
	Lang     string `json:"lang"`     // the BCP 47 tag: the language code, or that code plus subtags
	Dir      string `json:"dir"`      // ltr or rtl
	Words    []Word `json:"words"`
	Source   Source `json:"source"`
}

// The word keys of a phrase set, in card order.
const (
	WordHello  = "hello"
	WordThanks = "thanks"
	WordBye    = "bye"
	WordYes    = "yes"
	WordNo     = "no"
)

// WordKeys lists every word key in card order.
var WordKeys = []string{WordHello, WordThanks, WordBye, WordYes, WordNo}

// Word is one word of a phrase set; Transliteration is its Latin form, empty for a word in Latin script.
type Word struct {
	Key             string `json:"key"`
	Word            string `json:"word"`
	Transliteration string `json:"transliteration,omitempty"`
}

// Source names what a content card links: a name and an https URL.
type Source struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

// Labels names every attribute code the pool uses, per kind: CLDR language codes,
// official and regional ones alike, ISO 4217 currency codes and regions.
type Labels struct {
	Languages  map[string]LanguageLabel `json:"languages"`
	Currencies map[string]CurrencyLabel `json:"currencies"`
	Regions    map[string]Names         `json:"regions"`
}

// LanguageLabel names a language and its family, empty for most.
// A family groups standard varieties of one language, such as Hindi and Urdu.
type LanguageLabel struct {
	Names
	Family string `json:"family,omitempty"`
}

// CurrencyLabel names a currency by its unit without the country, such as Peso, and its family.
// A family groups units a player could mistake for one another, such as Rupee and Rupiah.
type CurrencyLabel struct {
	Names
	Family string `json:"family"`
}

// Dataset is the shape of dataset/countries.json.
type Dataset struct {
	Countries []Country `json:"countries"`
	Labels    Labels    `json:"labels"`
}

// FlagKey returns the key that names a country's flag file, from its upper-case alpha-2 code.
// The key hides the code from casual inspection only: anyone who knows the scheme reverses it.
func FlagKey(code string) string {
	sum := sha256.Sum256([]byte("wtf-flag:" + code))
	return hex.EncodeToString(sum[:])[:10]
}
