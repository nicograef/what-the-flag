package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"maps"
	"regexp"
	"slices"

	"github.com/nicograef/what-the-flag/internal/country"
)

const (
	wantUNMembers = 193
	wantPool      = 197
)

var (
	// regionLabels holds mledoze's regions, which the game calls continents.
	regionLabels = map[string]country.Names{
		"Africa":   {De: "Afrika", En: "Africa"},
		"Americas": {De: "Amerika", En: "Americas"},
		"Asia":     {De: "Asien", En: "Asia"},
		"Europe":   {De: "Europa", En: "Europe"},
		"Oceania":  {De: "Ozeanien", En: "Oceania"},
	}
	codeRe = regexp.MustCompile(`^[A-Z]{2}$`)
	// yearRangeRe matches the "(1964–2022)" CLDR appends to the name of a withdrawn code.
	yearRangeRe = regexp.MustCompile(`\(\d{4}\s*[–—-]\s*\d{4}\)`)
)

// builder holds the inputs and the sorted pool while build merges them.
type builder struct {
	src    sources
	byCode map[string]mledozeCountry
	pool   []string
	p      problems
}

func (b *builder) inPool(code string) bool {
	_, ok := slices.BinarySearch(b.pool, code)
	return ok
}

// build merges the sources into the pool entries, sorted by code, and the labels of their attribute codes.
func build(src sources) (country.Dataset, []string) {
	b := &builder{src: src, byCode: make(map[string]mledozeCountry, len(src.mledoze))}
	for _, c := range src.mledoze {
		if _, dup := b.byCode[c.Code]; dup {
			b.p.add("mledoze: code %s occurs twice", c.Code)
		}
		b.byCode[c.Code] = c
	}
	b.pool = b.buildPool()
	names := b.countryNames()
	capitals := b.capitals()
	lookalikes := b.lookalikes()
	otherRegions := b.otherRegions()
	languages := b.codeLists("languages", b.src.overrides.Languages, func(c mledozeCountry) []string {
		codes := make([]string, 0, len(c.Languages))
		for _, code := range c.Languages {
			if alias, ok := src.languageAliases[code]; ok {
				code = alias
			}
			codes = append(codes, code)
		}
		return codes
	})
	currencies := b.codeLists("currencies", b.src.overrides.Currencies, func(c mledozeCountry) []string {
		return slices.Clone(c.Currencies)
	})
	regional, community := b.regionalLanguages(languages)
	blocked := b.blockedLanguages(languages, regional, community)
	officialUseOnly := b.officialUseOnly()
	callingCodes, blockedCodes := b.callingCodes()
	borders, blockedBorders := b.borders()

	countries := make([]country.Country, 0, len(b.pool))
	for _, code := range b.pool {
		if _, ok := src.flags[code]; !ok {
			b.p.add("%s: no flag source in %s", code, flagSourceDir)
		}
		c := capitals[code]
		countries = append(countries, country.Country{
			Code:                code,
			Name:                names[code],
			Capital:             c.primary,
			Region:              b.byCode[code].Region,
			Subregion:           b.byCode[code].Subregion,
			OtherRegions:        append([]string{}, otherRegions[code]...),
			Languages:           languages[code],
			OfficialUseOnly:     officialUseOnly[code],
			RegionalLanguages:   append([]string{}, regional[code]...),
			BlockedLanguages:    append([]string{}, blocked[code]...),
			Currencies:          currencies[code],
			CallingCode:         callingCodes[code],
			BlockedCallingCodes: append([]string{}, blockedCodes[code]...),
			Borders:             append([]string{}, borders[code]...),
			BlockedBorders:      append([]string{}, blockedBorders[code]...),
			FlagKey:             flagKey(code),
			Lookalikes:          append([]string{}, lookalikes[code]...),
		})
	}
	ds := country.Dataset{Countries: countries, Labels: b.labels(countries)}
	validate(ds, &b.p)
	return ds, b.p
}

