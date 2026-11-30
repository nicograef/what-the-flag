package quiz

import (
	"errors"
	"slices"

	"github.com/nicograef/what-the-flag/internal/country"
)

// errPoolTooSmall means the catalogue cannot fill any type.
var errPoolTooSmall = errors.New("quiz: pool too small for any question type")

// maxLevel is the last level; the ladder stays there from position 45 on.
const maxLevel = 10

// levelAt is the difficulty level of a 0-based run position: one per five questions, from 1 to 10.
func levelAt(position int) int { return min(maxLevel, 1+position/5) }

// notMax is the most NOT questions a level allows among a position and the four before it.
func notMax(level int) int {
	switch {
	case level <= 4:
		return 0
	case level <= 9:
		return 1
	}
	return 2
}

// notSpan is the span of positions, the drawn one included, over which notMax counts.
const notSpan = 5

// windowSpan is the most type tiers a level's window holds below maxLevel.
const windowSpan = 5

// endlessLowTier is the lowest tier of the maxLevel window. It reaches below the five-tier span so the hardest
// tiers, calling codes above all, do not fill the endless level.
const endlessLowTier = 4

// window returns the types a level asks: the windowSpan tiers ending at the level, clipped at tier 1, so a tier
// first appears at the level of its number; maxLevel asks tiers endlessLowTier to maxTier.
func window(level int) []QuestionType {
	low := max(1, level-windowSpan+1)
	if level == maxLevel {
		low = endlessLowTier
	}
	high := min(maxTier, level)
	var types []QuestionType
	for _, t := range Types {
		if t.Tier >= low && t.Tier <= high {
			types = append(types, t)
		}
	}
	return types
}

