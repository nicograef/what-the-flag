package quiz

import (
	"errors"
	"maps"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/nicograef/what-the-flag/internal/country"
)

// newRand is the fixed random source of the core's tests.
func newRand(seed uint64) *rand.Rand {
	return rand.New(rand.NewPCG(seed, seed)) //nolint:gosec // G404: a seeded test source, no secret depends on it.
}

// sharedPool serves the real catalogue without cloning the pool per call, which dominates TestGenerate's time.
// Generate never writes to the pool it gets.
type sharedPool struct {
	*country.Catalogue
	pool []country.Country
}

func (s sharedPool) Pool() []country.Country { return s.pool }

func TestGenerate(t *testing.T) {
	s := newSpace(realCatalogue(t))
	const runs, shards = 200, 8
	// Each shard writes only its own entries, which are read once the group has returned.
	nots := make([]int, shards)
	asked := make([]map[string]bool, shards)
	// The group returns once every parallel shard has finished.
	t.Run("runs", func(t *testing.T) {
		for shard := range uint64(shards) {
			asked[shard] = map[string]bool{}
			t.Run("", func(t *testing.T) {
				t.Parallel()
				for seed := shard; seed < runs; seed += shards {
					nots[shard] += checkRun(t, s, seed, asked[shard])
				}
			})
		}
	})
	if slices.Max(nots) == 0 {
		t.Error("no NOT question was asked")
	}
	// The owner ruled that level 10 still asks many types: every type of its window.
	for _, ty := range window(maxLevel) {
		if !slices.ContainsFunc(asked, func(m map[string]bool) bool { return m[ty.ID()] }) {
			t.Errorf("level %d never asks %s", maxLevel, ty.ID())
		}
	}
	t.Run("five-country catalogue", fiveCountries)
}

// partialFirst holds, by code, the pool countries that fewer than all three level 1 types can ask about, and how
// many of them can. FR lies in four of five continents, so name_region never fits it.
var partialFirst = map[string]int{"FR": 2}

// TestFirstQuestion pins the draw of a run's first question over seeded runs. The draw is type first, so a
// country's first-target share is proportional to the level 1 types that can ask about it. A country all three fit
// is the first target within 0.6 to 1.4 times its fair share, as the owner ruled. Each tier-1 type is the first type
// in about 1/3 of runs, as the level 1 window holds them at equal weight.
func TestFirstQuestion(t *testing.T) {
	cat := realCatalogue(t)
	if partial := partialLevelOne(cat); !maps.Equal(partial, partialFirst) {
		t.Errorf("countries fewer than three level 1 types fit: %v, want %v", partial, partialFirst)
	}
	const perCountry = 200
	draws := perCountry * len(cat.pool)
	counts := map[string]int{}
	types := map[string]int{}
	for seed := range uint64(draws) {
		q, err := Generate(cat, nil, newRand(seed))
		if err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}
		counts[q.Target]++
		types[q.Type.ID()]++
	}
	for i := range cat.pool {
		code := cat.pool[i].Code
		low, high := perCountry*6/10, perCountry*14/10
		if _, ok := partialFirst[code]; ok {
			// France's expected share is 2/3 of fair, below the 0.6 floor the others keep, as the continent question
			// cannot ask about it: expected 200·2/3 ≈ 133 with sd about 11.5.
			low, high = perCountry*45/100, perCountry*90/100
		}
		if counts[code] < low || counts[code] > high {
			t.Errorf("%s is the first target %d times in %d runs, want %d to %d", code, counts[code], draws, low, high)
		}
	}
	if len(types) != 3 {
		t.Errorf("first types %v, want the three tier-1 types", types)
	}
	for id, n := range types {
		if share := float64(n) / float64(draws); share < 0.30 || share > 0.37 {
			t.Errorf("%s is the first type in %.3f of runs, want 0.30 to 0.37", id, share)
		}
	}
}

// partialLevelOne returns, by code, the pool countries that fewer than all three level 1 types can ask about, and
// how many of them can.
func partialLevelOne(cat sharedPool) map[string]int {
	fit := map[string]int{}
	for _, ty := range window(1) {
		for i := range cat.pool {
			c := &cat.pool[i]
			if slices.ContainsFunc(targetCases(cat, cat.pool, ty, c), func(k Case) bool {
				_, ok := draw(cat, cat.pool, k, 1, nil, newRand(0))
				return ok
			}) {
				fit[c.Code]++
			}
		}
	}
	partial := map[string]int{}
	for i := range cat.pool {
		if n := fit[cat.pool[i].Code]; n < 3 {
			partial[cat.pool[i].Code] = n
		}
	}
	return partial
}

