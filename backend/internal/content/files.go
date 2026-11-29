package content

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strings"

	"github.com/nicograef/what-the-flag/internal/country"
)

// Repo-relative paths of the content files.
const (
	GeneratedDir          = "data/generated"
	DerivedFactsPath      = GeneratedDir + "/facts.derived.json"
	DerivedPhraseSetsPath = GeneratedDir + "/phrase-sets.derived.json"
	CuratedFactsPath      = "data/facts.json"
	CuratedPhraseSetsPath = "data/phrase-sets.json"
	DraftedFactsPath      = "data/drafted/facts.drafted.json"
)

// CuratedPath returns the curated file of a content kind, empty for an unknown kind.
func CuratedPath(kind string) string {
	return map[string]string{KindFact: CuratedFactsPath, KindPhrases: CuratedPhraseSetsPath}[kind]
}

// Files holds every content file and the vendored sources content derives from, their entries in file order.
type Files struct {
	DerivedFacts      []Item
	DerivedPhraseSets []Item
	Facts             []Judgement
	PhraseSets        []Judgement
	// WiktionaryCodes maps a catalogue language code to the code, and optionally the script, Wiktionary lists it under.
	WiktionaryCodes map[string]WiktionaryCode
	Geography       []GeographyRow
	// Drafts and Calls hold the drafted file.
	Drafts    []Draft
	Calls     map[string]CallRecord
	Heritage  []HeritageRow
	Sitelinks []SitelinkRow
	Leads     []Lead
}

// Draft is a drafted fact: an item with its statement refs, the id of the lead it was drafted from, empty for none,
// and the model and contract version that drafted it.
type Draft struct {
	Item
	Lead     string
	Model    string
	Contract string
}

// CallRecord is a draft call's entry in the drafted file, keyed by country code; a call with the same inputs hash
// is skipped.
type CallRecord struct {
	InputsHash string `json:"inputsHash"`
	Contract   string `json:"contract"`
	Model      string `json:"model"`
}

// WiktionaryCode is the Wiktionary language code and, where its table lists several, the script a catalogue code takes.
type WiktionaryCode struct {
	Code   string `json:"code"`
	Script string `json:"script,omitempty"`
}

// itemJSON is an item as its generated file holds it: a fact has a text, a phrase set its language and words.
type itemJSON struct {
	ID       string            `json:"id"`
	Text     country.Names     `json:"text,omitzero"`
	Language string            `json:"language,omitempty"`
	Lang     string            `json:"lang,omitempty"`
	Dir      string            `json:"dir,omitempty"`
	Words    []country.Word    `json:"words,omitempty"`
	Source   country.Source    `json:"source"`
	Basis    map[string]string `json:"basis"`
	Hash     string            `json:"hash"`
}

func (it itemJSON) item() Item {
	return Item{ID: it.ID, Text: it.Text, Language: it.Language, Lang: it.Lang, Dir: it.Dir, Words: it.Words, Source: it.Source, Basis: it.Basis}
}

// Load reads every content file from a file system rooted at the repository, for readers of the committed state.
// An absent generated or drafted file reads as empty; the curated files and the vendored sources must exist.
func Load(fsys fs.FS) (Files, error) {
	f, err := LoadInputs(fsys)
	if err != nil {
		return Files{}, err
	}
	if f.DerivedFacts, err = readItems(fsys, DerivedFactsPath); err != nil {
		return Files{}, err
	}
	if f.DerivedPhraseSets, err = readItems(fsys, DerivedPhraseSetsPath); err != nil {
		return Files{}, err
	}
	return f, nil
}

// LoadInputs reads the curated and drafted files and the vendored sources, for the importer, which renders the
// generated files itself.
func LoadInputs(fsys fs.FS) (Files, error) {
	var f Files
	var facts struct {
		Judgements []Judgement `json:"judgements"`
	}
	if err := readCurated(fsys, CuratedFactsPath, &facts, &facts.Judgements); err != nil {
		return Files{}, err
	}
	f.Facts = facts.Judgements
	var phrases struct {
		Judgements      []Judgement               `json:"judgements"`
		WiktionaryCodes map[string]WiktionaryCode `json:"wiktionaryCodes"`
	}
	if err := readCurated(fsys, CuratedPhraseSetsPath, &phrases, &phrases.Judgements); err != nil {
		return Files{}, err
	}
	if phrases.WiktionaryCodes == nil {
		return Files{}, fmt.Errorf("%s: no wiktionaryCodes object", CuratedPhraseSetsPath)
	}
	f.PhraseSets, f.WiktionaryCodes = phrases.Judgements, phrases.WiktionaryCodes
	var err error
	if f.Geography, err = ReadGeography(fsys); err != nil {
		return Files{}, err
	}
	if f.Drafts, f.Calls, err = ReadDrafted(fsys); err != nil {
		return Files{}, err
	}
	if f.Heritage, err = ReadHeritage(fsys); err != nil {
		return Files{}, err
	}
	if f.Sitelinks, err = ReadSitelinks(fsys); err != nil {
		return Files{}, err
	}
	if f.Leads, err = ReadLeads(fsys); err != nil {
		return Files{}, err
	}
	return f, nil
}