// typeWeight is a type's draw weight at a level: 3 for the level's own tier, 2 one tier away, 1 further.
func typeWeight(t QuestionType, level int) int {
	// The endless last level weighs every type 1, so its hardest tiers do not crowd out the rest of its window.
	if level == maxLevel {
		return 1
	}
	return max(1, 3-abs(t.Tier-level))
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// weightedOrder returns types in a random order that draws each next type with its typeWeight at level.
func weightedOrder(types []QuestionType, level int, rnd Rand) []QuestionType {
	rest := slices.Clone(types)
	total := 0
	for _, t := range rest {
		total += typeWeight(t, level)
	}
	order := make([]QuestionType, 0, len(rest))
	for len(rest) > 0 {
		r := rnd.IntN(total)
		i := 0
		for r >= typeWeight(rest[i], level) {
			r -= typeWeight(rest[i], level)
			i++
		}
		total -= typeWeight(rest[i], level)
		order = append(order, rest[i])
		rest = slices.Delete(rest, i, i+1)
	}
	return order
}

// varietyWindow is the span of positions, the drawn one included, in which no language or currency is the correct answer twice.
const varietyWindow = 8

// varietyStep is one relaxation of the variety rules: the type to skip, the values a correct answer avoids
// and whether NOT types are skipped.
type varietyStep struct {
	skip    QuestionType
	avoid   map[string]bool
	skipNot bool
}

// Generate draws the question at position len(stored) of a run whose questions by position are stored.
// A pool country is the target at most once per cycle: a cycle ends once every pool country was a target, and the
// next cycle's first target is not the previous question's target.
// It orders the level's window by weightedOrder and takes the first type with an eligible unused target, then that
// target and one of its cases, each uniformly. When nothing fits it retries with every type. Each pass relaxes the variety
// rules in steps: no type twice in a row, no language or currency the correct answer twice within varietyWindow
// positions, and the NOT cap: no NOT question after a NOT question nor beyond the level's notMax within notSpan positions.
// A level whose notMax is 0 never relaxes the NOT cap within its window.
func Generate(cat Catalogue, stored []Question, rnd Rand) (Question, error) {
	pool := cat.Pool()
	unused := unusedTargets(pool, stored)
	level := levelAt(len(stored))
	steps := varietySteps(stored, level)
	for p, pass := range [][]QuestionType{window(level), Types} {
		for _, step := range steps {
			// A level without NOT questions keeps them out of its window; only the pass over every type may ask one.
			if p == 0 && notMax(level) == 0 && !step.skipNot {
				continue
			}
			for _, t := range weightedOrder(pass, level, rnd) {
				if t == step.skip || (step.skipNot && t.Not) {
					continue
				}
				if q, ok := drawType(cat, pool, t, unused, step, level, rnd); ok {
					return q, nil
				}
			}
		}
	}
	return Question{}, errPoolTooSmall
}

// unusedTargets returns the pool countries the next question may target: those not yet a target in the current
// cycle, and at a cycle start all but the previous question's target.
func unusedTargets(pool []country.Country, stored []Question) []*country.Country {
	used := cycleTargets(pool, stored)
	if len(stored) > 0 && len(used) == 0 {
		used[stored[len(stored)-1].Target] = true
	}
	unused := make([]*country.Country, 0, len(pool))
	for i := range pool {
		if !used[pool[i].Code] {
			unused = append(unused, &pool[i])
		}
	}
	return unused
}

// recentAnswers returns the language and currency correct answers of the varietyWindow positions before the next.
func recentAnswers(stored []Question) map[string]bool {
	recent := map[string]bool{}
	for _, q := range stored[max(0, len(stored)-varietyWindow+1):] {
		if q.Type.Answer == AttrLanguage || q.Type.Answer == AttrCurrency {
			recent[q.Options[q.Correct]] = true
		}
	}
	return recent
}

// varietySteps returns the next question's variety steps at level: all rules, then the value rule and the NOT cap,
// then the NOT cap, then none. A step that would retry the one before, because nothing more was skipped or
// avoided, is left out.
func varietySteps(stored []Question, level int) []varietyStep {
	position := len(stored)
	recent := recentAnswers(stored)
	var last QuestionType
	if position > 0 {
		last = stored[position-1].Type
	}
	nots := 0
	for _, q := range stored[max(0, position-notSpan+1):] {
		if q.Type.Not {
			nots++
		}
	}
	notCapped := nots >= notMax(level) || (position > 0 && last.Not)
	steps := []varietyStep{{last, recent, notCapped}}
	if position > 0 {
		steps = append(steps, varietyStep{avoid: recent, skipNot: notCapped})
	}
	if len(recent) > 0 {
		steps = append(steps, varietyStep{skipNot: notCapped})
	}
	if notCapped {
		steps = append(steps, varietyStep{})
	}
	return steps
}

// drawType draws a question of type t at level for a uniform eligible target of unused that step does not
// make stale, and one of its cases, also uniform.
func drawType(cat Catalogue, pool []country.Country, t QuestionType, unused []*country.Country, step varietyStep, level int, rnd Rand) (Question, bool) {
	targets := make([]*country.Country, 0, len(unused))
	for _, c := range unused {
		if eligible(t, c) && !stale(t, c, step.avoid) {
			targets = append(targets, c)
		}
	}
	// A target without a case, or whose case draws no question, leaves the list, and another is picked.
	for len(targets) > 0 {
		i := rnd.IntN(len(targets))
		if cases := targetCases(cat, pool, t, targets[i]); len(cases) > 0 {
			if q, ok := draw(cat, pool, cases[rnd.IntN(len(cases))], level, step.avoid, rnd); ok {
				return q, true
			}
		}
		targets[i] = targets[len(targets)-1]
		targets = targets[:len(targets)-1]
	}
	return Question{}, false
}

// cycleTargets returns the pool countries that were a target in the current cycle of stored; it is empty when
// the next question starts a cycle.
func cycleTargets(pool []country.Country, stored []Question) map[string]bool {
	inPool := make(map[string]bool, len(pool))
	for i := range pool {
		inPool[pool[i].Code] = true
	}
	used := make(map[string]bool, len(pool))
	for _, q := range stored {
		if inPool[q.Target] {
			used[q.Target] = true
		}
		if len(used) == len(pool) {
			clear(used)
		}
	}
	return used
}

// stale reports whether every value c has for t's answer is in avoid, the recent correct answers.
// A NOT question's correct answer is no value of c, so it is never stale.
func stale(t QuestionType, c *country.Country, avoid map[string]bool) bool {
	if t.Not {
		return false
	}
	vs := values(c, t.Answer)
	return len(avoid) > 0 && len(vs) > 0 && !slices.ContainsFunc(vs, func(v string) bool { return !avoid[v] })
}
