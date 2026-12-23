package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/nicograef/what-the-flag/internal/content"
	"github.com/nicograef/what-the-flag/internal/country"
)

// maxDrafts is the most drafts a call yields, as the prompt contract asks for up to three.
const maxDrafts = 3

var anchorRe = regexp.MustCompile(`^[QP]\d+$`)

type reply struct {
	Drafts []replyDraft `json:"drafts"`
}

type replyDraft struct {
	Anchor string        `json:"anchor"`
	Text   country.Names `json:"text"`
	Refs   []content.Ref `json:"refs"`
	// Lead is nil when the reply leaves it out, and empty when the draft rests on the statements alone.
	Lead *string `json:"lead"`
}

// readReply fails when the inputs changed since export, as the reply would be recorded under inputs it was not drafted
// from. It also fails on a reply an agent must correct, as a dropped draft is recorded and not asked for again.
func (c call) readReply(dir fs.FS) (reply, error) {
	var exported exportedRequest
	if err := content.ReadStrict(dir, c.Code+".request.json", &exported); err != nil {
		return reply{}, err
	}
	if exported.InputsHash != c.InputsHash {
		return reply{}, errors.New("inputs changed since export; re-export")
	}
	var r reply
	if err := content.ReadStrict(dir, c.Code+".json", &r); err != nil {
		return reply{}, err
	}
	if r.Drafts == nil {
		return reply{}, errors.New("the reply has no drafts array")
	}
	for i, d := range r.Drafts {
		if why := c.schemaBreach(d); why != "" {
			return reply{}, fmt.Errorf("draft %d of the reply %s", i+1, why)
		}
	}
	return r, nil
}

func (c call) schemaBreach(d replyDraft) string {
	switch {
	case d.Text.De == "" || d.Text.En == "":
		return "lacks a de or en text"
	case len(d.Refs) == 0:
		return "cites no ref"
	case d.Lead == nil:
		return "names no lead; an empty one means none"
	case *d.Lead != "" && c.lead(*d.Lead) == nil:
		return fmt.Sprintf("names the lead %q, which the call did not send", *d.Lead)
	}
	return ""
}

// lead returns the lead the call sent under id, nil for none.
func (c call) lead(id string) *content.Lead {
	i := slices.IndexFunc(c.Leads, func(l content.Lead) bool { return l.ID == id })
	if i < 0 {
		return nil
	}
	return &c.Leads[i]
}

// runBatch saves after each call: unjudged drafts give way to the kept ones, judged ones stay, and the calls entry is
// written even when every draft was dropped. A failed call stops the batch; the finished calls stay recorded.
func runBatch(w io.Writer, dir fs.FS, modelID string, files content.Files, calls []call, save func([]byte) error) error {
	logf := func(format string, args ...any) { _, _ = fmt.Fprintf(w, format, args...) }
	curated := curatedIDs(files)
	drafts := slices.Clone(files.Drafts)
	records := maps.Clone(files.Calls)
	if records == nil {
		records = map[string]content.CallRecord{}
	}
	contract := contractVersion()
	for _, c := range calls {
		rep, err := c.readReply(dir)
		if err != nil {
			return fmt.Errorf("the call for %s failed, so the batch stops: %w", c.Code, err)
		}
		var kept []content.Draft
		seen := map[string]bool{}
		for i, d := range rep.Drafts {
			if why := c.dropReason(i, d, seen, curated); why != "" {
				logf("drop %s draft %d, anchor %q: %s\n", c.Code, i+1, d.Anchor, why)
			} else {
				kept = append(kept, c.keep(d, modelID, contract))
			}
			seen[d.Anchor] = true
		}
		drafts = slices.DeleteFunc(drafts, func(d content.Draft) bool {
			id, err := content.ParseID(d.ID)
			return err == nil && id.Code == c.Code && !curated[d.ID]
		})
		drafts = append(drafts, kept...)
		records[c.Code] = content.CallRecord{InputsHash: c.InputsHash, Contract: contract, Model: modelID}
		out, err := content.MarshalDrafted(drafts, records)
		if err != nil {
			return err
		}
		if err := save(out); err != nil {
			return err
		}
		logf("call %s: %d drafts kept, %d dropped\n", c.Code, len(kept), len(rep.Drafts)-len(kept))
	}
	logf("%d replies ingested\n", len(calls))
	return nil
}

// dropReason returns why the batch drops draft i, empty when kept. seen holds the anchors of the reply's earlier
// drafts, curated the ids a curated entry holds.
func (c call) dropReason(i int, d replyDraft, seen, curated map[string]bool) string {
	switch {
	case i >= maxDrafts:
		return fmt.Sprintf("the reply holds more than %d drafts", maxDrafts)
	case !anchorRe.MatchString(d.Anchor):
		return "the anchor is no Wikidata item or property"
	case seen[d.Anchor]:
		return "an earlier draft has the anchor"
	case d.Anchor == c.Item:
		return "the anchor is the country's own item; a fact on it takes the property as anchor"
	}
	if reason := c.uncitedAnchor(d); reason != "" {
		return reason
	}
	switch {
	case slices.Contains(c.Covered, d.Anchor):
		return "the anchor is covered"
	case curated[content.KindFact+"."+c.Code+"."+d.Anchor]:
		return "a curated entry holds the id"
	}
	if hits := content.CopyGuard(d.Text, c.Leads); len(hits) > 0 {
		return "copy guard: " + strings.Join(hits, "; ")
	}
	if bad := content.FactCheck(d.Text, d.Refs, c.Statements); len(bad) > 0 {
		return "fact check: " + strings.Join(bad, "; ")
	}
	return ""
}

func (c call) uncitedAnchor(d replyDraft) string {
	cites := func(match func(content.Ref) bool) bool { return slices.ContainsFunc(d.Refs, match) }
	switch {
	case d.Anchor[0] == 'Q' && !cites(func(r content.Ref) bool { return r.Subject == d.Anchor }):
		return "no cited ref has the anchor as its subject"
	case d.Anchor[0] == 'P' && !cites(func(r content.Ref) bool { return r.Subject == c.Item && r.Property == d.Anchor }):
		return "no cited ref on the country's item has the anchor as its property"
	}
	return ""
}

func (c call) keep(d replyDraft, modelID, contract string) content.Draft {
	source := content.WikidataSource(d.Anchor)
	if d.Anchor[0] == 'P' {
		// A property's statement sits on the country's item page, under the property's anchor.
		source = content.WikidataSource(c.Item + "#" + d.Anchor)
	}
	basis := map[string]string{}
	for _, r := range d.Refs {
		key := r.Subject + " " + r.Property
		if v, ok := basis[key]; ok {
			basis[key] = v + ", " + r.Value
		} else {
			basis[key] = r.Value
		}
	}
	if l := c.lead(*d.Lead); l != nil {
		source = country.Source{Name: "Wikipedia", URL: l.URL}
		basis["lead"], basis["leadRevision"] = l.ID, l.Revision
	}
	return content.Draft{
		ID: content.KindFact + "." + c.Code + "." + d.Anchor, Text: d.Text, Source: source, Basis: basis, Refs: d.Refs,
		Lead: *d.Lead, Model: modelID, Contract: contract,
	}
}
