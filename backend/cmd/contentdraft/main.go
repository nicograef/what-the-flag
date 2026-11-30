// Command contentdraft plans the draft calls of a batch of countries and, as a dry run, counts their tokens.
// With -spend it makes the calls and writes the kept drafts to the drafted file.
// With -export it writes each call's request for Claude Code agents; with -replies it runs their replies through the
// batch as -spend runs the API's.
//
// Usage: contentdraft -scope='ML DE' -model=<id> [-spend | -replies=<dir>] [-root=..]
//
//	contentdraft -scope='ML DE' -export=<dir> [-root=..]
//
//	contentdraft -count [-min=3] [-root=..]
//
// -redraft plans every scope country, also one whose inputs are unchanged since its recorded call.
// -count prints each pool country's shipped facts, fewest first, and the codes below -min.
//
// The dry run drafts nothing: it calls only the free token-counting endpoint. The API key comes from the environment.
// Export, ingest and count call no API.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path"
	"strings"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/nicograef/what-the-flag/internal/content"
	"github.com/nicograef/what-the-flag/internal/country"
)

func main() {
	if err := run(context.Background(), os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "contentdraft:", err)
		os.Exit(1)
	}
}

// options are the parsed command-line flags.
type options struct {
	scope, modelID, exportDir, repliesDir, root string
	spend, redraft, count                       bool
	minFacts                                    int
}

// parseOptions parses args.
func parseOptions(args []string) (options, error) {
	var o options
	fs := flag.NewFlagSet("contentdraft", flag.ContinueOnError)
	fs.StringVar(&o.scope, "scope", "", "the country codes of the batch, space-separated")
	fs.StringVar(&o.modelID, "model", "", "the Claude model id; make content-draft passes CONTENT_MODEL")
	fs.BoolVar(&o.spend, "spend", false, "run the paid batch instead of the dry run")
	fs.StringVar(&o.exportDir, "export", "", "write each call's request to this directory for Claude Code agents")
	fs.StringVar(&o.repliesDir, "replies", "", "run the agents' replies in this directory, one <CC>.json per call, through the batch")
	fs.BoolVar(&o.redraft, "redraft", false, "plan every scope country, also one whose inputs are unchanged since its recorded call")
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

// combine fails on flags that do not combine.
func (o options) combine() error {
	switch {
	case o.count && (o.scope != "" || o.spend || o.exportDir != "" || o.repliesDir != "" || o.redraft):
		return errors.New("-count reads the shipped facts, so it takes no batch flag")
	case o.exportDir != "" && (o.spend || o.repliesDir != ""):
		return errors.New("-export makes no call, so it takes neither -spend nor -replies")
	case o.spend && o.repliesDir != "":
		return errors.New("-replies drafts from files, so it takes no -spend")
	case !o.count && o.exportDir == "" && o.modelID == "":
		return errors.New("-model: no model id")
	}
	return nil
}

func run(ctx context.Context, args []string, w io.Writer) error {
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
	calls, skipped, err := planCalls(files, cat, strings.Fields(o.scope), o.redraft)
	if err != nil {
		return err
	}
	switch {
	case o.exportDir != "":
		return export(w, o.exportDir, calls, skipped, o.redraft)
	case o.repliesDir != "":
		replies, err := newReplyFiles(o.repliesDir, calls, o.redraft)
		if err != nil {
			return err
		}
		return draftBatch(ctx, w, replies.draft, o.modelID, files, calls, skipped, r)
	case o.spend:
		return draftBatch(ctx, w, anthropicModel{client: anthropic.NewClient(), id: o.modelID}.draft, o.modelID, files, calls, skipped, r)
	default:
		return dryRun(ctx, w, o.modelID, anthropicModel{client: anthropic.NewClient(), id: o.modelID}.countTokens, calls, skipped)
	}
}

// draftBatch prints the skipped calls and runs the batch, saving the drafted file under r.
func draftBatch(ctx context.Context, w io.Writer, draft func(context.Context, request) (string, error), modelID string,
	files content.Files, calls, skipped []call, r *os.Root) error {
	if err := printSkipped(w, skipped); err != nil {
		return err
	}
	return runBatch(ctx, w, draft, modelID, files, calls, saveDrafted(r))
}

// saveDrafted returns the save of a batch: it writes the drafted file under r.
func saveDrafted(r *os.Root) func([]byte) error {
	return func(raw []byte) error {
		if err := r.MkdirAll(path.Dir(content.DraftedFactsPath), 0o755); err != nil {
			return err
		}
		// A rename replaces the file whole, so a crash mid-write never loses the recorded calls and re-spends them.
		tmp := content.DraftedFactsPath + ".tmp"
		if err := r.WriteFile(tmp, raw, 0o644); err != nil {
			return err
		}
		return r.Rename(tmp, content.DraftedFactsPath)
	}
}

// printSkipped prints a line for each call skipped as its inputs hash equals its recorded one.
func printSkipped(w io.Writer, skipped []call) error {
	for _, c := range skipped {
		if _, err := fmt.Fprintf(w, "skip %s: inputs unchanged since its recorded call\n", c.Code); err != nil {
			return err
		}
	}
	return nil
}

// dryRun prints the model id, each call with its input tokens, each skipped call, the input-token total and the worst-case
// output, calls × maxTokens with thinking included. It never drafts.
func dryRun(ctx context.Context, w io.Writer, modelID string, countTokens func(context.Context, request) (int64, error), calls, skipped []call) error {
	var werr error
	printf := func(format string, args ...any) {
		if werr == nil {
			_, werr = fmt.Fprintf(w, format, args...)
		}
	}
	printf("model: %s\n", modelID)
	var total int64
	for _, c := range calls {
		n, err := countTokens(ctx, c.Request)
		if err != nil {
			return fmt.Errorf("count the tokens of %s: %w", c.Code, err)
		}
		total += n
		covered := strings.Join(c.Covered, " ")
		if covered == "" {
			covered = "none"
		}
		printf("call %s: %d input tokens; covered: %s\n", c.Code, n, covered)
	}
	if werr == nil {
		werr = printSkipped(w, skipped)
	}
	printf("%d calls, %d skipped\n", len(calls), len(skipped))
	printf("input tokens: %d\n", total)
	printf("worst-case output tokens: %d (%d calls × %d, thinking included)\n", len(calls)*maxTokens, len(calls), maxTokens)
	return werr
}
