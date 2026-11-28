// Command importdata builds the country dataset, the keyed flag files and the derived content from data/,
// and ships the content items data/facts.json judges.
//
// Exit codes: 0 done, 1 an input violates an invariant, a judgement fails the gate or, with -check, an owned file is stale.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"strings"

	"github.com/nicograef/what-the-flag/internal/content"
	"github.com/nicograef/what-the-flag/internal/country"
)

func main() {
	rootDir := flag.String("root", "..", "repository root")
	check := flag.Bool("check", false, "compare the owned files with the build instead of writing them")
	flag.Parse()
	os.Exit(run(*rootDir, *check, os.Stderr))
}

// stages holds a pipeline's output: the dataset, every owned file, the derived files among them, and the judged content.
type stages struct {
	ds      country.Dataset
	all     map[string][]byte
	derived map[string][]byte
	res     content.Resolution
}

// pipeline runs build and validate, then derive and judge. The error is a build or derive failure;
// gate problems sit in res.Problems.
func pipeline(src sources) (stages, error) {
	ds, problems := build(src)
	if len(problems) > 0 {
		return stages{}, errors.New(strings.Join(problems, "\n"))
	}
	derived, res, err := contentStage(ds, src)
	if err != nil {
		return stages{}, err
	}
	shipFacts(ds, res)
	all, err := render(ds, src)
	if err != nil {
		return stages{}, err
	}
	maps.Copy(all, derived)
	return stages{ds: ds, all: all, derived: derived, res: res}, nil
}

// run writes nothing on a build or derive failure, only the derived files on a gate failure, and nothing with check.
func run(rootDir string, check bool, stderr io.Writer) int {
	fail := func(lines ...string) int {
		for _, l := range lines {
			_, _ = fmt.Fprintln(stderr, l)
		}
		return 1
	}
	root, err := os.OpenRoot(rootDir)
	if err != nil {
		return fail(err.Error())
	}
	defer func() { _ = root.Close() }()

	src, err := readSources(root)
	if err != nil {
		return fail(err.Error())
	}
	st, err := pipeline(src)
	if err != nil {
		return fail(err.Error())
	}

	if check {
		diffs, err := compare(root, st.all)
		if err != nil {
			return fail(err.Error())
		}
		if len(diffs) > 0 {
			diffs = append(diffs, "The generated files are stale; run `make data` and commit them.")
		}
		if diffs = append(diffs, st.res.Problems...); len(diffs) > 0 {
			return fail(diffs...)
		}
		return 0
	}
	if len(st.res.Problems) > 0 {
		if err := write(root, st.derived, []string{content.GeneratedDir}); err != nil {
			return fail(err.Error())
		}
		return fail(append(st.res.Problems, "Only "+content.GeneratedDir+" was written; fix the judgements in "+content.CuratedFactsPath+".")...)
	}
	if err := write(root, st.all, ownedDirs); err != nil {
		return fail(err.Error())
	}
	warnings := cldrGaps(src, st.ds)
	var bare []string
	for _, c := range st.ds.Countries {
		if len(c.Facts) == 0 {
			bare = append(bare, c.Code)
		}
	}
	if len(bare) > 0 {
		warnings = append(warnings, fmt.Sprintf("%d pool countries ship no fact: %s", len(bare), strings.Join(bare, " ")))
	}
	for _, w := range warnings {
		_, _ = fmt.Fprintln(stderr, "warn: "+w)
	}
	return 0
}
