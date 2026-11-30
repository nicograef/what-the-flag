// Command importdata builds the country dataset, the keyed flag files and the derived content from data/,
// and ships the content items data/facts.json and data/phrase-sets.json judge. With -judge it only stamps judgements
// into the curated file of the kind -ids names.
//
// Exit codes: 0 done, 1 an input violates an invariant, a judgement fails the gate, with -check an owned file is stale,
// or with -judge nothing is stamped.
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"slices"
	"strings"

	"github.com/nicograef/what-the-flag/internal/content"
	"github.com/nicograef/what-the-flag/internal/country"
)

func main() {
	rootDir := flag.String("root", "..", "repository root")
	var o options
	flag.BoolVar(&o.check, "check", false, "compare the owned files with the build instead of writing them")
	flag.StringVar((*string)(&o.judge), "judge", "", "stamp the items -ids matches with this status (accepted, rejected or edited) instead of building")
	flag.StringVar(&o.ids, "ids", "", "the ids to judge, an exact id or a path.Match glob such as fact.*.landlocked; its first segment, fact or phrases, names the kind")
	flag.Parse()
	os.Exit(run(*rootDir, o, os.Stdout, os.Stderr))
}

// options selects run's mode: build and write, compare with -check, or stamp judgements with -judge.
type options struct {
	check bool
	judge content.Status
	ids   string
}

// kind returns the content kind the first segment of ids names.
func (o options) kind() string {
	kind, _, _ := strings.Cut(o.ids, ".")
	return kind
}

// stages holds a pipeline's output: the dataset, every owned file, the derived files among them, the warn lines
// and the judged content.
type stages struct {
	ds       country.Dataset
	all      map[string][]byte
	derived  map[string][]byte
	warnings []string
	res      content.Resolution
}

// pipeline runs build and validate, then derive and judge. The error is a build or derive failure;
// gate problems sit in res.Problems.
func pipeline(src sources) (stages, error) {
	ds, problems := build(src)
	if len(problems) > 0 {
		return stages{}, errors.New(strings.Join(problems, "\n"))
	}
	derived, warnings, res, err := contentStage(ds, src)
	if err != nil {
		return stages{}, err
	}
	ship(ds, res)
	warnings = slices.Concat(cldrGaps(src, ds), warnings, shipWarnings(ds))
	all, err := render(ds, src)
	if err != nil {
		return stages{}, err
	}
	maps.Copy(all, derived)
	return stages{ds: ds, all: all, derived: derived, warnings: warnings, res: res}, nil
}

// run writes nothing on a build or derive failure, only the derived files on a gate failure, and nothing with check.
// With judge it writes only the curated file, even while the gate fails.
func run(rootDir string, o options, stdout, stderr io.Writer) int {
	fail := func(lines ...string) int {
		for _, l := range lines {
			_, _ = fmt.Fprintln(stderr, l)
		}
		return 1
	}
	if msg := o.usageError(); msg != "" {
		return fail(msg)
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

	if o.judge != "" {
		return judge(root, src.content, st, o, stdout, fail)
	}
	if o.check {
		return check(root, st, fail)
	}
	if len(st.res.Problems) > 0 {
		if err := write(root, st.derived, []string{content.GeneratedDir}); err != nil {
			return fail(err.Error())
		}
		return fail(append(st.res.Problems, "Only "+content.GeneratedDir+" was written; fix the judgements in "+
			content.CuratedFactsPath+" and "+content.CuratedPhraseSetsPath+".")...)
	}
	if err := write(root, st.all, ownedDirs); err != nil {
		return fail(err.Error())
	}
	for _, w := range st.warnings {
		_, _ = fmt.Fprintln(stderr, "warn: "+w)
	}
	return 0
}

// usageError returns why the flags do not combine, empty when they do.
func (o options) usageError() string {
	switch {
	case o.judge != "" && (o.check || o.ids == ""):
		return "-judge takes -ids and no -check"
	case o.judge == "" && o.ids != "":
		return "-ids takes -judge"
	case o.judge != "" && o.kind() != content.KindFact && o.kind() != content.KindPhrases:
		return fmt.Sprintf("-ids %q must start with %s. or %s., which names the curated file", o.ids, content.KindFact, content.KindPhrases)
	}
	return ""
}

// check fails when a generated file is stale or the gate has problems.
func check(root *os.Root, st stages, fail func(...string) int) int {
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

// shipWarnings lists the pool countries that ship no fact and the languages that ship no phrase set.
func shipWarnings(ds country.Dataset) []string {
	var warnings, bare []string
	for _, c := range ds.Countries {
		if len(c.Facts) == 0 {
			bare = append(bare, c.Code)
		}
	}
	if len(bare) > 0 {
		warnings = append(warnings, fmt.Sprintf("%d pool countries ship no fact: %s", len(bare), strings.Join(bare, " ")))
	}
	phrased := map[string]bool{}
	for _, c := range ds.Countries {
		for _, s := range c.PhraseSets {
			phrased[s.Language] = true
		}
	}
	var unphrased []string
	for _, lang := range phraseLanguages(ds) {
		if !phrased[lang] {
			unphrased = append(unphrased, lang)
		}
	}
	if len(unphrased) > 0 {
		warnings = append(warnings, fmt.Sprintf("%d languages ship no phrase set: %s", len(unphrased), strings.Join(unphrased, " ")))
	}
	return warnings
}

// judge stamps the matched items into the curated file of the kind the pattern's first segment names, and prints
// their ids. It stamps only what the review shows, so a committed derived file that differs from the fresh one stamps nothing.
func judge(root *os.Root, files content.Files, st stages, o options, stdout io.Writer, fail func(...string) int) int {
	judgements := map[string][]content.Judgement{content.KindFact: files.Facts, content.KindPhrases: files.PhraseSets}[o.kind()]
	curated := content.CuratedPath(o.kind())
	for _, name := range slices.Sorted(maps.Keys(st.derived)) {
		got, err := root.ReadFile(name)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fail(err.Error())
		}
		if !bytes.Equal(got, st.derived[name]) {
			return fail(name + " differs from the derived items; run `make data` first, then review them")
		}
	}
	stamped, ids, err := content.Stamp(judgements, st.res, country.NewCatalogue(st.ds), o.judge, o.ids)
	if err != nil {
		return fail(err.Error())
	}
	current, err := root.ReadFile(curated)
	if err != nil {
		return fail(err.Error())
	}
	raw, err := content.MarshalCurated(current, stamped)
	if err != nil {
		return fail(curated + ": " + err.Error())
	}
	if err := root.WriteFile(curated, raw, 0o644); err != nil {
		return fail(err.Error())
	}
	for _, id := range ids {
		_, _ = fmt.Fprintln(stdout, id)
	}
	var bare []string
	for _, j := range stamped {
		if j.Status == content.StatusRejected && j.Reason == "" {
			bare = append(bare, j.ID)
		}
	}
	if len(bare) > 0 {
		_, _ = fmt.Fprintf(stdout, "Give each rejection a reason in %s; make data fails until then: %s\n", curated, strings.Join(bare, " "))
	}
	return 0
}
