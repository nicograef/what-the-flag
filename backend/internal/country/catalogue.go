package country

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"slices"
)

//go:embed dataset/countries.json
var dataset []byte

// LabelKind names the attribute a label code belongs to.
type LabelKind string

// The label kinds a catalogue holds.
const (
	LabelLanguage LabelKind = "language"
	LabelCurrency LabelKind = "currency"
	LabelRegion   LabelKind = "region"
	// LabelCallingCode labels a calling code by itself, such as +49.
	LabelCallingCode LabelKind = "calling_code"
)

// Catalogue holds the country pool and its attribute labels in memory.
// Nothing mutates it after Load, and callers never mutate the nested slices, so concurrent reads are safe.
type Catalogue struct {
	pool   []Country
	labels Labels
	// callingCodes holds every calling code a pool country holds as its own.
	callingCodes map[string]bool
}

// Load parses the embedded dataset, which the importer writes sorted by code.
func Load() (*Catalogue, error) {
	var file Dataset
	if err := json.Unmarshal(dataset, &file); err != nil {
		return nil, fmt.Errorf("parse country dataset: %w", err)
	}
	return NewCatalogue(file), nil
}

// NewCatalogue holds a dataset whose countries are sorted by code, such as the one the importer just built.
func NewCatalogue(ds Dataset) *Catalogue {
	codes := map[string]bool{}
	for _, c := range ds.Countries {
		if c.CallingCode != "" {
			codes[c.CallingCode] = true
		}
	}
	return &Catalogue{pool: ds.Countries, labels: ds.Labels, callingCodes: codes}
}

// Pool returns every pool country sorted by code, in a fresh outer slice.
func (c *Catalogue) Pool() []Country {
	return slices.Clone(c.pool)
}

// Label returns the names of an attribute code, such as a country's language, currency or region.
// A calling code that some pool country holds is its own label in de and en.
func (c *Catalogue) Label(kind LabelKind, code string) (Names, bool) {
	switch kind {
	case LabelLanguage:
		l, ok := c.labels.Languages[code]
		return l.Names, ok
	case LabelCurrency:
		l, ok := c.labels.Currencies[code]
		return l.Names, ok
	case LabelRegion:
		n, ok := c.labels.Regions[code]
		return n, ok
	case LabelCallingCode:
		if c.callingCodes[code] {
			return Names{De: code, En: code}, true
		}
	}
	return Names{}, false
}

// Family returns the family of a language or currency code, or "" for a code without one.
func (c *Catalogue) Family(kind LabelKind, code string) string {
	switch kind {
	case LabelLanguage:
		return c.labels.Languages[code].Family
	case LabelCurrency:
		return c.labels.Currencies[code].Family
	case LabelRegion, LabelCallingCode:
	}
	return ""
}
