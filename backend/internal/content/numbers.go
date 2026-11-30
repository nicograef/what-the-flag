package content

import (
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/nicograef/what-the-flag/internal/country"
)

// separators returns a language's thousands and decimal separators.
func separators(lang string) (group, decimal string) {
	if lang == "de" {
		return ".", ","
	}
	return ",", "."
}

// FormatNumber renders v with the given decimals, thousands grouped: de "810.000" and "2,5", en "810,000" and "2.5".
func FormatNumber(lang string, v float64, decimals int) string {
	group, decimal := separators(lang)
	s := strconv.FormatFloat(math.Abs(v), 'f', decimals, 64)
	whole, frac, _ := strings.Cut(s, ".")
	var b strings.Builder
	if v < 0 {
		b.WriteByte('-')
	}
	for i, d := range whole {
		if i > 0 && (len(whole)-i)%3 == 0 {
			b.WriteString(group)
		}
		b.WriteRune(d)
	}
	if frac != "" {
		b.WriteString(decimal + frac)
	}
	return b.String()
}

// number is one number a text shows: its value, the unit of its shown precision and its text.
type number struct {
	Value float64
	Unit  float64
	Text  string
}

var numberRes = map[string]*regexp.Regexp{
	"de": regexp.MustCompile(`(?:^|[^\p{L}\p{N}])(\d{1,3}(?:\.\d{3})+(?:,\d+)?|\d+(?:,\d+)?)`),
	"en": regexp.MustCompile(`(?:^|[^\p{L}\p{N}])(\d{1,3}(?:,\d{3})+(?:\.\d+)?|\d+(?:\.\d+)?)`),
}

// numbersIn returns the numbers a text in lang shows. A whole number's unit is its last non-zero place,
// but at least its second digit: "810.000" is shown to the ten thousand, "1.000" to the hundred, "20" to the one.
func numbersIn(lang, text string) []number {
	group, decimal := separators(lang)
	var nums []number
	for _, m := range numberRes[lang].FindAllStringSubmatch(text, -1) {
		whole, frac, _ := strings.Cut(strings.ReplaceAll(m[1], group, ""), decimal)
		v, err := strconv.ParseFloat(whole+"."+frac+"0", 64)
		if err != nil {
			continue // the pattern admits only digits and separators
		}
		unit := math.Pow(10, -float64(len(frac)))
		if frac == "" && strings.Trim(whole, "0") != "" {
			// Trailing zeros round, but never below two significant digits: "20" is shown to the one.
			zeros := min(len(whole)-len(strings.TrimRight(whole, "0")), max(0, len(whole)-2))
			unit = math.Pow(10, float64(zeros))
		}
		nums = append(nums, number{Value: v, Unit: unit, Text: m[1]})
	}
	return nums
}

// Shows reports whether v, rounded to the number's shown precision, is the number.
func (n number) Shows(v float64) bool {
	return math.Abs(math.Round(v/n.Unit)*n.Unit-n.Value) < n.Unit/1000
}

// numberCheck returns each number of a text that equals no basis value at the text's shown precision.
func numberCheck(text country.Names, basis map[string]string) []string {
	var values []float64
	for _, s := range basis {
		if v, err := strconv.ParseFloat(s, 64); err == nil {
			values = append(values, v)
		}
	}
	return unmatchedNumbers(text, values, "basis value")
}

// unmatchedNumbers returns each number of a text that equals none of values at the text's shown precision, naming
// the values as what.
func unmatchedNumbers(text country.Names, values []float64, what string) []string {
	var bad []string
	for _, t := range []struct{ lang, text string }{{"de", text.De}, {"en", text.En}} {
		for _, n := range numbersIn(t.lang, t.text) {
			if !slices.ContainsFunc(values, n.Shows) {
				bad = append(bad, fmt.Sprintf("%s %q equals no %s", t.lang, n.Text, what))
			}
		}
	}
	return bad
}
