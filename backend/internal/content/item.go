// Package content resolves generated and curated content items into the items the catalogue ships.
// It is pure: it reads only through an fs.FS and writes nothing.
package content

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/nicograef/what-the-flag/internal/country"
)

// The derived fact kinds, each the key of its facts' ids.
const (
	KindLandlocked        = "landlocked"
	KindDoublyLandlocked  = "doubly-landlocked"
	KindAreaRank          = "area-rank"
	KindAreaVsGermany     = "area-vs-germany"
	KindCurrencyShared    = "currency-shared"
	KindCallingCodeShared = "calling-code-shared"
	KindHighestPoint      = "highest-point"
	KindLowestPoint       = "lowest-point"
	KindDrivingSide       = "driving-side"
)

// derivedFactKinds holds every key a derive generator takes, so no written fact may take one.
var derivedFactKinds = []string{
	KindLandlocked, KindDoublyLandlocked, KindAreaRank, KindAreaVsGermany, KindCurrencyShared, KindCallingCodeShared,
	KindHighestPoint, KindLowestPoint, KindDrivingSide,
}

// The content kinds, each the first segment of its items' ids.
const (
	KindFact    = "fact"
	KindPhrases = "phrases"
)

// Item is one generated content item: a fact with a text, or a phrase set with its language and words.
type Item struct {
	ID       string
	Text     country.Names
	Language string
	Lang     string
	Dir      string
	Words    []country.Word
	Source   country.Source
	// Basis holds what the item rests on; a derived item's literal inputs and the numbers its text shows.
	Basis map[string]string
	// Refs are the statement refs a draft cites, nil for any other item.
	Refs []Ref
}

// Hash returns the first 12 hex characters of the SHA-256 over the item's canonical text, words, source and refs.
// Basis, Lang and Dir stay out, so a changed input that leaves the text and words alone keeps every judgement.
func (it Item) Hash() string {
	raw, err := json.Marshal(struct {
		Text   country.Names  `json:"text,omitzero"`
		Words  []country.Word `json:"words,omitempty"`
		Source country.Source `json:"source"`
		Refs   []Ref          `json:"refs,omitempty"`
	}{it.Text, it.Words, it.Source, it.Refs})
	if err != nil {
		panic(err) // string structs always marshal
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])[:12]
}

// Status is a judgement's status in a curated file, or an item's resolved status.
type Status string

// The statuses a judgement records or an item resolves to.
const (
	StatusGenerated Status = "generated"
	StatusAccepted  Status = "accepted"
	StatusEdited    Status = "edited"
	StatusRejected  Status = "rejected"
	StatusWritten   Status = "written"
	StatusStale     Status = "stale"
	// StatusUnverified is a draft whose fact check fails against the current vendored data.
	StatusUnverified Status = "unverified"
	StatusInvalid    Status = "invalid"
)

// Judgement is one curated entry: it accepts, edits or rejects a generated item, or writes one.
// A fact's edit or write carries a text; a phrase set's carries words, and a written set also its lang and dir.
type Judgement struct {
	ID     string          `json:"id"`
	Status Status          `json:"status"`
	Hash   string          `json:"hash,omitempty"`
	Text   *country.Names  `json:"text,omitempty"`
	Words  []country.Word  `json:"words,omitempty"`
	Lang   string          `json:"lang,omitempty"`
	Dir    string          `json:"dir,omitempty"`
	Source *country.Source `json:"source,omitempty"`
	Reason string          `json:"reason,omitempty"`
}

// ID is a parsed content id.
type ID struct {
	Kind string // KindFact or KindPhrases
	// Code is a fact's pool code, or the pool code a phrase set is limited to, empty for an unlimited one.
	Code string
	Key  string // a fact's key
	Lang string // a phrase set's catalogue language code
}

var (
	factIDRe    = regexp.MustCompile(`^fact\.([A-Z]{2})\.([a-z0-9]+(?:-[a-z0-9]+)*|[QP][0-9]+)$`)
	phrasesIDRe = regexp.MustCompile(`^phrases\.([a-z]{2,3}(?:-[A-Z]{2})?)(?:\.([A-Z]{2}))?$`)
)

// ParseID reads a content id, dispatching on its first segment: a fact id, fact.<CC>.<key>, whose key is kebab-case
// or a Wikidata anchor such as Q42 or P610; or a phrase-set id, phrases.<lang> or phrases.<lang>.<CC>.
func ParseID(id string) (ID, error) {
	kind, _, _ := strings.Cut(id, ".")
	switch kind {
	case KindFact:
		m := factIDRe.FindStringSubmatch(id)
		if m == nil {
			return ID{}, fmt.Errorf("id %q is not fact.<CC>.<key> with a kebab-case or Wikidata key", id)
		}
		return ID{Kind: KindFact, Code: m[1], Key: m[2]}, nil
	case KindPhrases:
		m := phrasesIDRe.FindStringSubmatch(id)
		if m == nil {
			return ID{}, fmt.Errorf("id %q is not phrases.<lang> or phrases.<lang>.<CC>", id)
		}
		return ID{Kind: KindPhrases, Lang: m[1], Code: m[2]}, nil
	}
	return ID{}, fmt.Errorf("id %q is of no kind: its first segment is neither %s nor %s", id, KindFact, KindPhrases)
}
