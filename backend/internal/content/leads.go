package content

import (
	"fmt"
	"io/fs"
	"path"
	"regexp"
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
	records, err := readCSV(fsys, LeadsManifestPath, leadsHeader)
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

// CitedLeads returns the vendored leads, in either language, of the article a lead id names; none for an empty id.
// A text is checked against the one in its own language.
func CitedLeads(leads []Lead, id string) []Lead {
	m := leadIDRe.FindStringSubmatch(id)
	if m == nil {
		return nil
	}
	var cited []Lead
	for _, l := range leads {
		if l.Entity == m[2] {
			cited = append(cited, l)
		}
	}
	return cited
}
