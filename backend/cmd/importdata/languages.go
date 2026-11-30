package main

import (
	"fmt"
	"maps"
	"slices"

	"github.com/nicograef/what-the-flag/internal/country"
)

// regionalLanguages validates regional-languages.json and returns, per pool code and sorted, the languages
// regional there (spokenIn) and those blocked there for a community (blockedIn).
func (b *builder) regionalLanguages(official map[string][]string) (regional, community map[string][]string) {
	regional, community = map[string][]string{}, map[string][]string{}
	for _, lang := range slices.Sorted(maps.Keys(b.src.regional)) {
		r, name := b.src.regional[lang], regionalPath+" "+lang
		requireSource(&b.p, name, r.Source)
		if len(r.SpokenIn) == 0 {
			b.p.add("%s: spokenIn names no country", name)
		}
		for _, l := range []struct {
			field string
			codes []string
			out   map[string][]string
		}{{"spokenIn", r.SpokenIn, regional}, {"blockedIn", r.BlockedIn, community}} {
			for i, code := range l.codes {
				switch {
				case !b.inPool(code):
					b.p.add("%s: %s %s is not a pool code", name, l.field, code)
				case i > 0 && code <= l.codes[i-1]:
					b.p.add("%s: %s %v is not distinct and ascending", name, l.field, l.codes)
				case slices.Contains(official[code], lang):
					b.p.add("%s: %s %s is a country it is official in", name, l.field, code)
				case l.field == "blockedIn" && slices.Contains(r.SpokenIn, code):
					b.p.add("%s: %s is in spokenIn and blockedIn", name, code)
				default:
					l.out[code] = append(l.out[code], lang)
				}
			}
		}
	}
	return regional, community
}

// blockedLanguages validates the curated blocked languages and returns each code's, sorted, with its community languages.
// A curated blocked language is official in another pool country, and neither official nor regional in its own.
func (b *builder) blockedLanguages(official, regional, community map[string][]string) map[string][]string {
	out := map[string][]string{}
	for code, langs := range community {
		out[code] = slices.Clone(langs)
	}
	ov := b.src.overrides.BlockedLanguages
	for _, code := range slices.Sorted(maps.Keys(ov)) {
		o, name := ov[code], "blockedLanguages "+code
		requireReason(&b.p, name, o.Reason)
		if !b.inPool(code) {
			b.p.add("%s: not a pool code", name)
			continue
		}
		if len(o.Languages) == 0 {
			b.p.add("%s: names no language", name)
		}
		for i, lang := range o.Languages {
			officialElsewhere := slices.ContainsFunc(b.pool, func(c string) bool { return c != code && slices.Contains(official[c], lang) })
			switch {
			case slices.Contains(o.Languages[:i], lang):
				b.p.add("%s: %s listed twice", name, lang)
			case slices.Contains(official[code], lang) || slices.Contains(regional[code], lang):
				b.p.add("%s: %s is already an official or regional language of it", name, lang)
			case slices.Contains(community[code], lang):
				b.p.add("%s: %s is already in the blockedIn list of %s", name, lang, regionalPath)
			case !officialElsewhere:
				b.p.add("%s: %s is official in no other pool country, so it is never a wrong option", name, lang)
			default:
				out[code] = append(out[code], lang)
			}
		}
	}
	for _, list := range out {
		slices.Sort(list)
	}
	return out
}

// cldrGaps lists, per curated regional language, the pool countries where CLDR's territoryInfo records it
// and neither its spokenIn nor its blockedIn list nor its official status covers them.
func cldrGaps(src sources, ds country.Dataset) []string {
	var gaps []string
	for _, lang := range slices.Sorted(maps.Keys(src.regional)) {
		r := src.regional[lang]
		for _, c := range ds.Countries {
			share, ok := src.territoryLanguages[c.Code][lang]
			if ok && !slices.Contains(r.SpokenIn, c.Code) && !slices.Contains(r.BlockedIn, c.Code) && !slices.Contains(c.Languages, lang) {
				gaps = append(gaps, fmt.Sprintf("%s %s: CLDR records it in %s (%g %%); neither spokenIn nor blockedIn names it", regionalPath, lang, c.Code, share))
			}
		}
	}
	return gaps
}

// languageLabels applies the languageLabels overrides to the CLDR names.
func (b *builder) languageLabels(labels map[string]country.LanguageLabel) {
	ov := b.src.overrides.LanguageLabels
	for _, code := range slices.Sorted(maps.Keys(ov)) {
		l, ok := labels[code]
		if !ok {
			b.p.add("languageLabels %s: not a language of the dataset", code)
			continue
		}
		l.Names = applyLabels(&b.p, "languageLabels "+code, l.Names, ov[code])
		labels[code] = l
	}
}

// languageFamilies validates the curated language families and sets each member's family.
func (b *builder) languageFamilies(labels map[string]country.LanguageLabel) {
	ov := b.src.overrides.LanguageFamilies
	for _, family := range slices.Sorted(maps.Keys(ov)) {
		o, name := ov[family], "languageFamilies "+family
		requireReason(&b.p, name, o.Reason)
		if len(o.Languages) < 2 {
			b.p.add("%s: names %d languages, want at least 2", name, len(o.Languages))
		}
		for _, lang := range o.Languages {
			l, ok := labels[lang]
			switch {
			case !ok:
				b.p.add("%s: %s is not a language of the dataset", name, lang)
			case l.Family != "":
				b.p.add("%s: %s is already in family %s", name, lang, l.Family)
			default:
				l.Family = family
				labels[lang] = l
			}
		}
	}
}
