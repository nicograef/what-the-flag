package main

import (
	"cmp"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/nicograef/what-the-flag/internal/country"
)

// printCounts prints each pool country's shipped facts, fewest first and ties by code, then the codes below minFacts
// on one line, ready for SCOPE.
func printCounts(w io.Writer, cat *country.Catalogue, shipped map[string][]country.Fact, minFacts int) error {
	pool := cat.Pool()
	slices.SortFunc(pool, func(a, b country.Country) int {
		return cmp.Or(cmp.Compare(len(shipped[a.Code]), len(shipped[b.Code])), cmp.Compare(a.Code, b.Code))
	})
	var below []string
	var b strings.Builder
	for _, c := range pool {
		n := len(shipped[c.Code])
		fmt.Fprintf(&b, "%s %d\n", c.Code, n)
		if n < minFacts {
			below = append(below, c.Code)
		}
	}
	fmt.Fprintf(&b, "below %d (%d of %d): %s\n", minFacts, len(below), len(pool), strings.Join(below, " "))
	_, err := io.WriteString(w, b.String())
	return err
}
