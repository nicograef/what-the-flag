// Command datareview prints the review dump as Markdown: one fixed-seed question per case of the question space,
// then every content item that waits for a judgement.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"maps"
	"math/rand/v2"
	"os"
	"slices"
	"strings"

	"github.com/nicograef/what-the-flag/internal/content"
	"github.com/nicograef/what-the-flag/internal/country"
	"github.com/nicograef/what-the-flag/internal/quiz"
)

// seed fixes each case's question, so two dumps of one catalogue are equal.
const seed = 1

func main() {
	rootDir := flag.String("root", "..", "repository root, which holds the content files")
	flag.Parse()
	cat, err := country.Load()
	var files content.Files
	if err == nil {
		files, err = content.Load(os.DirFS(*rootDir))
	}
	if err == nil {
		err = dump(os.Stdout, cat, files)
	}
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// dump asks each case's question at the level equal to its type's tier.
func dump(out io.Writer, cat *country.Catalogue, files content.Files) error {
	pool := cat.Pool()
	byCode := make(map[string]*country.Country, len(pool))
	for i := range pool {
		byCode[pool[i].Code] = &pool[i]
	}
	w := bufio.NewWriter(out)
	for _, c := range quiz.Cases(cat) {
		heading := "## " + c.Type.ID() + " " + c.Target
		if c.Prompt != "" {
			heading += " [" + c.Prompt + "]"
		}
		_, _ = fmt.Fprintf(w, "%s\n\n", heading)
		q, ok := quiz.Draw(cat, c, c.Type.Tier, rand.New(rand.NewPCG(seed, seed))) //nolint:gosec // G404: a fixed seed, no secret depends on it.
		if !ok {
			_, _ = fmt.Fprint(w, "No question: no four options fit together.\n\n")
			continue
		}
		prompt := text(cat, byCode, c.Type.Prompt, c.Target)
		if c.Prompt != "" {
			prompt = label(cat, c.Type.Prompt.LabelKind(), c.Prompt)
		}
		_, _ = fmt.Fprintf(w, "Prompt: %s\n\n", prompt)
		for i, o := range q.Options {
			mark := " "
			if i == q.Correct {
				mark = "x"
			}
			_, _ = fmt.Fprintf(w, "- [%s] %s\n", mark, text(cat, byCode, c.Type.Answer, o))
		}
		_, _ = fmt.Fprintln(w)
	}
	dumpContent(w, content.Resolve(files, cat), slices.Concat(files.Facts, files.PhraseSets))
	return w.Flush()
}

// reviewed lists the statuses that wait for the curator, in the order the content section prints them.
var reviewed = []content.Status{content.StatusGenerated, content.StatusStale, content.StatusUnverified, content.StatusInvalid}

// dumpContent shows the curator's text or words for an invalid edit or written item.
func dumpContent(w io.Writer, res content.Resolution, judgements []content.Judgement) {
	byID := map[string]content.Judgement{}
	for _, j := range judgements {
		byID[j.ID] = j
	}
	_, _ = fmt.Fprint(w, "## Content\n\n")
	empty := true
	for _, status := range reviewed {
		var lines []string
		for _, rs := range res.Items {
			if rs.Status != status {
				continue
			}
			if line, ok := itemLine(rs, byID[rs.ID], status); ok {
				lines = append(lines, line)
			}
		}
		if len(lines) == 0 {
			continue
		}
		empty = false
		_, _ = fmt.Fprintf(w, "### %s\n\n%s\n\n", status, strings.Join(lines, "\n"))
	}
	if empty {
		_, _ = fmt.Fprint(w, "Every content item is judged.\n")
	}
}

// itemLine returns false for a written item with nothing to show.
func itemLine(rs content.Resolved, j content.Judgement, status content.Status) (string, bool) {
	var text country.Names
	var source country.Source
	var basis []string
	if rs.Item != nil {
		text, source = rs.Item.Text, rs.Item.Source
		if rs.Item.Words != nil {
			text = country.Names{De: words(rs.Item.Words), En: rs.Item.Lang + " " + rs.Item.Dir}
		}
		for _, k := range slices.Sorted(maps.Keys(rs.Item.Basis)) {
			basis = append(basis, k+"="+rs.Item.Basis[k])
		}
	}
	if status == content.StatusInvalid && (j.Text != nil || j.Words != nil) {
		switch {
		case j.Text != nil:
			text = *j.Text
		case j.Lang != "":
			text = country.Names{De: words(j.Words), En: j.Lang + " " + j.Dir}
		default:
			text.De = words(j.Words)
		}
		if j.Source != nil {
			source = *j.Source
		}
	} else if rs.Item == nil {
		return "", false
	}
	line := fmt.Sprintf("- %s | %s | %s | %s | %s", rs.ID, text.De, text.En, source.URL, strings.Join(basis, " "))
	if len(rs.Reasons) > 0 {
		line += " | " + strings.Join(rs.Reasons, "; ")
	}
	return line, true
}

func words(ws []country.Word) string {
	parts := make([]string, len(ws))
	for i, w := range ws {
		parts[i] = w.Key + "=" + w.Word
		if w.Transliteration != "" {
			parts[i] += " (" + w.Transliteration + ")"
		}
	}
	return strings.Join(parts, ", ")
}

func text(cat *country.Catalogue, byCode map[string]*country.Country, a quiz.Attr, code string) string {
	if kind := a.LabelKind(); kind != "" {
		return label(cat, kind, code)
	}
	c := byCode[code]
	switch a {
	case quiz.AttrName, quiz.AttrNeighbour:
		if c != nil {
			return names(c.Name)
		}
	case quiz.AttrCapital:
		if c != nil {
			return names(c.Capital)
		}
	case quiz.AttrFlag:
		if c != nil {
			return "flag of " + names(c.Name)
		}
	case quiz.AttrRegion, quiz.AttrLanguage, quiz.AttrRegionalLanguage, quiz.AttrCurrency, quiz.AttrCallingCode:
	}
	return "unknown " + string(a) + " " + code
}

func label(cat *country.Catalogue, kind country.LabelKind, code string) string {
	n, ok := cat.Label(kind, code)
	if !ok {
		return "unlabelled " + string(kind) + " " + code
	}
	return names(n)
}

func names(n country.Names) string { return n.De + " / " + n.En }
