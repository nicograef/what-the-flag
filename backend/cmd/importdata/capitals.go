package main

import (
	"maps"
	"slices"

	"github.com/nicograef/what-the-flag/internal/country"
)

type capitalSet struct {
	primary country.Names
	others  []country.Names
}

// capitals picks each pool entry's primary capital from its Wikidata rows, the extraCapitals and primaryCapitals.
func (b *builder) capitals() map[string]capitalSet {
	qidsOf, label := b.capitalRows()
	b.capitalOverrides(qidsOf, label)
	sets := b.capitalSets(qidsOf, label)
	b.checkOtherCapitals(sets)
	return sets
}

// capitalRows merges the extraCapitals into the Wikidata rows and returns each pool code's capitals and each capital's label.
func (b *builder) capitalRows() (qidsOf map[string][]string, label map[string]country.Names) {
	o := b.src.overrides
	qidsOf = map[string][]string{}
	label = map[string]country.Names{}
	rows := slices.Clone(b.src.capitals)
	for _, code := range slices.Sorted(maps.Keys(o.ExtraCapitals)) {
		e, name := o.ExtraCapitals[code], "extraCapitals "+code
		requireReason(&b.p, name, e.Reason)
		switch {
		case !b.inPool(code):
			b.p.add("%s: not a pool code", name)
		case e.QID == "" || e.De == "" || e.En == "":
			b.p.add("%s: qid, de or en is empty", name)
		case slices.ContainsFunc(b.src.capitals, func(r capitalRow) bool { return r.Code == code && r.QID == e.QID }):
			b.p.add("%s: %s is already a capital in %s", name, e.QID, capitalsPath)
		default:
			rows = append(rows, capitalRow{Code: code, QID: e.QID, Names: country.Names{De: e.De, En: e.En}})
		}
	}
	for _, r := range rows {
		if !b.inPool(r.Code) || r.QID == "" {
			continue
		}
		if slices.Contains(qidsOf[r.Code], r.QID) {
			b.p.add("%s: capital %s listed twice", r.Code, r.QID)
			continue
		}
		if prev, ok := label[r.QID]; ok && prev != r.Names {
			b.p.add("capital %s: labels differ between rows", r.QID)
		}
		qidsOf[r.Code] = append(qidsOf[r.Code], r.QID)
		label[r.QID] = r.Names
	}
	return qidsOf, label
}

// capitalOverrides applies the capitalLabels to label and checks the nameExceptions.capitalLabels and primaryCapitals.
func (b *builder) capitalOverrides(qidsOf map[string][]string, label map[string]country.Names) {
	o := b.src.overrides
	for _, qid := range slices.Sorted(maps.Keys(o.CapitalLabels)) {
		if _, ok := label[qid]; !ok {
			b.p.add("capitalLabels %s: not a capital of a pool code", qid)
			continue
		}
		label[qid] = applyLabels(&b.p, "capitalLabels "+qid, label[qid], o.CapitalLabels[qid])
	}

	for _, qid := range slices.Sorted(maps.Keys(o.NameExceptions.CapitalLabels)) {
		name := "nameExceptions.capitalLabels " + qid
		requireReason(&b.p, name, o.NameExceptions.CapitalLabels[qid].Reason)
		if _, ok := label[qid]; !ok {
			b.p.add("%s: not a capital of a pool code", name)
		}
		if _, overridden := o.CapitalLabels[qid]; overridden {
			b.p.add("%s: a capitalLabels override replaces the label it keeps", name)
		}
	}

	for _, code := range slices.Sorted(maps.Keys(o.PrimaryCapitals)) {
		pc := o.PrimaryCapitals[code]
		requireReason(&b.p, "primaryCapitals "+code, pc.Reason)
		switch {
		case !b.inPool(code):
			b.p.add("primaryCapitals %s: not a pool code", code)
		case !slices.Contains(qidsOf[code], pc.QID):
			b.p.add("primaryCapitals %s: %s is not one of its capitals %v", code, pc.QID, qidsOf[code])
		case len(qidsOf[code]) == 1:
			b.p.add("primaryCapitals %s: equals the source value, its only capital %s", code, pc.QID)
		}
	}
}

// capitalSets picks each pool code's primary capital and its others.
func (b *builder) capitalSets(qidsOf map[string][]string, label map[string]country.Names) map[string]capitalSet {
	o := b.src.overrides
	sets := make(map[string]capitalSet, len(b.pool))
	for _, code := range b.pool {
		qids := qidsOf[code]
		var primary string
		switch {
		case len(qids) == 0:
			b.p.add("%s: no capital in %s", code, capitalsPath)
			continue
		case len(qids) == 1:
			primary = qids[0]
		default:
			primary = o.PrimaryCapitals[code].QID
			if !slices.Contains(qids, primary) {
				b.p.add("%s: capitals %v need a primaryCapitals entry naming one of them", code, qids)
				continue
			}
		}
		set := capitalSet{primary: label[primary]}
		for _, qid := range qids {
			if qid != primary {
				set.others = append(set.others, label[qid])
			}
		}
		sets[code] = set
	}
	return sets
}

// checkOtherCapitals reports an other capital that is a second country's primary capital:
// a question about a primary capital must not have it as a true option.
func (b *builder) checkOtherCapitals(sets map[string]capitalSet) {
	primaryOf := map[country.Names]string{}
	for code, set := range sets {
		primaryOf[country.Names{De: set.primary.De}] = code
		primaryOf[country.Names{En: set.primary.En}] = code
	}
	for _, code := range b.pool {
		for _, other := range sets[code].others {
			if other.De == "" || other.En == "" {
				b.p.add("%s: other capital %+v lacks a label", code, other)
				continue
			}
			for _, k := range []country.Names{{De: other.De}, {En: other.En}} {
				if owner, ok := primaryOf[k]; ok {
					b.p.add("%s: other capital %q is the primary capital of %s", code, k.De+k.En, owner)
				}
			}
		}
	}
}
