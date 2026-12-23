// Command contentdraft exports the fact draft calls of a batch of countries for Claude Code agents, ingests their
// replies, and counts each country's shipped facts. It calls no API.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path"
	"strings"

	"github.com/nicograef/what-the-flag/internal/content"
	"github.com/nicograef/what-the-flag/internal/country"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "contentdraft:", err)
		os.Exit(1)
	}
}

type options struct {
	scope, modelID, exportDir, repliesDir, root string
	redraft, count                              bool
	minFacts                                    int
}

func parseOptions(args []string) (options, error) {
	var o options
	fs := flag.NewFlagSet("contentdraft", flag.ContinueOnError)
	fs.StringVar(&o.scope, "scope", "", "the country codes -export plans, space-separated")
	fs.StringVar(&o.modelID, "model", "", "the Claude model id -replies stamps on each draft; make content-ingest passes CONTENT_MODEL")
	fs.StringVar(&o.exportDir, "export", "", "write each call's request to this directory for Claude Code agents")
	fs.StringVar(&o.repliesDir, "replies", "", "ingest the agents' replies in this -export directory, one <CC>.json per call")
	fs.BoolVar(&o.redraft, "redraft", false, "export every scope country, also one whose inputs are unchanged since its recorded call")
	fs.BoolVar(&o.count, "count", false, "print each pool country's shipped facts and the codes below -min")
	fs.IntVar(&o.minFacts, "min", 3, "the fewest shipped facts -count accepts per country")
	fs.StringVar(&o.root, "root", "..", "the repository root")
	if err := fs.Parse(args); err != nil {
		return options{}, err
	}
	if err := o.combine(); err != nil {
		return options{}, err
	}
	return o, nil
}

func (o options) combine() error {
	switch {
	case o.count && (o.scope != "" || o.exportDir != "" || o.repliesDir != "" || o.redraft):
		return errors.New("-count reads the shipped facts, so it takes no batch flag")
	case !o.count && (o.exportDir == "") == (o.repliesDir == ""):
		return errors.New("name exactly one of -export, -replies and -count")
	case o.exportDir != "" && strings.TrimSpace(o.scope) == "":
		return errors.New("-scope: no country code")
	case o.repliesDir != "" && (o.scope != "" || o.redraft):
		return errors.New("-replies takes the scope and redraft of its export, so it takes neither flag")
	case o.repliesDir != "" && o.modelID == "":
		return errors.New("-model: no model id")
	}
	return nil
}

func run(args []string, w io.Writer) error {
	o, err := parseOptions(args)
	if err != nil {
		return err
	}
	r, err := os.OpenRoot(o.root)
	if err != nil {
		return err
	}
	defer func() { _ = r.Close() }()
	files, err := content.Load(r.FS())
	if err != nil {
		return err
	}
	cat, err := country.Load()
	if err != nil {
		return err
	}
	if o.count {
		return printCounts(w, cat, content.Resolve(files, cat).Facts, o.minFacts)
	}
	if o.repliesDir != "" {
		return ingest(w, o.repliesDir, o.modelID, files, cat, saveDrafted(r))
	}
	calls, skipped, err := planCalls(files, cat, strings.Fields(o.scope), o.redraft)
	if err != nil {
		return err
	}
	return export(w, o.exportDir, calls, skipped, o.redraft)
}

func saveDrafted(r *os.Root) func([]byte) error {
	return func(raw []byte) error {
		if err := r.MkdirAll(path.Dir(content.DraftedFactsPath), 0o755); err != nil {
			return err
		}
		// A rename replaces the file whole, so a crash mid-write never loses the recorded calls.
		tmp := content.DraftedFactsPath + ".tmp"
		if err := r.WriteFile(tmp, raw, 0o644); err != nil {
			return err
		}
		return r.Rename(tmp, content.DraftedFactsPath)
	}
}

func printSkipped(w io.Writer, skipped []call) error {
	for _, c := range skipped {
		if _, err := fmt.Fprintf(w, "skip %s: inputs unchanged since its recorded call\n", c.Code); err != nil {
			return err
		}
	}
	return nil
}
