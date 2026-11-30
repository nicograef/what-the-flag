package content

import (
	"slices"
	"strings"
	"testing"

	"github.com/nicograef/what-the-flag/internal/country"
)

var wiktionary = country.Source{Name: "Wiktionary", URL: "https://en.wiktionary.org/wiki/hello"}

// uzbek is a Latin-script phrase set that passes every check.
func uzbek() country.PhraseSet {
	return country.PhraseSet{
		ID: "phrases.uz", Language: "uz", Lang: "uz", Dir: "ltr", Source: wiktionary,
		Words: []country.Word{{Key: "hello", Word: "salom"}, {Key: "thanks", Word: "rahmat"}, {Key: "bye", Word: "xayr"}, {Key: "yes", Word: "ha"}},
	}
}

// arabic is a phrase set in Arabic script that passes every check.
func arabic() country.PhraseSet {
	return country.PhraseSet{
		ID: "phrases.ar", Language: "ar", Lang: "ar", Dir: "rtl", Source: wiktionary,
		Words: []country.Word{
			{Key: "hello", Word: "سلام", Transliteration: "salām"}, {Key: "thanks", Word: "شكرا", Transliteration: "šukran"},
			{Key: "yes", Word: "نعم", Transliteration: "naʕam"}, {Key: "no", Word: "لا", Transliteration: "lā"},
		},
	}
}

func TestCheckPhraseSet(t *testing.T) {
	cat := testCatalogue()
	tests := []struct {
		name string
		set  func(s *country.PhraseSet)
		base func() country.PhraseSet
		// reason is a substring of the wanted reason, empty for a set that passes.
		reason string
	}{
		{"passes", func(*country.PhraseSet) {}, uzbek, ""},
		{"passes in another script", func(*country.PhraseSet) {}, arabic, ""},
		{"limited to a country where it is official", func(s *country.PhraseSet) { s.ID = "phrases.ar.DJ" }, arabic, ""},
		{"regional-only language", func(s *country.PhraseSet) { s.ID, s.Language, s.Lang = "phrases.hsb", "hsb", "hsb" }, uzbek, ""},
		{"limited to a country where it is regional", func(s *country.PhraseSet) { s.ID, s.Language, s.Lang = "phrases.hsb.DE", "hsb", "hsb" }, uzbek, ""},
		{"de", func(s *country.PhraseSet) { s.ID, s.Language, s.Lang = "phrases.de", "de", "de" }, uzbek, ""},
		{"en", func(s *country.PhraseSet) { s.ID, s.Language, s.Lang = "phrases.en", "en", "en" }, uzbek, ""},
		{"lang with a subtag", func(s *country.PhraseSet) { s.Lang = "uz-Latn" }, uzbek, ""},
		{"modifier letters are Latin", func(s *country.PhraseSet) { s.Words[3].Word = "yoʻq" }, uzbek, ""},
		{"modifier letters in a transliteration", func(s *country.PhraseSet) { s.Words[0].Transliteration = "naʿam" }, arabic, ""},
		{"language unknown", func(s *country.PhraseSet) { s.ID, s.Language, s.Lang = "phrases.xx", "xx", "xx" }, uzbek,
			`language "xx" is neither official nor regional in a pool country`},
		{"labelled language spoken nowhere in the pool", func(s *country.PhraseSet) { s.ID, s.Language, s.Lang = "phrases.ru", "ru", "ru" }, uzbek,
			`language "ru" is neither official nor regional in a pool country`},
		{"limited to a country where it is neither", func(s *country.PhraseSet) { s.ID = "phrases.ar.UZ" }, arabic,
			"limited to UZ, where ar is neither official nor regional"},
		{"under four words", func(s *country.PhraseSet) { s.Words = s.Words[:3] }, uzbek, "3 words, under 4"},
		{"word key outside the five", func(s *country.PhraseSet) { s.Words[3].Key = "please" }, uzbek, `word key "please" is none of`},
		{"duplicate word key", func(s *country.PhraseSet) { s.Words[3].Key = "hello" }, uzbek, "word key hello occurs twice"},
		{"empty word", func(s *country.PhraseSet) { s.Words[1].Word = " " }, uzbek, "thanks has no word"},
		{"non-Latin transliteration", func(s *country.PhraseSet) { s.Words[0].Transliteration = "سلام" }, arabic,
			`hello transliteration "سلام" is not in Latin script`},
		{"dir not ltr or rtl", func(s *country.PhraseSet) { s.Dir = "ttb" }, uzbek, `dir "ttb" is not ltr or rtl`},
		{"lang not the code", func(s *country.PhraseSet) { s.Lang = "uzb" }, uzbek, `lang "uzb" is not uz or uz plus subtags`},
		{"non-Latin word without a transliteration", func(s *country.PhraseSet) { s.Words[0].Transliteration = "" }, arabic,
			`hello "سلام" is not in Latin script and has no transliteration`},
		{"Latin word with a transliteration", func(s *country.PhraseSet) { s.Words[0].Transliteration = "salom" }, uzbek,
			`hello "salom" is in Latin script and has a transliteration`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			set := tt.base()
			tt.set(&set)
			reasons := checkPhraseSet(set, cat)
			switch {
			case tt.reason == "" && len(reasons) > 0:
				t.Errorf("reasons %q, want none", reasons)
			case tt.reason != "" && !strings.Contains(strings.Join(reasons, "\n"), tt.reason):
				t.Errorf("reasons %q lack %q", reasons, tt.reason)
			}
		})
	}
}

func TestPhraseSetsFor(t *testing.T) {
	cat := testCatalogue()
	limited, french, german, sorbian := arabic(), uzbek(), uzbek(), uzbek()
	limited.ID = "phrases.ar.DJ"
	french.ID, french.Language, french.Lang = "phrases.fr", "fr", "fr"
	german.ID, german.Language, german.Lang = "phrases.de", "de", "de"
	sorbian.ID, sorbian.Language, sorbian.Lang = "phrases.hsb", "hsb", "hsb"
	shipped := []country.PhraseSet{arabic(), limited, french, german, sorbian, uzbek()}
	tests := []struct {
		name string
		c    country.Country
		want []string
	}{
		{"limited set replaces the unlimited one", pool(cat, "DJ"), []string{"phrases.ar.DJ", "phrases.fr"}},
		{"another country keeps the unlimited one", country.Country{Code: "MA", Languages: []string{"ar", "fr"}}, []string{"phrases.ar", "phrases.fr"}},
		{"official and regional sets, sorted by id", pool(cat, "DE"), []string{"phrases.de", "phrases.hsb"}},
		{"no set for a language without one", pool(cat, "ZA"), nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []string
			for _, s := range phraseSetsFor(tt.c, shipped) {
				got = append(got, s.ID)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("%s gets %q, want %q", tt.c.Code, got, tt.want)
			}
		})
	}
}
