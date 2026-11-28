package main

import (
	"errors"
	"strings"

	"github.com/nicograef/what-the-flag/internal/content"
	"github.com/nicograef/what-the-flag/internal/country"
)

// contentStage runs stage 6a, which renders the derived files, and stage 6b, which judges every item
// against the dataset just built. The error is a derive failure; gate problems sit in res.Problems.
func contentStage(ds country.Dataset, src sources) (derived map[string][]byte, res content.Resolution, err error) {
	facts, problems := deriveFacts(src, ds)
	if len(problems) > 0 {
		return nil, content.Resolution{}, errors.New(strings.Join(problems, "\n"))
	}
	raw, err := content.MarshalItems(facts)
	if err != nil {
		return nil, content.Resolution{}, err
	}
	files := src.content
	files.DerivedFacts = facts
	return map[string][]byte{content.DerivedFactsPath: raw}, content.Resolve(files, country.NewCatalogue(ds)), nil
}

// shipFacts sets each country's facts to the shipped ones, an empty array for a country without any.
func shipFacts(ds country.Dataset, res content.Resolution) {
	for i, c := range ds.Countries {
		ds.Countries[i].Facts = append([]country.Fact{}, res.Facts[c.Code]...)
	}
}