func TestLevel(t *testing.T) {
	for _, tt := range []struct{ position, want int }{{0, 1}, {4, 1}, {5, 2}, {44, 9}, {45, 10}, {500, 10}} {
		if got := levelAt(tt.position); got != tt.want {
			t.Errorf("levelAt(%d) = %d, want %d", tt.position, got, tt.want)
		}
	}
}

// levelTiers holds, per level from 1, the lowest and highest type tier of its window.
var levelTiers = [...][2]int{{1, 1}, {1, 2}, {1, 3}, {1, 4}, {1, 5}, {2, 6}, {3, 7}, {4, 8}, {5, 9}, {4, 10}}

// TestWindow pins levelTiers to window: its lowest and highest tier per level, every type of those tiers included.
func TestWindow(t *testing.T) {
	for level := 1; level <= maxLevel; level++ {
		tiers := levelTiers[level-1]
		var want []QuestionType
		for _, ty := range Types {
			if ty.Tier >= tiers[0] && ty.Tier <= tiers[1] {
				want = append(want, ty)
			}
		}
		if got := window(level); !slices.Equal(got, want) {
			t.Errorf("level %d: window %v, want the types of tiers %v", level, got, tiers)
		}
	}
}

// TestFirstLevels pins the owner's rulings on the level a kind of type first appears at.
func TestFirstLevels(t *testing.T) {
	has := func(a Attr) func(QuestionType) bool {
		return func(ty QuestionType) bool { return ty.Prompt == a || ty.Answer == a }
	}
	for _, tt := range []struct {
		kind  string
		is    func(QuestionType) bool
		first int
	}{
		{"chain", func(ty QuestionType) bool { return ty.Prompt != AttrName && ty.Answer != AttrName }, 3},
		{"neighbour", has(AttrNeighbour), 3},
		{"calling-code", has(AttrCallingCode), 7},
		{"regional-language", has(AttrRegionalLanguage), 8},
	} {
		for level := 1; level <= maxLevel; level++ {
			if asks := slices.ContainsFunc(window(level), tt.is); asks != (level >= tt.first) {
				t.Errorf("level %d: window asks a %s type = %t, want %t", level, tt.kind, asks, level >= tt.first)
			}
		}
	}
}

// TestTiers pins the tier table the owner approved: subject rank, plus 2 for a chain, plus 1 for NOT.
func TestTiers(t *testing.T) {
	want := map[string]int{
		"flag_name": 1, "name_flag": 1, "name_region": 1,
		"name_capital": 2, "capital_name": 2, "region_not_name": 2,
		"name_neighbour": 3, "flag_region": 3,
		"name_language": 4, "name_not_neighbour": 4, "capital_region": 4, "flag_capital": 4, "capital_flag": 4,
		"name_currency": 5, "currency_name": 5, "name_not_language": 5, "capital_neighbour": 5,
		"currency_not_name": 6, "flag_language": 6, "capital_language": 6, "capital_not_neighbour": 6,
		"name_calling_code": 7, "calling_code_name": 7, "flag_currency": 7, "capital_currency": 7,
		"regional_language_name": 8, "calling_code_capital": 9, "calling_code_neighbour": 9,
		"calling_code_not_neighbour": 10,
	}
	got := map[string]int{}
	for _, ty := range Types {
		got[ty.ID()] = ty.Tier
	}
	if !maps.Equal(got, want) {
		t.Errorf("tiers = %v, want %v", got, want)
	}
}

func TestTypeWeight(t *testing.T) {
	for _, tt := range []struct{ level, tier, want int }{
		{1, 1, 3}, {1, 2, 2}, {1, 3, 1}, {1, 5, 1},
		{5, 3, 1}, {5, 4, 2}, {5, 5, 3}, {5, 6, 2}, {5, 7, 1},
		{9, 9, 3}, {9, 8, 2}, {9, 10, 2}, {9, 7, 1},
		{10, 10, 1}, {10, 9, 1}, {10, 6, 1},
	} {
		if got := typeWeight(QuestionType{Tier: tt.tier}, tt.level); got != tt.want {
			t.Errorf("typeWeight(tier %d, level %d) = %d, want %d", tt.tier, tt.level, got, tt.want)
		}
	}
}

