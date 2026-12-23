package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/nicograef/what-the-flag/internal/content"
	"github.com/nicograef/what-the-flag/internal/country"
)

const maxCalls = 200

// propertyLabels names each property a statement holds, so the model reads what a ref says.
var propertyLabels = map[string]string{
	content.PropHighestPoint: "highest point",
	content.PropLowestPoint:  "lowest point",
	content.PropDrivingSide:  "side of the road",
	content.PropElevation:    "elevation above sea level in metres",
	content.PropHeritage:     "heritage designation",
}

// maxTokens is the output budget the export states per call, thinking included.
const maxTokens = 4000

// request carries the country it drafts for, which the model never receives.
type request struct {
	Code   string
	System string
	User   string
	Schema map[string]any
}

type call struct {
	Code string
	// Item is the country's Wikidata item; Statements and Leads are the ones the call sends.
	Item       string
	Statements []content.Statement
	Leads      []content.Lead
	// Covered holds the anchors a derived fact or a judged draft already covers, sorted.
	Covered []string
	Request request
	// InputsHash is the SHA-256 over the contract version and everything the call sends but the judged drafts, so
	// judging a draft never re-calls its country and replaces its unjudged drafts.
	InputsHash string
}

// planCalls splits off, unless redraft, the calls whose inputs hash equals the one the drafted file records.
func planCalls(files content.Files, cat *country.Catalogue, scope []string, redraft bool) (calls, skipped []call, err error) {
	if len(scope) == 0 {
		return nil, nil, errors.New("the scope names no country code")
	}
	if len(scope) > maxCalls {
		return nil, nil, fmt.Errorf("the scope holds %d countries; a batch makes at most %d calls", len(scope), maxCalls)
	}
	pool := map[string]country.Country{}
	for _, c := range cat.Pool() {
		pool[c.Code] = c
	}
	items := content.CountryItems(files)
	statements := content.Statements(files)
	derivedCovered, covered := coveredAnchors(files)
	contract := contractVersion()
	seen := map[string]bool{}
	for _, code := range scope {
		c, ok := pool[code]
		switch {
		case !ok:
			return nil, nil, fmt.Errorf("%q is no pool country code", code)
		case seen[code]:
			return nil, nil, fmt.Errorf("%s occurs twice in the scope", code)
		case items[code] == "":
			return nil, nil, fmt.Errorf("%s has no Wikidata item in %s", code, content.SitelinksPath)
		}
		seen[code] = true
		leads := content.CountryLeads(files, code, items[code])
		cl := call{Code: code, Item: items[code], Statements: statements[code], Leads: leads, Covered: covered[code]}
		user := renderInput(c, items[code], statements[code], cl.Covered, leads)
		cl.Request = request{Code: code, System: factPrompt, User: user, Schema: factSchema(leadIDs(leads))}
		hashed := renderInput(c, items[code], statements[code], derivedCovered[code], leads)
		sum := sha256.Sum256([]byte(contract + "\x00" + hashed))
		cl.InputsHash = hex.EncodeToString(sum[:])
		if rec, ok := files.Calls[code]; ok && rec.InputsHash == cl.InputsHash && !redraft {
			skipped = append(skipped, cl)
		} else {
			calls = append(calls, cl)
		}
	}
	return calls, skipped, nil
}

// coveredAnchors returns each country's anchors that a derived fact covers, and those plus the anchors of its judged
// drafts.
func coveredAnchors(files content.Files) (derived, withJudged map[string][]string) {
	set := map[string]map[string]bool{}
	add := func(set map[string]map[string]bool, code, anchor string) {
		if set[code] == nil {
			set[code] = map[string]bool{}
		}
		set[code][anchor] = true
	}
	points := map[string]map[string][]string{} // code, property, point QIDs
	for _, g := range files.Geography {
		if points[g.Code] == nil {
			points[g.Code] = map[string][]string{}
		}
		points[g.Code][g.Property] = append(points[g.Code][g.Property], g.Item)
	}
	kindProps := map[string]string{
		content.KindHighestPoint: content.PropHighestPoint,
		content.KindLowestPoint:  content.PropLowestPoint,
		content.KindDrivingSide:  content.PropDrivingSide,
	}
	for _, it := range files.DerivedFacts {
		id, err := content.ParseID(it.ID)
		prop, ok := kindProps[id.Key]
		if err != nil || !ok {
			continue
		}
		add(set, id.Code, prop)
		if prop != content.PropDrivingSide {
			for _, point := range points[id.Code][prop] {
				add(set, id.Code, point)
			}
		}
	}
	judgedSet := make(map[string]map[string]bool, len(set))
	for code, anchors := range set {
		judgedSet[code] = maps.Clone(anchors)
	}
	judged := curatedIDs(files)
	for _, d := range files.Drafts {
		if id, err := content.ParseID(d.ID); err == nil && judged[d.ID] {
			add(judgedSet, id.Code, id.Key)
		}
	}
	return sortedAnchors(set), sortedAnchors(judgedSet)
}

// curatedIDs returns the ids a curated fact entry holds.
func curatedIDs(files content.Files) map[string]bool {
	ids := make(map[string]bool, len(files.Facts))
	for _, j := range files.Facts {
		ids[j.ID] = true
	}
	return ids
}

func sortedAnchors(set map[string]map[string]bool) map[string][]string {
	out := make(map[string][]string, len(set))
	for code, anchors := range set {
		out[code] = slices.Sorted(maps.Keys(anchors))
	}
	return out
}

func leadIDs(leads []content.Lead) []string {
	ids := make([]string, len(leads))
	for i, l := range leads {
		ids[i] = l.ID
	}
	return ids
}

// renderInput delimits each part of the user message as data.
func renderInput(c country.Country, item string, statements []content.Statement, covered []string, leads []content.Lead) string {
	label := func(entity string, names country.Names) string {
		switch entity {
		case item:
			names = c.Name
		case content.WorldHeritageSite:
			names = country.Names{De: "UNESCO-Welterbe", En: "World Heritage Site"}
		}
		if names.De == names.En {
			return names.En
		}
		return names.De + " / " + names.En
	}
	var b strings.Builder
	fmt.Fprintf(&b, "<country code=%q de=%q en=%q item=%q/>\n\n<statements>\n", c.Code, c.Name.De, c.Name.En, item)
	for _, s := range statements {
		fmt.Fprintf(&b, "%s %s %s | %s | %s | %s\n", s.Subject, s.Property, s.Value,
			label(s.Subject, s.SubjectLabel), propertyLabels[s.Property], label(s.Value, s.ValueLabel))
	}
	fmt.Fprintf(&b, "</statements>\n\n<covered>%s</covered>\n", strings.Join(covered, " "))
	for _, l := range leads {
		fmt.Fprintf(&b, "\n<lead id=%q lang=%q title=%q>\n%s\n</lead>\n", l.ID, l.Lang, l.Title, l.Text)
	}
	return b.String()
}
