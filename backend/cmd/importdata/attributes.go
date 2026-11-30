package main

import (
	"fmt"
	"maps"
	"slices"
)

// codeLists returns each pool entry's sorted attribute codes: the source's, edited by the section's overrides.
func (b *builder) codeLists(section string, ov map[string]listOverride, source func(mledozeCountry) []string) map[string][]string {
	lists := make(map[string][]string, len(b.pool))
	for _, code := range b.pool {
		lists[code] = source(b.byCode[code])
	}
	for _, code := range slices.Sorted(maps.Keys(ov)) {
		o, name := ov[code], section+" "+code
		requireReason(&b.p, name, o.Reason)
		if o.Source != "" {
			requireSource(&b.p, name, o.Source)
		}
		if !b.inPool(code) {
			b.p.add("%s: not a pool code", name)
			continue
		}
		if len(o.Add) == 0 && len(o.Remove) == 0 {
			b.p.add("%s: adds and removes nothing", name)
		}
		lists[code] = b.editList(name, lists[code], o)
	}
	for _, code := range b.pool {
		list := lists[code]
		slices.Sort(list)
		list = slices.Compact(list)
		if len(list) == 0 {
			b.p.add("%s: no %s", code, section)
		}
		if list == nil {
			list = []string{}
		}
		lists[code] = list
	}
	return lists
}

// editList applies an override's removals, then its additions, to list.
func (b *builder) editList(name string, list []string, o listOverride) []string {
	for _, r := range o.Remove {
		i := slices.Index(list, r)
		if i < 0 {
			b.p.add("%s: removes %s, which %v does not hold", name, r, list)
			continue
		}
		list = slices.Delete(list, i, i+1)
	}
	for _, a := range o.Add {
		if slices.Contains(list, a) {
			b.p.add("%s: adds %s, which %v already holds", name, a, list)
			continue
		}
		list = append(list, a)
	}
	return list
}

// officialUseOnly validates the countries whose listed languages are only in official use.
func (b *builder) officialUseOnly() map[string]bool {
	out := map[string]bool{}
	ov := b.src.overrides.OfficialUseOnly
	for _, code := range slices.Sorted(maps.Keys(ov)) {
		name := "officialUseOnly " + code
		requireReason(&b.p, name, ov[code].Reason)
		requireSource(&b.p, name, ov[code].Source)
		if !b.inPool(code) {
			b.p.add("%s: not a pool code", name)
			continue
		}
		out[code] = true
	}
	return out
}

// callingCodes returns each pool code's calling code from mledoze idd and, for a country the callingCodes
// overrides exclude, its blocked codes instead. Root +1 and +7 stand alone, as NANP area codes and Russian
// zones are never shown; any other root takes its one suffix.
func (b *builder) callingCodes() (codes map[string]string, blocked map[string][]string) {
	codes, blocked = map[string]string{}, map[string][]string{}
	ov := b.src.overrides.CallingCodes
	for _, code := range b.pool {
		idd := b.byCode[code].IDD
		switch {
		case idd.Root == "+1" || idd.Root == "+7":
			codes[code] = idd.Root
		case idd.Root != "" && len(idd.Suffixes) == 1:
			codes[code] = idd.Root + idd.Suffixes[0]
		default:
			if _, ok := ov[code]; !ok {
				b.p.add("%s: idd %+v gives no calling code, and no callingCodes override covers it", code, idd)
			}
		}
	}
	for _, code := range slices.Sorted(maps.Keys(ov)) {
		o, name := ov[code], "callingCodes "+code
		requireReason(&b.p, name, o.Reason)
		requireSource(&b.p, name, o.Source)
		if !b.inPool(code) {
			b.p.add("%s: not a pool code", name)
			continue
		}
		if _, held := codes[code]; !held && len(o.Blocked) == 0 {
			b.p.add("%s: removes no code and blocks none", name)
		}
		delete(codes, code)
		blocked[code] = b.blockedCodes(name, o.Blocked)
	}
	b.checkBlockedCodes(codes, blocked)
	return codes, blocked
}

// checkBlockedCodes reports a blocked code no other pool country holds, as it would block nothing.
func (b *builder) checkBlockedCodes(codes map[string]string, blocked map[string][]string) {
	for _, code := range slices.Sorted(maps.Keys(blocked)) {
		for _, c := range blocked[code] {
			if !slices.ContainsFunc(b.pool, func(o string) bool { return o != code && codes[o] == c }) {
				b.p.add("callingCodes %s: blocked code %s is no other pool country's code", code, c)
			}
		}
	}
}

