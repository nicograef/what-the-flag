package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/nicograef/what-the-flag/internal/content"
	"github.com/nicograef/what-the-flag/internal/country"
)

// maxCalls is the most calls one batch makes.
const maxCalls = 200

// propertyLabels names each property a statement holds, so the model reads what a ref says.
var propertyLabels = map[string]string{
	content.PropHighestPoint: "highest point",
	content.PropLowestPoint:  "lowest point",
	content.PropDrivingSide:  "side of the road",
	content.PropElevation:    "elevation above sea level in metres",
	content.PropHeritage:     "heritage designation",
}

// call is one planned fact call for one country.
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

// planCalls plans one call per country code in scope and splits off the calls whose inputs hash equals the one
// the drafted file records for their country.
func planCalls(files content.Files, cat *country.Catalogue, scope []string) (calls, skipped []call, err error) {
	if len(scope) == 0 {
		return nil, nil, fmt.Errorf("the scope names no country code")
	}
	if len(scope) > maxCalls {
		return nil, nil, fmt.Errorf("the scope holds %d countries; a batch makes at most %d calls", len(scope), maxCalls)
	}
	pool := map[string]country.Country{}
	for _, c := range cat.Pool() {
		pool[c.Code] = c
	}
	items := map[string]string{}
	for _, s := range files.Sitelinks {
		items[s.Code] = s.Item
	}
	statements := content.Statements(files)
	covered, derivedCovered := coveredAnchors(files, true), coveredAnchors(files, false)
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
		leads := callLeads(files, code, items[code])
		cl := call{Code: code, Item: items[code], Statements: statements[code], Leads: leads, Covered: covered[code]}
		user := renderInput(c, items[code], statements[code], cl.Covered, leads)
		cl.Request = request{System: factPrompt(), User: user, Schema: factSchema(leadIDs(leads))}
		hashed := renderInput(c, items[code], statements[code], derivedCovered[code], leads)
		sum := sha256.Sum256([]byte(contractVersion() + "\x00" + hashed))
		cl.InputsHash = hex.EncodeToString(sum[:])
		if rec, ok := files.Calls[code]; ok && rec.InputsHash == cl.InputsHash {
			skipped = append(skipped, cl)
		} else {
			calls = append(calls, cl)
		}
	}
	return calls, skipped, nil
}

// coveredAnchors returns each country's anchors that a derived fact covers, and a judged draft if withDrafts.
func coveredAnchors(files content.Files, withDrafts bool) map[string][]string {
	set := map[string]map[string]bool{}
	add := func(code, anchor string) {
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
		add(id.Code, prop)
		if prop != content.PropDrivingSide {
			for _, point := range points[id.Code][prop] {
				add(id.Code, point)
			}
		}
	}
	judged := map[string]bool{}
	for _, j := range files.Facts {
		judged[j.ID] = true
	}
	for _, d := range files.Drafts {
		if id, err := content.ParseID(d.ID); err == nil && withDrafts && judged[d.ID] {
			add(id.Code, id.Key)
		}
	}
	out := make(map[string][]string, len(set))
	for code, anchors := range set {
		out[code] = slices.Sorted(maps.Keys(anchors))
	}
	return out
}

// callLeads returns the leads a country's call sends: its own article's, then those of its top heritage sites in
// rank order, each de before en.
func callLeads(files content.Files, code, item string) []content.Lead {
	entities := []string{item}
	for _, s := range content.TopSites(files.Heritage, code) {
		entities = append(entities, s.Site)
	}
	byID := map[string]content.Lead{}
	for _, l := range files.Leads {
		byID[l.ID] = l
	}
	var leads []content.Lead
	for _, e := range entities {
		for _, lang := range []string{"de", "en"} {
			if l, ok := byID[lang+":"+e]; ok {
				leads = append(leads, l)
			}
		}
	}
	return leads
}

func leadIDs(leads []content.Lead) []string {
	ids := make([]string, len(leads))
	for i, l := range leads {
		ids[i] = l.ID
	}
	return ids
}

// renderInput renders a call's user message: the country, its statements, the covered anchors and the leads, each
// delimited as data.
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
