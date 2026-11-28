package main

import (
	"errors"
	"slices"
	"strings"

	"github.com/nicograef/what-the-flag/internal/content"
	"github.com/nicograef/what-the-flag/internal/country"
)

// contentStage runs stage 6a, which renders the derived files, and stage 6b, which judges every item
// against the dataset just built. Warnings are the derive stage's warn lines. The error is a derive failure;
// gate problems sit in res.Problems.
func contentStage(ds country.Dataset, src sources) (derived map[string][]byte, warnings []string, res content.Resolution, err error) {
	facts, warnings, problems := deriveFacts(src, ds)
	pages := map[string][]byte{}
	for _, p := range src.wiktionary {
		pages[p.entry] = p.html
	}
	tables, err := extractPhrases(pages)
	if err != nil {
		return nil, nil, content.Resolution{}, err
	}
	languages := phraseLanguages(ds)
	codeWarnings, codeProblems := checkWiktionaryCodes(src.content.WiktionaryCodes, tables, languages)
	sets, setProblems := derivePhraseSets(src, tables, languages)
	warnings = append(warnings, codeWarnings...)
	if problems = slices.Concat(problems, codeProblems, setProblems); len(problems) > 0 {
		return nil, nil, content.Resolution{}, errors.New(strings.Join(problems, "\n"))
	}
	derived = map[string][]byte{}
	for name, items := range map[string][]content.Item{content.DerivedFactsPath: facts, content.DerivedPhraseSetsPath: sets} {
		if derived[name], err = content.MarshalItems(items); err != nil {
			return nil, nil, content.Resolution{}, err
		}
	}
	files := src.content
	files.DerivedFacts, files.DerivedPhraseSets = facts, sets
	return derived, warnings, content.Resolve(files, country.NewCatalogue(ds)), nil
}

// ship sets each country's facts and phrase sets to the shipped ones, an empty array for a country without any.
func ship(ds country.Dataset, res content.Resolution) {
	for i, c := range ds.Countries {
		ds.Countries[i].Facts = append([]country.Fact{}, res.Facts[c.Code]...)
		ds.Countries[i].PhraseSets = append([]country.PhraseSet{}, res.PhraseSets[c.Code]...)
	}
}