// checkRun generates one cycle of a run's questions from position 0 and checks each against the question rules,
// its level's type window, the variety rules and the order of the candidate groups, then that the next cycle starts
// with another target. While more than 20 targets remain, it records the types asked at maxLevel in asked and
// returns the number of NOT questions.
func checkRun(t *testing.T, s space, seed uint64, asked map[string]bool) int {
	t.Helper()
	pool := s.cat.pool
	rnd := newRand(seed)
	used := map[string]bool{}
	stored := make([]Question, 0, len(pool))
	nots := 0
	for position := range pool {
		level := min(10, 1+position/5)
		q, err := Generate(s.cat, stored, rnd)
		if err != nil {
			t.Fatalf("seed %d position %d: %v", seed, position, err)
		}
		fail := func(format string, args ...any) {
			t.Helper()
			t.Fatalf("seed %d position %d %+v: "+format, append([]any{seed, position, q}, args...)...)
		}
		if used[q.Target] {
			fail("target repeats")
		}
		if len(pool)-len(used) > 20 {
			checkVariety(fail, stored, q, level)
			if level == maxLevel {
				asked[q.Type.ID()] = true
			}
			if q.Type.Not {
				nots++
			}
		}
		used[q.Target] = true
		stored = append(stored, q)
		if p := s.problems(q); len(p) > 0 {
			fail("%s", strings.Join(p, "; "))
		}
		if q.Type.Answer.identifiesCountry() {
			s.checkDistractors(fail, q, level)
		}
	}
	q, err := Generate(s.cat, stored, rnd)
	if err != nil {
		t.Fatalf("seed %d position %d: %v", seed, len(pool), err)
	}
	if q.Target == stored[len(pool)-1].Target {
		t.Fatalf("seed %d position %d: target %s repeats back to back across cycles", seed, len(pool), q.Target)
	}
	return nots
}

// checkVariety checks q, asked after stored at level, against its level's type window and the variety rules.
func checkVariety(fail func(string, ...any), stored []Question, q Question, level int) {
	position := len(stored)
	if tiers := levelTiers[level-1]; q.Type.Tier < tiers[0] || q.Type.Tier > tiers[1] {
		fail("tier %d outside the level %d window %v", q.Type.Tier, level, tiers)
	}
	if position > 0 && q.Type == stored[position-1].Type {
		fail("type %s twice in a row", q.Type.ID())
	}
	if q.Type.Not {
		checkNotSpacing(fail, stored, q, level)
	}
	if a := q.Type.Answer; a == AttrLanguage || a == AttrCurrency {
		for _, p := range stored[max(0, position-7):] {
			if p.Type.Answer == a && p.Options[p.Correct] == q.Options[q.Correct] {
				fail("%s is the correct answer twice within 8 positions", q.Options[q.Correct])
			}
		}
	}
}

// checkNotSpacing checks a NOT question q, asked after stored at level, against the NOT spacing rules.
func checkNotSpacing(fail func(string, ...any), stored []Question, q Question, level int) {
	position := len(stored)
	if position > 0 && stored[position-1].Type.Not {
		fail("%s follows a NOT question", q.Type.ID())
	}
	n := 1
	for _, p := range stored[max(0, position-4):] {
		if p.Type.Not {
			n++
		}
	}
	if want := map[bool]int{true: 2, false: 1}[level == maxLevel]; level < 5 || n > want {
		fail("%d NOT questions within five positions at level %d", n, level)
	}
}

// expectedGroup ranks a country as a distractor for target: the target's continent at levels 1 to 3 or its
// subregion from level 4, the continent, then the rest, with a small continent's countries counted as the rest.
func expectedGroup(target *country.Country, level int, small bool) func(*country.Country) int {
	return func(c *country.Country) int {
		switch {
		case small || c.Region != target.Region:
			return 2
		case level <= 3, c.Subregion == target.Subregion:
			return 0
		}
		return 1
	}
}

