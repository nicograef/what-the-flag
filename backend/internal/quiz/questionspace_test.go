package quiz

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/nicograef/what-the-flag/internal/country"
)

// realCatalogue returns the embedded catalogue through sharedPool.
func realCatalogue(t *testing.T) sharedPool {
	t.Helper()
	loaded, err := country.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	return sharedPool{loaded, loaded.Pool()}
}

// space checks cases and questions against the raw catalogue lists, independently of candidates().
// Nothing writes to it after newSpace, so parallel runs share it.
type space struct {
	cat    sharedPool
	byCode map[string]*country.Country
	def    map[Case]map[string]bool
}

func newSpace(cat sharedPool) space {
	byCode := make(map[string]*country.Country, len(cat.pool))
	for i := range cat.pool {
		byCode[cat.pool[i].Code] = &cat.pool[i]
	}
	s := space{cat: cat, byCode: byCode, def: map[Case]map[string]bool{}}
	for _, c := range Cases(cat) {
		s.def[c] = s.defensibleOf(c)
	}
	return s
}

// holds reports whether option holds c's relation: the true answer of a positive case, a wrong option of a NOT case.
func (s space) holds(c Case, option string) bool {
	if c.Type.Answer == AttrNeighbour {
		target := s.byCode[c.Target]
		return slices.Contains(target.Borders, option) && !namesShareWord(target, s.byCode[option])
	}
	// A value prompt asks for a country that holds it; any other prompt names the target.
	o := s.byCode[option]
	switch prompt := c.Type.Prompt; {
	case c.Type.Answer != AttrName:
	case prompt == AttrRegionalLanguage:
		return o != nil && slices.Contains(o.RegionalLanguages, c.Prompt)
	case prompt == AttrCallingCode:
		return o != nil && o.CallingCode == c.Prompt
	case prompt == AttrRegion:
		return o != nil && o.Region == c.Prompt && len(o.OtherRegions) == 0
	case prompt == AttrCurrency:
		return o != nil && s.paysWith(o, c.Prompt)
	}
	if c.Type.Answer.identifiesCountry() {
		return option == c.Target
	}
	return slices.Contains(values(s.byCode[c.Target], c.Type.Answer), option)
}

// defensible returns every option a player could defend as the answer of c.
func (s space) defensible(c Case) map[string]bool {
	if d, ok := s.def[c]; ok {
		return d
	}
	return s.defensibleOf(c)
}

