package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/nicograef/what-the-flag/internal/content"
	"github.com/nicograef/what-the-flag/internal/country"
)

// maxDrafts is the most drafts a call yields, as the prompt contract asks for up to three.
const maxDrafts = 3

const wikidataPage = "https://www.wikidata.org/wiki/"

var anchorRe = regexp.MustCompile(`^[QP]\d+$`)

// reply is a fact call's reply in the shape of factSchema.
type reply struct {
	Drafts []replyDraft `json:"drafts"`
}

type replyDraft struct {
	Anchor string        `json:"anchor"`
	Text   country.Names `json:"text"`
	Refs   []content.Ref `json:"refs"`
	Lead   string        `json:"lead"`
}

// decodeReply reads a reply's text and rejects one outside the reply schema's shape, which fails the call.
func decodeReply(raw string) (reply, error) {
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.DisallowUnknownFields()
	var r reply
	if err := dec.Decode(&r); err != nil {
		return reply{}, fmt.Errorf("the reply does not fit the schema: %w", err)
	}
	if dec.More() {
		return reply{}, errors.New("the reply holds data after its object")
	}
	if r.Drafts == nil {
		return reply{}, errors.New("the reply has no drafts array")
	}
	return r, nil
}

// runBatch makes each call and rewrites the drafted file through save after each one: the country's unjudged drafts
// are replaced by the kept ones, its judged drafts stay, and its calls entry is written even when every draft was
// dropped. A failed call stops the batch; the finished calls stay recorded.
func runBatch(ctx context.Context, w io.Writer, draft func(context.Context, request) (string, error), modelID string, files content.Files, calls []call, save func([]byte) error) error {
	logf := func(format string, args ...any) { _, _ = fmt.Fprintf(w, format, args...) }
	curated := map[string]bool{}
	for _, j := range files.Facts {
		curated[j.ID] = true
	}
	drafts := slices.Clone(files.Drafts)
	records := maps.Clone(files.Calls)
	if records == nil {
		records = map[string]content.CallRecord{}
	}
	contract := contractVersion()
	for _, c := range calls {
		raw, err := draft(ctx, c.Request)
		var rep reply
		if err == nil {
			rep, err = decodeReply(raw)
		}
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
	logf("%d calls made\n", len(calls))
	return nil
}

// dropReason returns why the batch drops a reply's i-th draft, empty when it keeps it. seen holds the anchors of the
// reply's earlier drafts, curated the ids a curated entry holds.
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
	case d.Lead != "" && !slices.ContainsFunc(c.Leads, func(l content.Lead) bool { return l.ID == d.Lead }):
		return fmt.Sprintf("lead %q is not one the call sent", d.Lead)
	case slices.Contains(c.Covered, d.Anchor):
		return "the anchor is covered"
	case curated["fact."+c.Code+"."+d.Anchor]:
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

// uncitedAnchor returns why no cited ref backs a draft's anchor, empty when one does.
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

// keep makes a kept reply draft a draft: its source is the cited lead's article, else the anchor's Wikidata page,
// and its basis holds the cited refs' values and the lead's id and revision.
func (c call) keep(d replyDraft, modelID, contract string) content.Draft {
	source := country.Source{Name: "Wikidata", URL: wikidataPage + d.Anchor}
	if d.Anchor[0] == 'P' {
		// A property's statement sits on the country's item page, under the property's anchor.
		source.URL = wikidataPage + c.Item + "#" + d.Anchor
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
	if i := slices.IndexFunc(c.Leads, func(l content.Lead) bool { return l.ID == d.Lead }); i >= 0 {
		l := c.Leads[i]
		source = country.Source{Name: "Wikipedia", URL: l.URL}
		basis["lead"], basis["leadRevision"] = l.ID, l.Revision
	}
	return content.Draft{
		Item: content.Item{
			ID: "fact." + c.Code + "." + d.Anchor, Text: d.Text, Source: source, Basis: basis, Refs: d.Refs,
		},
		Lead: d.Lead, Model: modelID, Contract: contract,
	}
}
