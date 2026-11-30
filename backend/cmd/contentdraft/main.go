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

// skipLine reports a call whose inputs hash equals its recorded one.
const skipLine = "skip %s: inputs unchanged since its recorded call\n"

func run(ctx context.Context, args []string, w io.Writer) error {
	fs := flag.NewFlagSet("contentdraft", flag.ContinueOnError)
	scope := fs.String("scope", "", "the country codes of the batch, space-separated")
	modelID := fs.String("model", "", "the Claude model id; make content-draft passes CONTENT_MODEL")
	spend := fs.Bool("spend", false, "run the paid batch instead of the dry run")
	exportDir := fs.String("export", "", "write each call's request to this directory for Claude Code agents")
	repliesDir := fs.String("replies", "", "run the agents' replies in this directory, one <CC>.json per call, through the batch")
	redraft := fs.Bool("redraft", false, "plan every scope country, also one whose inputs are unchanged since its recorded call")
	count := fs.Bool("count", false, "print each pool country's shipped facts and the codes below -min")
	minFacts := fs.Int("min", 3, "the fewest shipped facts -count accepts per country")
	root := fs.String("root", "..", "the repository root")
	if err := fs.Parse(args); err != nil {
		return err
	}
	switch {
	case *count && (*scope != "" || *spend || *exportDir != "" || *repliesDir != "" || *redraft):
		return errors.New("-count reads the shipped facts, so it takes no batch flag")
	case *exportDir != "" && (*spend || *repliesDir != ""):
		return errors.New("-export makes no call, so it takes neither -spend nor -replies")
	case *spend && *repliesDir != "":
		return errors.New("-replies drafts from files, so it takes no -spend")
	case !*count && *exportDir == "" && *modelID == "":
		return errors.New("-model: no model id")
	}
	r, err := os.OpenRoot(*root)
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
	if *count {
		return printCounts(w, cat, content.Resolve(files, cat).Facts, *minFacts)
	}
	calls, skipped, err := planCalls(files, cat, strings.Fields(*scope), *redraft)
	if err != nil {
		return err
	}
	if *exportDir != "" {
		return export(w, *exportDir, calls, skipped, *redraft)
	}
	if *repliesDir == "" && !*spend {
		return dryRun(ctx, w, *modelID, anthropicModel{client: anthropic.NewClient(), id: *modelID}.countTokens, calls, skipped)
	}
	var draft func(context.Context, request) (string, error)
	if *repliesDir == "" {
		draft = anthropicModel{client: anthropic.NewClient(), id: *modelID}.draft
	} else {
		replies, err := newReplyFiles(*repliesDir, calls, *redraft)
		if err != nil {
			return err
		}
		draft = replies.draft
	}
	for _, c := range skipped {
		if _, err := fmt.Fprintf(w, skipLine, c.Code); err != nil {
			return err
		}
	}
	return runBatch(ctx, w, draft, *modelID, files, calls, func(raw []byte) error {
		if err := r.MkdirAll(path.Dir(content.DraftedFactsPath), 0o755); err != nil {
			return err
		}
		// A rename replaces the file whole, so a crash mid-write never loses the recorded calls and re-spends them.
		tmp := content.DraftedFactsPath + ".tmp"
		if err := r.WriteFile(tmp, raw, 0o644); err != nil {
			return err
		}
		return r.Rename(tmp, content.DraftedFactsPath)
	})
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
	for _, c := range skipped {
		printf(skipLine, c.Code)
	}
	printf("%d calls, %d skipped\n", len(calls), len(skipped))
	printf("input tokens: %d\n", total)
	printf("worst-case output tokens: %d (%d calls × %d, thinking included)\n", len(calls)*maxTokens, len(calls), maxTokens)
	return werr
}