func (s space) defensibleOf(c Case) map[string]bool {
	target := s.byCode[c.Target]
	a := c.Type.Answer
	out := map[string]bool{}
	add := func(vs ...string) {
		for _, v := range vs {
			out[v] = true
		}
	}
	flag := c.Type.Prompt == AttrFlag || c.Type.Answer == AttrFlag
	if a == AttrNeighbour {
		add(target.Code)
		add(target.Borders...)
		add(target.BlockedBorders...)
		for _, o := range s.cat.pool {
			if namesShareWord(target, &o) {
				add(o.Code)
			}
		}
		return out
	}
	if a.identifiesCountry() {
		if c.Type.Prompt.identifiesCountry() || a != AttrName {
			add(target.Code)
		}
		if c.Type.Prompt == AttrCurrency {
			unit := s.text(AttrCurrency, c.Prompt)
			family := s.cat.Family(country.LabelCurrency, c.Prompt)
			for _, o := range s.cat.pool {
				for _, own := range o.Currencies {
					if s.text(AttrCurrency, own) == unit || s.cat.Family(country.LabelCurrency, own) == family {
						add(o.Code)
					}
				}
			}
		}
		if c.Type.Prompt == AttrRegion {
			for _, o := range s.cat.pool {
				if o.Region == c.Prompt || slices.Contains(o.OtherRegions, c.Prompt) {
					add(o.Code)
				}
			}
		}
		if c.Type.Prompt == AttrCallingCode && a == AttrName {
			for _, o := range s.cat.pool {
				if o.CallingCode == c.Prompt || o.CallingCode == "" || slices.Contains(o.BlockedCallingCodes, c.Prompt) {
					add(o.Code)
				}
			}
		}
		if c.Type.Prompt == AttrRegionalLanguage {
			family := s.cat.Family(country.LabelLanguage, c.Prompt)
			holds := func(l string) bool {
				return l == c.Prompt || (family != "" && s.cat.Family(country.LabelLanguage, l) == family)
			}
			for _, o := range s.cat.pool {
				if slices.ContainsFunc(o.Languages, holds) || slices.ContainsFunc(o.RegionalLanguages, holds) || slices.ContainsFunc(o.BlockedLanguages, holds) {
					add(o.Code)
				}
			}
		}
		if flag {
			add(target.Lookalikes...)
		}
		return out
	}
	switch a {
	case AttrRegion:
		add(target.Region)
		add(target.OtherRegions...)
	case AttrLanguage:
		add(target.Languages...)
		add(target.RegionalLanguages...)
		add(target.BlockedLanguages...)
	case AttrCurrency:
		add(target.Currencies...)
	case AttrCallingCode:
		add(target.CallingCode)
	case AttrName, AttrFlag, AttrCapital, AttrRegionalLanguage, AttrNeighbour:
	}
	if c.Type.Prompt == AttrFlag {
		for _, code := range target.Lookalikes {
			add(values(s.byCode[code], a)...)
		}
	}
	kind := a.LabelKind()
	families := map[string]bool{}
	for v := range out {
		if f := s.cat.Family(kind, v); f != "" {
			families[f] = true
		}
	}
	for _, o := range s.cat.pool {
		if len(families) == 0 {
			break
		}
		lists := [][]string{o.Currencies}
		if a == AttrLanguage {
			lists = [][]string{o.Languages, o.RegionalLanguages, o.BlockedLanguages}
		}
		for _, list := range lists {
			for _, v := range list {
				if families[s.cat.Family(kind, v)] {
					add(v)
				}
			}
		}
	}
	return out
}

// paysWith reports whether every currency of o shows the unit label of code.
func (s space) paysWith(o *country.Country, code string) bool {
	unit := s.text(AttrCurrency, code)
	for _, own := range o.Currencies {
		if s.text(AttrCurrency, own) != unit {
			return false
		}
	}
	return len(o.Currencies) > 0
}

// text is what an option displays, empty when it has no label.
func (s space) text(a Attr, option string) country.Names {
	if a.identifiesCountry() || a == AttrNeighbour {
		if c := s.byCode[option]; c != nil {
			return answerText(c, a)
		}
		return country.Names{}
	}
	l, _ := s.cat.Label(a.LabelKind(), option)
	return l
}

// problems returns every rule q breaks.
func (s space) problems(q Question) []string {
	var out []string
	add := func(format string, args ...any) { out = append(out, fmt.Sprintf(format, args...)) }
	c := Case{Type: q.Type, Target: q.Target, Prompt: q.Prompt}
	if s.byCode[q.Target] == nil {
		return []string{fmt.Sprintf("target %q is no pool country", q.Target)}
	}
	if q.Type.PromptStored() != (q.Prompt != "") {
		add("prompt %q does not fit type %s", q.Prompt, q.Type.ID())
	}
	def := s.defensible(c)
	switch correct := q.Options[q.Correct]; {
	case !q.Type.Not && !s.holds(c, correct):
		add("correct option %s is not true", correct)
	case q.Type.Not && def[correct]:
		add("correct option %s of a NOT question is defensible", correct)
	}
	if namesCapital(q.Type) && nameCapitalShareWord(s.byCode[q.Target]) {
		add("type %s gives %s away: its name and capital share a word", q.Type.ID(), q.Target)
	}
	a := q.Type.Answer
	kind := a.LabelKind()
	flag := a.identifiesCountry() && (q.Type.Prompt == AttrFlag || q.Type.Answer == AttrFlag)
	for i, o := range q.Options {
		switch {
		case i == q.Correct:
		case !q.Type.Not && def[o]:
			add("wrong option %s is defensible", o)
		case q.Type.Not && !s.holds(c, o):
			add("wrong option %s of a NOT question does not hold", o)
		}
		l := s.text(a, o)
		if l.De == "" || l.En == "" {
			add("option %s lacks a de or en label", o)
		}
		for _, p := range q.Options[:i] {
			pl := s.text(a, p)
			if l.De == pl.De || l.En == pl.En {
				add("options %s and %s share a text", p, o)
			}
			if f := s.cat.Family(kind, o); f != "" && f == s.cat.Family(kind, p) {
				add("options %s and %s share family %s", p, o, f)
			}
			if flag && slices.Contains(s.byCode[o].Lookalikes, p) {
				add("options %s and %s are look-alikes", p, o)
			}
		}
	}
	return out
}