// labels returns the labels of the countries' attribute codes and the continents.
func (b *builder) labels(countries []country.Country) country.Labels {
	labels := country.Labels{Languages: map[string]country.LanguageLabel{}, Currencies: map[string]country.CurrencyLabel{}, Regions: maps.Clone(regionLabels)}
	languageLabel := func(owner, code string) {
		n := b.src.languageNames[code]
		if n.De == "" || n.En == "" {
			b.p.add("%s: language code %s lacks a German or English CLDR name %+v", owner, code, n)
		}
		if yearRangeRe.MatchString(n.De) || yearRangeRe.MatchString(n.En) {
			b.p.add("%s: language code %s is withdrawn, its CLDR name is %+v", owner, code, n)
		}
		labels.Languages[code] = country.LanguageLabel{Names: n}
	}
	for _, code := range slices.Sorted(maps.Keys(b.src.regional)) {
		languageLabel(regionalPath, code)
	}
	for _, c := range countries {
		for _, code := range c.Languages {
			languageLabel(c.Code, code)
		}
		for _, code := range c.Currencies {
			u, ok := b.src.currencyUnits[code]
			if !ok {
				b.p.add("%s: currency code %s has no entry in %s", c.Code, code, currencyUnitsPath)
			}
			labels.Currencies[code] = u
		}
	}
	b.languageLabels(labels.Languages)
	b.languageFamilies(labels.Languages)
	b.checkCurrencyUnits(labels.Currencies)
	return labels
}

// checkCurrencyUnits reports each currency unit with an empty field or no pool country using it.
func (b *builder) checkCurrencyUnits(used map[string]country.CurrencyLabel) {
	for _, code := range slices.Sorted(maps.Keys(b.src.currencyUnits)) {
		u := b.src.currencyUnits[code]
		if u.De == "" || u.En == "" || u.Family == "" {
			b.p.add("%s %s: de, en or family is empty in %+v", currencyUnitsPath, code, u)
		}
		if _, ok := used[code]; !ok {
			b.p.add("%s %s: no pool country uses it", currencyUnitsPath, code)
		}
	}
}

// flagKey returns the key that names a country's flag file, from its upper-case alpha-2 code.
// The key hides the code from casual inspection only: anyone who knows the scheme reverses it.
func flagKey(code string) string {
	sum := sha256.Sum256([]byte("wtf-flag:" + code))
	return hex.EncodeToString(sum[:])[:10]
}

// buildPool returns the sorted pool: UN members after the unMember overrides, plus poolAdditions.
func (b *builder) buildPool() []string {
	o := b.src.overrides
	unMember := b.unMembers()
	var pool []string
	for code, member := range unMember {
		if member {
			pool = append(pool, code)
		}
	}
	if len(pool) != wantUNMembers {
		b.p.add("UN member count is %d, want %d", len(pool), wantUNMembers)
	}

	add := o.PoolAdditions
	requireReason(&b.p, "poolAdditions", add.Reason)
	for i, code := range add.Codes {
		_, known := b.byCode[code]
		switch {
		case !known:
			b.p.add("poolAdditions %s: not a mledoze code", code)
		case unMember[code]:
			b.p.add("poolAdditions %s: already a UN member", code)
		case slices.Contains(add.Codes[:i], code):
			b.p.add("poolAdditions %s: listed twice", code)
		default:
			pool = append(pool, code)
		}
	}
	slices.Sort(pool)
	if len(pool) != wantPool {
		b.p.add("pool count is %d, want %d", len(pool), wantPool)
	}
	return pool
}