// checkDistractors checks that q, asked at level with a country as its answer, draws its wrong options group by
// group; a continent under eight countries counts as the rest.
func (s space) checkDistractors(fail func(string, ...any), q Question, level int) {
	target := s.byCode[q.Target]
	group := expectedGroup(target, level, s.regionSize(target.Region) < 8)
	qc := Case{Type: q.Type, Target: q.Target, Prompt: q.Prompt}
	if q.Type.Not {
		s.checkNotDistractors(fail, q, qc, group)
		return
	}
	// A distractor may come from a later group only when every country of an earlier one
	// is an option, is defensible or clashes with an option.
	def := s.defensible(qc)
	flag := q.Type.Prompt == AttrFlag || q.Type.Answer == AttrFlag
	clashes := func(c *country.Country) bool {
		return def[c.Code] || slices.ContainsFunc(q.Options[:], func(o string) bool {
			l, ol := answerText(c, q.Type.Answer), s.text(q.Type.Answer, o)
			return l.De == ol.De || l.En == ol.En || (flag && slices.Contains(s.byCode[o].Lookalikes, c.Code))
		})
	}
	for i, o := range q.Options {
		if i == q.Correct {
			continue
		}
		og := group(s.byCode[o])
		for j := range s.cat.pool {
			c := &s.cat.pool[j]
			if cg := group(c); cg < og && !slices.Contains(q.Options[:], c.Code) && !clashes(c) {
				fail("option %s is in group %d, though %s of group %d fits", o, og, c.Code, cg)
			}
		}
	}
}

func (s space) regionSize(region string) int {
	n := 0
	for i := range s.cat.pool {
		if s.cat.pool[i].Region == region {
			n++
		}
	}
	return n
}

// checkNotDistractors checks that a NOT question's wrong options come from the true set group by group.
func (s space) checkNotDistractors(fail func(string, ...any), q Question, qc Case, group func(*country.Country) int) {
	for i, o := range q.Options {
		for j := range s.cat.pool {
			c := &s.cat.pool[j]
			if i != q.Correct && s.holds(qc, c.Code) && group(c) < group(s.byCode[o]) && !slices.Contains(q.Options[:], c.Code) {
				fail("wrong option %s is in group %d, though %s of group %d holds", o, group(s.byCode[o]), c.Code, group(c))
			}
		}
	}
}

// fakeCatalogue is a literal pool whose labels and families are their codes.
type fakeCatalogue []country.Country

func (f fakeCatalogue) Pool() []country.Country { return slices.Clone(f) }

func (f fakeCatalogue) Label(_ country.LabelKind, code string) (country.Names, bool) {
	return country.Names{De: code, En: code}, true
}

func (f fakeCatalogue) Family(_ country.LabelKind, code string) string { return code }

// fivePool is a catalogue of AA to EE in the given regions; AA's flag looks like every other.
func fivePool(regions ...string) fakeCatalogue {
	codes := []string{"AA", "BB", "CC", "DD", "EE"}
	cat := make(fakeCatalogue, 0, len(codes))
	for i, code := range codes {
		c := country.Country{
			Code:       code,
			Name:       country.Names{De: "N" + code, En: "N" + code},
			Capital:    country.Names{De: "C" + code, En: "C" + code},
			Region:     regions[i],
			Languages:  []string{"l" + code},
			Currencies: []string{"c" + code},
			FlagKey:    "f" + code,
		}
		if code == "AA" {
			c.Lookalikes = []string{"BB", "CC", "DD", "EE"}
		}
		cat = append(cat, c)
	}
	return cat
}

// askedQuestions stores a question per code, of a type no five-pool country has, so no variety rule touches the
// draw.
func askedQuestions(t *testing.T, codes ...string) []Question {
	t.Helper()
	stored := make([]Question, len(codes))
	for i, code := range codes {
		stored[i] = Question{Type: typeOf(t, "calling_code_neighbour"), Target: code}
	}
	return stored
}

// regionalPool keeps only AA's regional language, whose type lies beyond the level 1 window. It has two
// continents, so no region type fits, gives AA's name and capital a shared word, so no name-capital type fits,
// and has no currency; AA's look-alikes rule out every flag type.
func regionalPool() fakeCatalogue {
	cat := fivePool("R1", "R2", "R1", "R2", "R1")
	cat[0].Capital = country.Names{De: "NAA Stadt", En: "NAA City"}
	for i := range cat {
		cat[i].Currencies = nil
		cat[i].Languages = nil
	}
	cat[0].RegionalLanguages = []string{"rAA"}
	return cat
}

