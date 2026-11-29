package content

import (
	"bytes"
	"cmp"
	"encoding/csv"
	"fmt"
	"io/fs"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/nicograef/what-the-flag/internal/country"
)

// The vendored Wikidata query results the draft tool reads, every field quoted.
const (
	HeritagePath    = "data/sources/wikidata/heritage.csv"
	heritageHeader  = "iso2,site,labelEn,labelDe,articleDe,articleEn,sitelinks"
	SitelinksPath   = "data/sources/wikidata/sitelinks.csv"
	sitelinksHeader = "iso2,item,articleDe,articleEn"
)

// The Wikidata properties and items a statement names beyond the geography ones.
const (
	PropElevation     = "P2044"
	PropHeritage      = "P1435"
	WorldHeritageSite = "Q9259"
)

// TopSitesPerCountry is how many of a country's heritage sites the draft tool reads: those with the most sitelinks,
// which the fetch script vendors leads for.
const TopSitesPerCountry = 3

// HeritageRow is one item with a World Heritage Site designation in one country.
type HeritageRow struct {
	Code string
	Site string // QID
	// Label holds the site's de and en labels, empty where Wikidata has none.
	Label country.Names
	// Article holds the titles of the site's de and en Wikipedia articles, empty where it has none.
	Article   country.Names
	Sitelinks int
}

// SitelinkRow is a country's Wikidata item and the titles of its de and en Wikipedia articles.
type SitelinkRow struct {
	Code    string
	Item    string // QID
	Article country.Names
}

// Ref is a statement ref: a Wikidata subject entity, a property and the value it holds, a QID or a literal.
type Ref struct {
	Subject  string `json:"subject"`
	Property string `json:"property"`
	Value    string `json:"value"`
}

// Statement is a vendored Wikidata statement with the labels of its subject and value, empty where none is vendored.
type Statement struct {
	Ref
	SubjectLabel country.Names
	ValueLabel   country.Names
}

// ReadHeritage reads the vendored heritage query result and rejects a wrong header, entity or sitelink count.
func ReadHeritage(fsys fs.FS) ([]HeritageRow, error) {
	records, err := readCSV(fsys, HeritagePath, heritageHeader)
	if err != nil {
		return nil, err
	}
	rows := make([]HeritageRow, len(records))
	for i, rec := range records {
		row := HeritageRow{
			Code: rec[0], Label: country.Names{En: rec[2], De: rec[3]}, Article: country.Names{De: rec[4], En: rec[5]},
		}
		if row.Site, err = entityRow(HeritagePath, i, rec[0], "site", rec[1]); err != nil {
			return nil, err
		}
		if row.Sitelinks, err = strconv.Atoi(rec[6]); err != nil || row.Sitelinks < 0 {
			return nil, fmt.Errorf("%s:%d: sitelinks %q is no count", HeritagePath, i+2, rec[6])
		}
		rows[i] = row
	}
	return rows, nil
}

// ReadSitelinks reads the vendored sitelinks query result and rejects a wrong header, an entity or a code twice.
func ReadSitelinks(fsys fs.FS) ([]SitelinkRow, error) {
	records, err := readCSV(fsys, SitelinksPath, sitelinksHeader)
	if err != nil {
		return nil, err
	}
	rows := make([]SitelinkRow, len(records))
	seen := map[string]bool{}
	for i, rec := range records {
		row := SitelinkRow{Code: rec[0], Article: country.Names{De: rec[2], En: rec[3]}}
		if row.Item, err = entityRow(SitelinksPath, i, rec[0], "item", rec[1]); err != nil {
			return nil, err
		}
		if seen[row.Code] {
			return nil, fmt.Errorf("%s:%d: iso2 %s occurs twice", SitelinksPath, i+2, row.Code)
		}
		seen[row.Code] = true
		rows[i] = row
	}
	return rows, nil
}

// TopSites returns a country's heritage sites with the most sitelinks, ties by the lower Q number, at most
// TopSitesPerCountry, in rank order; the fetch script ranks them alike.
func TopSites(heritage []HeritageRow, code string) []HeritageRow {
	var sites []HeritageRow
	for _, h := range heritage {
		if h.Code == code {
			sites = append(sites, h)
		}
	}
	slices.SortFunc(sites, func(a, b HeritageRow) int {
		return cmp.Or(cmp.Compare(b.Sitelinks, a.Sitelinks), cmp.Compare(qNumber(a.Site), qNumber(b.Site)))
	})
	return sites[:min(len(sites), TopSitesPerCountry)]
}

func qNumber(qid string) int {
	n, err := strconv.Atoi(strings.TrimPrefix(qid, "Q"))
	if err != nil {
		panic(err) // ReadHeritage checked every QID
	}
	return n
}

// Statements returns each country's vendored statements, sorted by ref: the geography values of its item with each
// point's elevation, and the designation of each of its top sites.
// A country without a sitelinks row has no item, so it gets no statements. A site without a label is left out, as
// no text could name it.
func Statements(f Files) map[string][]Statement {
	items := map[string]string{}
	for _, s := range f.Sitelinks {
		items[s.Code] = s.Item
	}
	byCode := map[string]map[Ref]Statement{}
	add := func(code string, s Statement) {
		if byCode[code] == nil {
			byCode[code] = map[Ref]Statement{}
		}
		byCode[code][s.Ref] = s
	}
	for _, g := range f.Geography {
		item, ok := items[g.Code]
		if !ok {
			continue
		}
		add(g.Code, Statement{Ref: Ref{item, g.Property, g.Item}, ValueLabel: g.Label})
		if g.Elevation != "" {
			add(g.Code, Statement{Ref: Ref{g.Item, PropElevation, g.Elevation}, SubjectLabel: g.Label})
		}
	}
	for code := range items {
		for _, h := range TopSites(f.Heritage, code) {
			if h.Label.De != "" && h.Label.En != "" {
				add(code, Statement{Ref: Ref{h.Site, PropHeritage, WorldHeritageSite}, SubjectLabel: h.Label})
			}
		}
	}
	out := make(map[string][]Statement, len(byCode))
	for code, set := range byCode {
		out[code] = slices.SortedFunc(maps.Values(set), func(a, b Statement) int {
			return strings.Compare(a.Subject+"\x00"+a.Property+"\x00"+a.Value, b.Subject+"\x00"+b.Property+"\x00"+b.Value)
		})
	}
	return out
}

// readCSV reads a vendored CSV, checks its header and returns its records without it.
func readCSV(fsys fs.FS, name, header string) ([][]string, error) {
	raw, err := fs.ReadFile(fsys, name)
	if err != nil {
		return nil, err
	}
	r := csv.NewReader(bytes.NewReader(raw))
	r.FieldsPerRecord = strings.Count(header, ",") + 1
	records, err := r.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	if len(records) == 0 || strings.Join(records[0], ",") != header {
		return nil, fmt.Errorf("%s: the header is not %q", name, header)
	}
	return records[1:], nil
}

// entityRow checks a record's iso2 and reads its entity URI as a QID; i is the record's index after the header.
func entityRow(name string, i int, iso2, field, uri string) (string, error) {
	if !iso2Re.MatchString(iso2) {
		return "", fmt.Errorf("%s:%d: iso2 %q is not two capital letters", name, i+2, iso2)
	}
	qid, ok := strings.CutPrefix(uri, entityPrefix)
	if !ok || !qidRe.MatchString(qid) {
		return "", fmt.Errorf("%s:%d: %s %q is no Wikidata item", name, i+2, field, uri)
	}
	return qid, nil
}