// namesCapital reports whether a type pairs a name with a capital, the types the giveaway rule covers.
func namesCapital(t QuestionType) bool {
	return (t.Prompt == AttrName && t.Answer == AttrCapital) || (t.Prompt == AttrCapital && t.Answer == AttrName)
}

// namesShareWord reports whether two countries' names share a word in de or en, words split at spaces and hyphens.
func namesShareWord(a, b *country.Country) bool {
	for _, n := range [][2]string{{a.Name.De, b.Name.De}, {a.Name.En, b.Name.En}} {
		other := strings.Fields(strings.ReplaceAll(n[1], "-", " "))
		for _, w := range strings.Fields(strings.ReplaceAll(n[0], "-", " ")) {
			if slices.Contains(other, w) {
				return true
			}
		}
	}
	return false
}

// nameCapitalShareWord reports whether c's name and capital share a word in de or en, words split at spaces and hyphens.
func nameCapitalShareWord(c *country.Country) bool {
	for _, n := range [][2]string{{c.Name.De, c.Capital.De}, {c.Name.En, c.Capital.En}} {
		capital := strings.Fields(strings.ReplaceAll(n[1], "-", " "))
		for _, w := range strings.Fields(strings.ReplaceAll(n[0], "-", " ")) {
			if slices.Contains(capital, w) {
				return true
			}
		}
	}
	return false
}

// typeOf returns the type with id.
func typeOf(t *testing.T, id string) QuestionType {
	t.Helper()
	i := slices.IndexFunc(Types, func(ty QuestionType) bool { return ty.ID() == id })
	if i < 0 {
		t.Fatalf("no type %s", id)
	}
	return Types[i]
}