// readCurated decodes a curated file into v, whose judgements must hold an array.
func readCurated(fsys fs.FS, name string, v any, judgements *[]Judgement) error {
	if err := readStrict(fsys, name, v); err != nil {
		return err
	}
	if *judgements == nil {
		return fmt.Errorf("%s: no judgements array", name)
	}
	return nil
}

func readItems(fsys fs.FS, name string) ([]Item, error) {
	var file struct {
		Items []itemJSON `json:"items"`
	}
	if err := readStrict(fsys, name, &file); errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	items := make([]Item, len(file.Items))
	for i, it := range file.Items {
		items[i] = it.item()
		if h := items[i].Hash(); it.Hash != h {
			return nil, fmt.Errorf("%s: %s: hash %q is not the item's hash %q", name, it.ID, it.Hash, h)
		}
	}
	return items, nil
}

// draftJSON is a draft as the drafted file holds it.
type draftJSON struct {
	itemJSON
	Refs     []Ref  `json:"refs"`
	Lead     string `json:"lead"`
	Model    string `json:"model"`
	Contract string `json:"contract"`
}

// ReadDrafted reads the drafted file's drafts, each checked against its hash, and its calls map; an absent file reads as empty.
func ReadDrafted(fsys fs.FS) ([]Draft, map[string]CallRecord, error) {
	var file struct {
		Items []draftJSON           `json:"items"`
		Calls map[string]CallRecord `json:"calls"`
	}
	if err := readStrict(fsys, DraftedFactsPath, &file); errors.Is(err, fs.ErrNotExist) {
		return nil, map[string]CallRecord{}, nil
	} else if err != nil {
		return nil, nil, err
	}
	drafts := make([]Draft, len(file.Items))
	for i, d := range file.Items {
		it := d.item()
		it.Refs = d.Refs
		if h := it.Hash(); d.Hash != h {
			return nil, nil, fmt.Errorf("%s: %s: hash %q is not the draft's hash %q", DraftedFactsPath, d.ID, d.Hash, h)
		}
		drafts[i] = Draft{Item: it, Lead: d.Lead, Model: d.Model, Contract: d.Contract}
	}
	if file.Calls == nil {
		file.Calls = map[string]CallRecord{}
	}
	return drafts, file.Calls, nil
}

// readStrict decodes a JSON file into v and rejects unknown fields and trailing data.
func readStrict(fsys fs.FS, name string, v any) error {
	raw, err := fs.ReadFile(fsys, name)
	if err != nil {
		return err
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	if dec.More() {
		return fmt.Errorf("%s: data after the top-level value", name)
	}
	return nil
}

// MarshalItems renders a generated file: its items sorted by id, each with its hash.
func MarshalItems(items []Item) ([]byte, error) {
	sorted := slices.SortedFunc(slices.Values(items), func(a, b Item) int { return strings.Compare(a.ID, b.ID) })
	file := struct {
		Items []itemJSON `json:"items"`
	}{Items: make([]itemJSON, len(sorted))}
	for i, it := range sorted {
		file.Items[i] = itemJSON{
			ID: it.ID, Text: it.Text, Language: it.Language, Lang: it.Lang, Dir: it.Dir, Words: it.Words,
			Source: it.Source, Basis: it.Basis, Hash: it.Hash(),
		}
	}
	raw, err := json.MarshalIndent(file, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(raw, '\n'), nil
}

// MarshalDrafted renders the drafted file: its drafts sorted by id, each with its hash, and the calls map.
func MarshalDrafted(drafts []Draft, calls map[string]CallRecord) ([]byte, error) {
	sorted := slices.SortedFunc(slices.Values(drafts), func(a, b Draft) int { return strings.Compare(a.ID, b.ID) })
	file := struct {
		Items []draftJSON           `json:"items"`
		Calls map[string]CallRecord `json:"calls"`
	}{Items: make([]draftJSON, len(sorted)), Calls: calls}
	if file.Calls == nil {
		file.Calls = map[string]CallRecord{}
	}
	for i, d := range sorted {
		file.Items[i] = draftJSON{
			itemJSON: itemJSON{ID: d.ID, Text: d.Text, Source: d.Source, Basis: d.Basis, Hash: d.Hash()},
			Refs:     d.Refs, Lead: d.Lead, Model: d.Model, Contract: d.Contract,
		}
	}
	raw, err := json.MarshalIndent(file, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(raw, '\n'), nil
}
