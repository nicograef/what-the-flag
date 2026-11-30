package content

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/nicograef/what-the-flag/internal/country"
)

// minWords is the fewest words a shipped phrase set holds.
const minWords = 4

// The writing directions a phrase set takes.
const (
	DirLTR = "ltr"
	DirRTL = "rtl"
)

var subtagRe = regexp.MustCompile(`^[A-Za-z0-9]{1,8}$`)

// PhraseLanguages returns a country's official and regional languages, the ones a phrase set of it can be in.
func PhraseLanguages(c country.Country) []string {
	return slices.Concat(c.Languages, c.RegionalLanguages)
}

// CheckPhraseSet returns why a phrase set could not ship: its id, a language neither official nor regional in a pool
// country, a country where it is neither, too few words, a word key outside the five, a dir or lang out of shape, a missing or misplaced
// transliteration.
func CheckPhraseSet(set country.PhraseSet, cat *country.Catalogue) []string {
	reasons := idReasons(set, cat)
	if !validLang(set.Lang, set.Language) {
		reasons = append(reasons, fmt.Sprintf("lang %q is not %s or %s plus subtags", set.Lang, set.Language, set.Language))
	}
	if set.Dir != DirLTR && set.Dir != DirRTL {
		reasons = append(reasons, fmt.Sprintf("dir %q is not %s or %s", set.Dir, DirLTR, DirRTL))
	}
	if n := len(set.Words); n < minWords {
		reasons = append(reasons, fmt.Sprintf("%d words, under %d", n, minWords))
	}
	return append(reasons, wordReasons(set.Words)...)
}

// idReasons returns why a phrase set's id and language could not ship against the pool.
func idReasons(set country.PhraseSet, cat *country.Catalogue) []string {
	var reasons []string
	pid, err := ParseID(set.ID)
	switch {
	case err != nil:
		reasons = append(reasons, err.Error())
	case pid.Kind != KindPhrases:
		reasons = append(reasons, fmt.Sprintf("id %q is no phrase-set id", set.ID))
	case pid.Lang != set.Language:
		reasons = append(reasons, fmt.Sprintf("the id names language %s, the set %s", pid.Lang, set.Language))
	}
	spoken := false
	for _, c := range cat.Pool() {
		has := slices.Contains(PhraseLanguages(c), set.Language)
		spoken = spoken || has
		if err == nil && pid.Code == c.Code && !has {
			reasons = append(reasons, fmt.Sprintf("limited to %s, where %s is neither official nor regional", c.Code, set.Language))
		}
	}
	if !spoken {
		reasons = append(reasons, fmt.Sprintf("language %q is neither official nor regional in a pool country", set.Language))
	}
	if err == nil && pid.Code != "" && !slices.ContainsFunc(cat.Pool(), func(c country.Country) bool { return c.Code == pid.Code }) {
		reasons = append(reasons, "unknown pool code "+pid.Code)
	}
	return reasons
}

// wordReasons returns why a phrase set's words could not ship: a key outside the five or repeated, an empty word, a
// missing or misplaced transliteration.
func wordReasons(words []country.Word) []string {
	var reasons []string
	seen := map[string]bool{}
	for _, w := range words {
		switch {
		case !slices.Contains(country.WordKeys, w.Key):
			reasons = append(reasons, fmt.Sprintf("word key %q is none of %s", w.Key, strings.Join(country.WordKeys, ", ")))
		case seen[w.Key]:
			reasons = append(reasons, fmt.Sprintf("word key %s occurs twice", w.Key))
		}
		seen[w.Key] = true
		switch {
		case strings.TrimSpace(w.Word) == "":
			reasons = append(reasons, fmt.Sprintf("%s has no word", w.Key))
		case !latin(w.Word) && w.Transliteration == "":
			reasons = append(reasons, fmt.Sprintf("%s %q is not in Latin script and has no transliteration", w.Key, w.Word))
		case latin(w.Word) && w.Transliteration != "":
			reasons = append(reasons, fmt.Sprintf("%s %q is in Latin script and has a transliteration", w.Key, w.Word))
		case !latin(w.Transliteration):
			reasons = append(reasons, fmt.Sprintf("%s transliteration %q is not in Latin script", w.Key, w.Transliteration))
		}
	}
	return reasons
}

// validLang reports whether lang is the code or the code plus subtags, such as zh-Hant for zh.
func validLang(lang, code string) bool {
	rest, ok := strings.CutPrefix(lang, code)
	if !ok || code == "" {
		return false
	}
	if rest == "" {
		return true
	}
	subtags, ok := strings.CutPrefix(rest, "-")
	if !ok {
		return false
	}
	for s := range strings.SplitSeq(subtags, "-") {
		if !subtagRe.MatchString(s) {
			return false
		}
	}
	return true
}

// latin reports whether every letter of s is in Latin script. Marks, digits, punctuation and letters of no
// script take no side, such as the ʻ of Uzbek yoʻq or the ʿ of a romanised naʿam.
func latin(s string) bool {
	for _, r := range s {
		if unicode.IsLetter(r) && !unicode.In(r, unicode.Latin, unicode.Common, unicode.Inherited) {
			return false
		}
	}
	return true
}

// PhraseSetsFor returns a country's phrase sets among the shipped ones: per official or regional language, the set
// limited to the country, else the unlimited set; sorted by id.
func PhraseSetsFor(c country.Country, shipped []country.PhraseSet) []country.PhraseSet {
	byID := map[string]country.PhraseSet{}
	for _, s := range shipped {
		byID[s.ID] = s
	}
	var out []country.PhraseSet
	for _, lang := range PhraseLanguages(c) {
		base := KindPhrases + "." + lang
		if s, ok := byID[base+"."+c.Code]; ok {
			out = append(out, s)
		} else if s, ok := byID[base]; ok {
			out = append(out, s)
		}
	}
	slices.SortFunc(out, func(a, b country.PhraseSet) int { return strings.Compare(a.ID, b.ID) })
	return out
}
