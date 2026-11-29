package content

import (
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strings"
)

// The vendored Wikipedia leads: a manifest and one plain-text file per lead, under CC BY-SA 4.0.
const (
	LeadsDir          = "data/sources/wikipedia"
	LeadsManifestPath = LeadsDir + "/manifest.csv"
	leadsHeader       = "id,lang,title,revision,url"
)

var (
	leadIDRe   = regexp.MustCompile(`^(de|en):(Q[1-9]\d*)$`)
	revisionRe = regexp.MustCompile(`^[1-9]\d*$`)
)

// Lead is the plain-text lead section of a Wikipedia article at the revision the manifest records.
type Lead struct {
	ID     string // <lang>:<QID>
	Lang   string
	Entity string // the QID of the article's subject
	Title  string
	// Revision is the article revision the text was taken from.
	Revision string
	URL      string
	Text     string
}

// ReadLeads reads the leads manifest and each lead's text, and rejects a malformed or repeated id, an id whose
// language differs from its lang, a revision that is no id, a URL off the language's Wikipedia, or an empty text.
func ReadLeads(fsys fs.FS) ([]Lead, error) {
	records, err := ReadCSV(fsys, LeadsManifestPath, leadsHeader)
	if err != nil {
		return nil, err
	}
	leads := make([]Lead, len(records))
	seen := map[string]bool{}
	for i, rec := range records {
		line := i + 2
		l := Lead{ID: rec[0], Lang: rec[1], Title: rec[2], Revision: rec[3], URL: rec[4]}
		m := leadIDRe.FindStringSubmatch(l.ID)
		switch {
		case m == nil:
			return nil, fmt.Errorf("%s:%d: id %q is not <de|en>:<QID>", LeadsManifestPath, line, l.ID)
		case m[1] != l.Lang:
			return nil, fmt.Errorf("%s:%d: id %s has lang %q", LeadsManifestPath, line, l.ID, l.Lang)
		case seen[l.ID]:
			return nil, fmt.Errorf("%s:%d: id %s occurs twice", LeadsManifestPath, line, l.ID)
		case !revisionRe.MatchString(l.Revision):
			return nil, fmt.Errorf("%s:%d: %s: revision %q is no revision id", LeadsManifestPath, line, l.ID, l.Revision)
		case !strings.HasPrefix(l.URL, "https://"+l.Lang+".wikipedia.org/wiki/"):
			return nil, fmt.Errorf("%s:%d: %s: url %q is no %s Wikipedia article", LeadsManifestPath, line, l.ID, l.URL, l.Lang)
		}
		seen[l.ID] = true
		l.Entity = m[2]
		raw, err := fs.ReadFile(fsys, path.Join(LeadsDir, l.Lang, l.Entity+".txt"))
		if err != nil {
			return nil, fmt.Errorf("%s:%d: %s: %w", LeadsManifestPath, line, l.ID, err)
		}
		if l.Text = strings.TrimSpace(string(raw)); l.Text == "" {
			return nil, fmt.Errorf("%s:%d: %s: the lead is empty", LeadsManifestPath, line, l.ID)
		}
		leads[i] = l
	}
	return leads, nil
}

// CountryLeads returns the leads a country's draft call sends, and so the leads its drafts must not copy: its own
// article's, then those of its top heritage sites in rank order, each de before en. A country without a sitelinks row
// has none.
func CountryLeads(f Files, code string) []Lead {
	i := slices.IndexFunc(f.Sitelinks, func(s SitelinkRow) bool { return s.Code == code })
	if i < 0 {
		return nil
	}
	entities := []string{f.Sitelinks[i].Item}
	for _, s := range TopSites(f.Heritage, code) {
		entities = append(entities, s.Site)
	}
	byID := map[string]Lead{}
	for _, l := range f.Leads {
		byID[l.ID] = l
	}
	var leads []Lead
	for _, e := range entities {
		for _, lang := range []string{"de", "en"} {
			if l, ok := byID[lang+":"+e]; ok {
				leads = append(leads, l)
			}
		}
	}
	return leads
}