// fiveCountries pins the target cycle, the fallbacks and errPoolTooSmall on a literal pool.
func fiveCountries(t *testing.T) {
	others := askedQuestions(t, "BB", "CC", "DD", "EE")
	levelTwo := askedQuestions(t, "BB", "CC", "DD", "EE", "BB")
	// repeated follows a name_region question; AA's look-alikes leave the level 1 window only name_region.
	repeated := askedQuestions(t, "BB", "CC", "DD", "EE")
	repeated[3].Type = typeOf(t, "name_region")
	// notFirst leaves the level 2 window only region_not_name, as AA alone lies outside R1; regional_language_name
	// fits beyond the window. levelTwo asks BB again, so AA stays the one unused target at position 5.
	notFirst := regionalPool()
	for i := range notFirst {
		notFirst[i].Region = "R1"
	}
	notFirst[0].Region = "R2"
	three := fivePool("R1", "R2", "R3", "R4", "R5")[:3]
	// AA's look-alikes must stay inside the pool, as the importer guarantees; DD and EE are cut off.
	three[0].Lookalikes = []string{"BB", "CC"}
	tests := []struct {
		name    string
		cat     fakeCatalogue
		stored  []Question
		want    func(Question) bool
		wantErr error
	}{
		{"every country used, so a new cycle starts without the last target", fivePool("R1", "R2", "R3", "R4", "R5"),
			askedQuestions(t, "AA", "BB", "CC", "DD", "EE"), func(q Question) bool { return q.Target != "EE" }, nil},
		{"a cycle in progress asks only its unused countries", fivePool("R1", "R2", "R3", "R4", "R5"),
			askedQuestions(t, "AA", "BB", "CC", "DD", "EE", "BB", "DD", "AA", "EE"), func(q Question) bool { return q.Target == "CC" }, nil},
		{"look-alike flags fall back to a type without a flag", fivePool("R1", "R2", "R3", "R4", "R5"), others,
			func(q Question) bool { return !flagType(q.Type) }, nil},
		{"no other window type fits, so the type repeats", fivePool("R1", "R2", "R3", "R4", "R5"), repeated,
			func(q Question) bool { return q.Type.ID() == "name_region" }, nil},
		{"no window type fits, so any type does", regionalPool(), others,
			func(q Question) bool { return q.Type.ID() == "regional_language_name" }, nil},
		{"a level without NOT questions asks beyond its window first", notFirst, levelTwo,
			func(q Question) bool { return q.Type.ID() == "regional_language_name" }, nil},
		{"no type has three distractors", three, askedQuestions(t, "BB", "CC"), nil, errPoolTooSmall},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for seed := range uint64(20) {
				q, err := Generate(tt.cat, tt.stored, newRand(seed))
				if !errors.Is(err, tt.wantErr) || (err == nil && !tt.want(q)) {
					t.Fatalf("seed %d: Generate = %+v, %v; want err %v", seed, q, err, tt.wantErr)
				}
			}
		})
	}
	t.Run("three cycles ask each country once per cycle", threeCycles)
}

// threeCycles pins that three cycles on a five-country pool ask each country once per cycle, never back to back.
func threeCycles(t *testing.T) {
	cat := fivePool("R1", "R2", "R3", "R4", "R5")
	for seed := range uint64(20) {
		rnd := newRand(seed)
		stored := make([]Question, 0, 3*len(cat))
		for range 3 * len(cat) {
			q, err := Generate(cat, stored, rnd)
			if err != nil {
				t.Fatalf("seed %d position %d: %v", seed, len(stored), err)
			}
			stored = append(stored, q)
		}
		checkCycles(t, seed, stored, len(cat))
	}
}

// checkCycles checks that each cycle of n questions in stored asks AA to EE once, and no target repeats back to back.
func checkCycles(t *testing.T, seed uint64, stored []Question, n int) {
	t.Helper()
	for c := range len(stored) / n {
		var targets []string
		for _, q := range stored[c*n : (c+1)*n] {
			targets = append(targets, q.Target)
		}
		slices.Sort(targets)
		if !slices.Equal(targets, []string{"AA", "BB", "CC", "DD", "EE"}) {
			t.Fatalf("seed %d cycle %d: targets %v, want AA to EE once each", seed, c, targets)
		}
	}
	for i := 1; i < len(stored); i++ {
		if stored[i].Target == stored[i-1].Target {
			t.Fatalf("seed %d position %d: target %s repeats back to back", seed, i, stored[i].Target)
		}
	}
}