// blockedCodes returns an override's sorted blocked codes, each once.
func (b *builder) blockedCodes(name string, codes []string) []string {
	var out []string
	for i, c := range codes {
		if slices.Contains(codes[:i], c) {
			b.p.add("%s: blocks %s twice", name, c)
			continue
		}
		out = append(out, c)
	}
	slices.Sort(out)
	return out
}

// recognitionBlocked holds the countries whose every land border is blocked: whether the border exists depends on
// recognising the state, and no attribute's truth may depend on recognition.
var recognitionBlocked = []string{"PS", "XK"}

// borders returns each pool code's sorted borders and blocked borders: mledoze borders between pool countries,
// minus the remove overrides, with every border of a recognitionBlocked country and every blocked override moved
// to the blocked borders. It reports a border only one side lists.
func (b *builder) borders() (borders, blocked map[string][]string) {
	edges := b.mledozeBorders()
	ov := b.src.overrides.Borders
	for _, e := range ov.Remove {
		p, ok := b.overridePair("remove", e)
		if !ok {
			continue
		}
		if !edges[p] && !edges[[2]string{p[1], p[0]}] {
			b.p.add("borders.remove %v: mledoze lists no such border", e.Pair)
		}
		delete(edges, p)
		delete(edges, [2]string{p[1], p[0]})
	}
	for e := range edges {
		if !edges[[2]string{e[1], e[0]}] {
			b.p.add("%s: border %s is not listed back", e[0], e[1])
		}
	}
	blockedPairs := b.blockedBorderPairs(edges, ov.Blocked)
	borders, blocked = map[string][]string{}, map[string][]string{}
	for p := range blockedPairs {
		delete(edges, p)
		delete(edges, [2]string{p[1], p[0]})
		blocked[p[0]] = append(blocked[p[0]], p[1])
		blocked[p[1]] = append(blocked[p[1]], p[0])
	}
	for e := range edges {
		borders[e[0]] = append(borders[e[0]], e[1])
	}
	for _, m := range []map[string][]string{borders, blocked} {
		for _, list := range m {
			slices.Sort(list)
		}
	}
	return borders, blocked
}

// mledozeBorders returns the directed borders mledoze lists between pool countries.
func (b *builder) mledozeBorders() map[[2]string]bool {
	alpha2 := make(map[string]string, len(b.src.mledoze))
	for _, c := range b.src.mledoze {
		alpha2[c.Code3] = c.Code
	}
	edges := map[[2]string]bool{}
	for _, code := range b.pool {
		for _, a3 := range b.byCode[code].Borders {
			other, ok := alpha2[a3]
			switch {
			case !ok:
				b.p.add("%s: border %s is no mledoze code", code, a3)
			case b.inPool(other):
				edges[[2]string{code, other}] = true
			}
		}
	}
	return edges
}

// overridePair validates a borders override entry and returns its ascending pair.
func (b *builder) overridePair(section string, e borderPair) ([2]string, bool) {
	name := fmt.Sprintf("borders.%s %v", section, e.Pair)
	requireReason(&b.p, name, e.Reason)
	requireSource(&b.p, name, e.Source)
	switch {
	case len(e.Pair) != 2 || !b.inPool(e.Pair[0]) || !b.inPool(e.Pair[1]):
		b.p.add("%s: not two pool codes", name)
	case e.Pair[0] >= e.Pair[1]:
		b.p.add("%s: codes must be distinct and ascending", name)
	default:
		return [2]string{e.Pair[0], e.Pair[1]}, true
	}
	return [2]string{}, false
}

// blockedBorderPairs returns the ascending pairs of every border of a recognitionBlocked country and every
// blocked override.
func (b *builder) blockedBorderPairs(edges map[[2]string]bool, overrides []borderPair) map[[2]string]bool {
	blockedPairs := map[[2]string]bool{}
	for e := range edges {
		if slices.Contains(recognitionBlocked, e[0]) || slices.Contains(recognitionBlocked, e[1]) {
			blockedPairs[[2]string{min(e[0], e[1]), max(e[0], e[1])}] = true
		}
	}
	for _, e := range overrides {
		p, ok := b.overridePair("blocked", e)
		if !ok {
			continue
		}
		if blockedPairs[p] {
			b.p.add("borders.blocked %v: already blocked", e.Pair)
		}
		blockedPairs[p] = true
	}
	return blockedPairs
}