// unMembers returns each mledoze code's UN membership after the unMember overrides.
func (b *builder) unMembers() map[string]bool {
	unMember := map[string]bool{}
	for code, c := range b.byCode {
		unMember[code] = c.UNMember
	}
	ov := b.src.overrides.UNMember
	for _, code := range slices.Sorted(maps.Keys(ov)) {
		requireReason(&b.p, "unMember "+code, ov[code].Reason)
		c, ok := b.byCode[code]
		switch {
		case !ok:
			b.p.add("unMember %s: not a mledoze code", code)
		case ov[code].Value == nil:
			b.p.add("unMember %s: no value", code)
		case *ov[code].Value == c.UNMember:
			b.p.add("unMember %s: equals the source value %t", code, c.UNMember)
		default:
			unMember[code] = *ov[code].Value
		}
	}
	return unMember
}

// countryNames takes English from mledoze and German from CLDR, then applies countryNames.
func (b *builder) countryNames() map[string]country.Names {
	names := make(map[string]country.Names, len(b.pool))
	for _, code := range b.pool {
		names[code] = country.Names{De: b.src.germanNames[code], En: b.byCode[code].Name.Common}
	}
	ov := b.src.overrides.CountryNames
	for _, code := range slices.Sorted(maps.Keys(ov)) {
		if !b.inPool(code) {
			b.p.add("countryNames %s: not a pool code", code)
			continue
		}
		names[code] = applyLabels(&b.p, "countryNames "+code, names[code], ov[code])
	}
	ex := b.src.overrides.NameExceptions.CountryNames
	for _, code := range slices.Sorted(maps.Keys(ex)) {
		name := "nameExceptions.countryNames " + code
		requireReason(&b.p, name, ex[code].Reason)
		if _, overridden := ov[code]; !b.inPool(code) || overridden {
			b.p.add("%s: not a pool code, or a countryNames override replaces the name it keeps", name)
		}
	}
	return names
}

// lookalikes validates the curated pairs and returns each code's partners, sorted.
func (b *builder) lookalikes() map[string][]string {
	partners := map[string][]string{}
	seen := map[[2]string]bool{}
	for _, l := range b.src.overrides.Lookalikes {
		name := fmt.Sprintf("lookalikes %v", l.Pair)
		requireReason(&b.p, name, l.Reason)
		if len(l.Pair) != 2 {
			b.p.add("%s: a pair holds 2 codes", name)
			continue
		}
		x, y := l.Pair[0], l.Pair[1]
		switch {
		case !b.inPool(x) || !b.inPool(y):
			b.p.add("%s: not two pool codes", name)
		case x >= y:
			b.p.add("%s: codes must be distinct and ascending", name)
		case seen[[2]string{x, y}]:
			b.p.add("%s: listed twice", name)
		default:
			seen[[2]string{x, y}] = true
			partners[x] = append(partners[x], y)
			partners[y] = append(partners[y], x)
		}
	}
	for _, list := range partners {
		slices.Sort(list)
	}
	return partners
}

// otherRegions validates the curated second regions and returns each code's, sorted.
func (b *builder) otherRegions() map[string][]string {
	out := map[string][]string{}
	ov := b.src.overrides.OtherRegions
	for _, code := range slices.Sorted(maps.Keys(ov)) {
		o, name := ov[code], "otherRegions "+code
		requireReason(&b.p, name, o.Reason)
		if o.Source != "" {
			requireSource(&b.p, name, o.Source)
		}
		if !b.inPool(code) {
			b.p.add("%s: not a pool code", name)
			continue
		}
		if len(o.Regions) == 0 {
			b.p.add("%s: names no region", name)
		}
		for i, r := range o.Regions {
			switch {
			case regionLabels[r] == country.Names{}:
				b.p.add("%s: region %q is not one of %v", name, r, slices.Sorted(maps.Keys(regionLabels)))
			case r == b.byCode[code].Region:
				b.p.add("%s: %s equals the source region", name, r)
			case slices.Contains(o.Regions[:i], r):
				b.p.add("%s: %s listed twice", name, r)
			default:
				out[code] = append(out[code], r)
			}
		}
		slices.Sort(out[code])
	}
	return out
}
