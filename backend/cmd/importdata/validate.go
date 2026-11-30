package main

import (
	"fmt"
	"maps"
	"net/url"
	"slices"
	"strings"

	"github.com/nicograef/what-the-flag/internal/country"
)

// problems collects every violation, so one run lists them all.
type problems []string

func (p *problems) add(format string, args ...any) {
	*p = append(*p, fmt.Sprintf(format, args...))
}

// applyLabels returns names with the override's languages replaced.
func applyLabels(p *problems, name string, names country.Names, ov labelOverride) country.Names {
	requireReason(p, name, ov.Reason)
	if ov.De == nil && ov.En == nil {
		p.add("%s: sets neither de nor en", name)
	}
	for _, f := range []struct {
		lang   string
		value  *string
		target *string
	}{{"de", ov.De, &names.De}, {"en", ov.En, &names.En}} {
		switch {
		case f.value == nil:
		case *f.value == "":
			p.add("%s: %s is empty", name, f.lang)
		case *f.value == *f.target:
			p.add("%s: %s equals the source value %q", name, f.lang, *f.value)
		default:
			*f.target = *f.value
		}
	}
	return names
}

// requireSource reports a source that is not an https URL.
func requireSource(p *problems, name, source string) {
	if u, err := url.Parse(source); err != nil || u.Scheme != "https" || u.Host == "" {
		p.add("%s: source %q is not an https URL", name, source)
	}
}

func requireReason(p *problems, name, reason string) {
	if strings.TrimSpace(reason) == "" {
		p.add("%s: no reason", name)
	}
}

type labelKey struct{ kind, label string }

// validate checks every entry against the schema and the cross-entry invariants.
func validate(ds country.Dataset, p *problems) {
	byCode := make(map[string]country.Country, len(ds.Countries))
	for _, c := range ds.Countries {
		byCode[c.Code] = c
	}
	owner := validateCountries(ds, byCode, p)
	validateBorders(ds.Countries, byCode, p)
	validateCallingCodes(ds.Countries, p)
	validateLanguageLabels(ds.Labels.Languages, owner, p)
}

// validateCountries checks each entry's schema, labels, lookalikes and language statuses, and returns the country that holds each name and capital label.
func validateCountries(ds country.Dataset, byCode map[string]country.Country, p *problems) map[labelKey]string {
	owner := map[labelKey]string{}
	for _, c := range ds.Countries {
		if !codeRe.MatchString(c.Code) {
			p.add("%s: code is not an upper-case alpha-2 code", c.Code)
		}
		claimLabels(c, owner, p)
		if _, ok := ds.Labels.Regions[c.Region]; !ok {
			p.add("%s: region %q is not one of %v", c.Code, c.Region, slices.Sorted(maps.Keys(regionLabels)))
		}
		if c.Subregion == "" {
			p.add("%s: no subregion", c.Code)
		}
		if !slices.IsSorted(c.Lookalikes) {
			p.add("%s: lookalikes %v are not sorted", c.Code, c.Lookalikes)
		}
		for _, other := range c.Lookalikes {
			if !slices.Contains(byCode[other].Lookalikes, c.Code) {
				p.add("%s: lookalike %s does not list it back", c.Code, other)
			}
		}
		validateLanguageStatuses(c, p)
	}
	return owner
}

// claimLabels records c as the owner of its name and capital labels, reporting an empty or shared one.
func claimLabels(c country.Country, owner map[labelKey]string, p *problems) {
	for _, k := range []labelKey{
		{"country de", c.Name.De}, {"country en", c.Name.En},
		{"primary-capital de", c.Capital.De}, {"primary-capital en", c.Capital.En},
	} {
		if k.label == "" {
			p.add("%s: no %s label", c.Code, k.kind)
			continue
		}
		if prev, ok := owner[k]; ok {
			p.add("%s and %s share the %s label %q", prev, c.Code, k.kind, k.label)
		}
		owner[k] = c.Code
	}
}

// validateLanguageStatuses checks that each language has one status per country: official, regional or blocked.
func validateLanguageStatuses(c country.Country, p *problems) {
	status := map[string]string{}
	for _, l := range []struct {
		name  string
		codes []string
	}{{"languages", c.Languages}, {"regionalLanguages", c.RegionalLanguages}, {"blockedLanguages", c.BlockedLanguages}} {
		for _, lang := range l.codes {
			if prev, ok := status[lang]; ok {
				p.add("%s: language %s is in both %s and %s", c.Code, lang, prev, l.name)
			}
			status[lang] = l.name
		}
	}
}

// validateBorders checks that borders are symmetric, and so are blocked borders; no pair is both.
func validateBorders(countries []country.Country, byCode map[string]country.Country, p *problems) {
	for _, c := range countries {
		for _, l := range []struct {
			name   string
			codes  []string
			listed func(country.Country) []string
		}{
			{"border", c.Borders, func(o country.Country) []string { return o.Borders }},
			{"blocked border", c.BlockedBorders, func(o country.Country) []string { return o.BlockedBorders }},
		} {
			if !slices.IsSorted(l.codes) {
				p.add("%s: %ss %v are not sorted", c.Code, l.name, l.codes)
			}
			for _, other := range l.codes {
				if !slices.Contains(l.listed(byCode[other]), c.Code) {
					p.add("%s: %s %s does not list it back", c.Code, l.name, other)
				}
			}
		}
		for _, other := range c.Borders {
			if slices.Contains(c.BlockedBorders, other) {
				p.add("%s: %s is both a border and a blocked border", c.Code, other)
			}
		}
	}
}

// validateCallingCodes checks that +1 is the only calling code with several holders and that a blocked calling
// code is never the country's own.
func validateCallingCodes(countries []country.Country, p *problems) {
	holders := map[string][]string{}
	for _, c := range countries {
		if c.CallingCode != "" {
			holders[c.CallingCode] = append(holders[c.CallingCode], c.Code)
		}
		if slices.Contains(c.BlockedCallingCodes, c.CallingCode) {
			p.add("%s: blocked calling code %s is its own", c.Code, c.CallingCode)
		}
	}
	for _, code := range slices.Sorted(maps.Keys(holders)) {
		if h := holders[code]; len(h) > 1 && code != "+1" {
			p.add("calling code %s has several holders %v; only +1 may", code, h)
		}
	}
}

// validateLanguageLabels reports a language label named like a country: the option reads as that country and gives it away.
func validateLanguageLabels(languages map[string]country.LanguageLabel, owner map[labelKey]string, p *problems) {
	for _, code := range slices.Sorted(maps.Keys(languages)) {
		l := languages[code]
		for _, k := range []labelKey{{"country de", l.De}, {"country en", l.En}} {
			if holder, ok := owner[k]; ok {
				p.add("language %s: label %q is the country name of %s", code, k.label, holder)
			}
		}
	}
}