func TestQuestionSpace(t *testing.T) {
	cat := realCatalogue(t)
	s := newSpace(cat)
	cases := Cases(cat)
	thin := map[string][]string{}
	var ineligible []string
	for _, c := range cases {
		name := fmt.Sprintf("%s %s [%s]", c.Type.ID(), c.Target, c.Prompt)
		if c.Type.Answer == AttrNeighbour && slices.Contains([]string{"XK", "PS", "TW"}, c.Target) {
			t.Errorf("%s: XK, PS and TW have no undisputed land border", name)
		}
		// A NOT currency case shows the first code of its unit and asks about a country that arguably pays with
		// no currency of that unit, on a continent where at least three countries pay with it.
		if c.Type.Prompt == AttrCurrency && c.Type.Not {
			target, unit := s.byCode[c.Target], s.text(AttrCurrency, c.Prompt)
			onContinent := 0
			for _, o := range cat.pool {
				if o.Region == target.Region && s.paysWith(&o, c.Prompt) {
					onContinent++
				}
				for _, own := range o.Currencies {
					if s.text(AttrCurrency, own) == unit && own < c.Prompt {
						t.Errorf("%s: %s of %s shows the same unit and sorts first", name, own, o.Code)
					}
				}
			}
			if s.defensible(c)[c.Target] || onContinent < 3 {
				t.Errorf("%s: target defensible %t, %d countries of its continent pay with the unit", name, s.defensible(c)[c.Target], onContinent)
			}
		}
		// A referring calling code names one country: exactly one holds it and none blocks it.
		if c.Type.Prompt == AttrCallingCode && c.Type.Answer != AttrName {
			var holders, blockers []string
			for _, o := range cat.pool {
				if o.CallingCode == c.Prompt {
					holders = append(holders, o.Code)
				}
				if slices.Contains(o.BlockedCallingCodes, c.Prompt) {
					blockers = append(blockers, o.Code)
				}
			}
			if !slices.Equal(holders, []string{c.Target}) || len(blockers) > 0 {
				t.Errorf("%s: prompt held by %v and blocked by %v, so it names no one country", name, holders, blockers)
			}
		}
		if f := s.byCode[c.Target].Fame; f > c.Type.FameCap {
			t.Errorf("%s: target fame %d beyond the fame cap %d", name, f, c.Type.FameCap)
		}
		sets := candidates(cat, cat.pool, c, c.Type.Tier)
		for _, v := range sets.True {
			if !s.holds(c, v) {
				t.Errorf("%s: true code %s does not hold", name, v)
			}
		}
		def := s.defensible(c)
		got := map[string]bool{}
		for _, v := range slices.Concat(sets.True, sets.Contested) {
			got[v] = true
		}
		if !maps.Equal(got, def) {
			t.Errorf("%s: true ∪ contested %v, want the defensible set %v", name, slices.Sorted(maps.Keys(got)), slices.Sorted(maps.Keys(def)))
		}
		n := 0
		for _, group := range sets.False {
			n += len(group)
			for _, v := range group {
				if def[v] {
					t.Errorf("%s: false candidate %s is defensible", name, v)
				}
			}
		}
		// Region types have five continents, so every case of theirs is thin.
		if n < 6 && c.Type.Answer != AttrRegion {
			thin[c.Type.ID()] = append(thin[c.Type.ID()], c.Target+c.Prompt)
		}
		q, ok := Draw(cat, c, c.Type.Tier, newRand(1))
		short := n < 3
		if c.Type.Not {
			short = len(sets.True) < 3 || (!c.Type.valuePrompt() && n == 0)
		}
		switch {
		case !ok && short:
			// Too few false candidates make a case ineligible; Generate then asks another type.
			ineligible = append(ineligible, strings.TrimSuffix(name, " []"))
			continue
		case !ok:
			t.Errorf("%s: no question, though %d true and %d false candidates remain", name, len(sets.True), n)
			continue
		}
		for _, p := range s.problems(q) {
			t.Errorf("%s: %+v: %s", name, q, p)
		}
	}
	t.Logf("%d cases", len(cases))
	if want := []string{"name_region FR", "flag_region FR", "flag_region ID", "capital_region FR"}; !slices.Equal(ineligible, want) {
		t.Errorf("ineligible cases %q, want %q", ineligible, want)
	}
	for _, id := range slices.Sorted(maps.Keys(thin)) {
		t.Logf("%s: %d cases with fewer than 6 candidates: %v", id, len(thin[id]), thin[id])
	}

	// The giveaway rule skips exactly the targets whose name and capital share a word, for both name-capital types.
	var giveaways []string
	for i := range cat.pool {
		if nameCapitalShareWord(&cat.pool[i]) {
			giveaways = append(giveaways, cat.pool[i].Code)
		}
	}
	wantGiveaways := []string{"AD", "CD", "CG", "CL", "DJ", "GT", "GW", "KW", "LU", "MC", "MX", "PA", "SG", "SM", "ST", "SV", "VA"}
	if !slices.Equal(giveaways, wantGiveaways) {
		t.Errorf("giveaway targets %q, want %q", giveaways, wantGiveaways)
	}
	present := map[string]bool{}
	for _, c := range cases {
		present[c.Type.ID()+" "+c.Target] = true
	}
	// Every type between subject and plain attribute asks every target but the giveaways.
	plain := []Attr{AttrName, AttrFlag, AttrCapital, AttrRegion, AttrLanguage, AttrCurrency}
	for _, ty := range Types {
		if !ty.Prompt.identifiesCountry() || !slices.Contains(plain, ty.Answer) || ty.FameCap < 3 {
			continue
		}
		for i := range cat.pool {
			code := cat.pool[i].Code
			has := present[ty.ID()+" "+code]
			skipped := namesCapital(ty) && slices.Contains(wantGiveaways, code)
			if has == skipped {
				t.Errorf("%s %s: case present %t, giveaway skip %t", ty.ID(), code, has, skipped)
			}
		}
	}

	// Each hand-built question breaks one rule, which the checker must report.
	flagName, nameRegion, nameLanguage := typeOf(t, "flag_name"), typeOf(t, "name_region"), typeOf(t, "name_language")
	nameCurrency, regional := typeOf(t, "name_currency"), typeOf(t, "regional_language_name")
	broken := []struct {
		name string
		q    Question
		want string
	}{
		{"correct option not true", Question{Type: flagName, Target: "DE", Options: [4]string{"FR", "IT", "ES", "PL"}}, "is not true"},
		{"other region offered", Question{Type: nameRegion, Target: "TR", Options: [4]string{"Asia", "Europe", "Africa", "Oceania"}}, "Europe is defensible"},
		{"blocked language offered", Question{Type: nameLanguage, Target: "IL", Options: [4]string{"he", "ar", "fr", "ru"}}, "ar is defensible"},
		{"country speaking the prompt offered", Question{Type: regional, Target: "DE", Prompt: "li", Options: [4]string{"DE", "NL", "FR", "IT"}}, "NL is defensible"},
		{"country speaking a language of the prompt's family offered", Question{Type: regional, Target: "UG", Prompt: "rw", Options: [4]string{"UG", "BI", "FR", "IT"}}, "BI is defensible"},
		{"look-alike offered", Question{Type: flagName, Target: "ID", Options: [4]string{"ID", "MC", "FR", "IT"}}, "MC is defensible"},
		{"two look-alikes", Question{Type: flagName, Target: "DE", Options: [4]string{"DE", "RO", "TD", "IT"}}, "are look-alikes"},
		{"repeated option", Question{Type: flagName, Target: "DE", Options: [4]string{"DE", "FR", "FR", "IT"}}, "share a text"},
		{"shared family", Question{Type: nameCurrency, Target: "DE", Options: [4]string{"EUR", "USD", "CAD", "JPY"}}, "share family"},
		{"unlabelled option", Question{Type: nameLanguage, Target: "DE", Options: [4]string{"de", "fr", "xx", "ru"}}, "lacks a de or en label"},
		{"giveaway target", Question{Type: typeOf(t, "name_capital"), Target: "SG", Options: [4]string{"SG", "MY", "TH", "VN"}}, "gives SG away"},
		{"prompt on a prompt-less type", Question{Type: flagName, Target: "DE", Prompt: "li", Options: [4]string{"DE", "FR", "IT", "ES"}}, "does not fit"},
		{"not option outside true set", Question{Type: typeOf(t, "region_not_name"), Target: "JP", Prompt: "Africa", Options: [4]string{"JP", "NG", "EG", "FR"}}, "FR of a NOT question does not hold"},
		{"neighbour sharing name word", Question{Type: typeOf(t, "name_neighbour"), Target: "CD", Options: [4]string{"AO", "CG", "FR", "DE"}}, "CG is defensible"},
		{"blocked border as option", Question{Type: typeOf(t, "name_neighbour"), Target: "AL", Options: [4]string{"GR", "XK", "FR", "DE"}}, "XK is defensible"},
		{"transcontinental not option", Question{Type: typeOf(t, "region_not_name"), Target: "JP", Prompt: "Europe", Options: [4]string{"JP", "CY", "FR", "DE"}}, "CY of a NOT question does not hold"},
		{"nanp holder as option", Question{Type: typeOf(t, "calling_code_name"), Target: "US", Prompt: "+1", Options: [4]string{"US", "CA", "MX", "BR"}}, "CA is defensible"},
	}
	for _, b := range broken {
		t.Run(b.name, func(t *testing.T) {
			got := s.problems(b.q)
			if !slices.ContainsFunc(got, func(p string) bool { return strings.Contains(p, b.want) }) {
				t.Errorf("problems %q lack %q", got, b.want)
			}
		})
	}
}
