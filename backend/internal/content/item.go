// Package content resolves generated and curated content items into the items the catalogue ships.
// It is pure: it reads only through an fs.FS and writes nothing.
package content

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"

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

// Item is one generated content item.
type Item struct {
	ID     string
	Text   country.Names
	Source country.Source
	// Basis holds what the item rests on; a derived item's literal inputs and the numbers its text shows.
	Basis map[string]string
}

// Hash returns the first 12 hex characters of the SHA-256 over the item's canonical text and source.
// Basis stays out, so a changed input that leaves the text alone keeps every judgement.
func (it Item) Hash() string {
	return hashOf(it.Text, it.Source)
}

func hashOf(text country.Names, source country.Source) string {
	raw, err := json.Marshal(struct {
		Text   country.Names  `json:"text"`
		Source country.Source `json:"source"`
	}{text, source})
	if err != nil {
		panic(err) // two string structs always marshal
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])[:12]
}

// Status is a judgement's status in a curated file, or an item's resolved status.
type Status string

const (
	StatusGenerated Status = "generated"
	StatusAccepted  Status = "accepted"
	StatusEdited    Status = "edited"
	StatusRejected  Status = "rejected"
	StatusWritten   Status = "written"
	StatusStale     Status = "stale"
	StatusInvalid   Status = "invalid"
)

// Judgement is one curated entry: it accepts, edits or rejects a generated item, or writes one.
type Judgement struct {
	ID     string          `json:"id"`
	Status Status          `json:"status"`
	Hash   string          `json:"hash,omitempty"`
	Text   *country.Names  `json:"text,omitempty"`
	Source *country.Source `json:"source,omitempty"`
	Reason string          `json:"reason,omitempty"`
}

// ID is a parsed content id.
type ID struct {
	Kind string // "fact"
	Code string // the pool code
	Key  string
}

var factIDRe = regexp.MustCompile(`^fact\.([A-Z]{2})\.([a-z0-9]+(?:-[a-z0-9]+)*|[QP][0-9]+)$`)

// ParseID reads a fact id, fact.<CC>.<key>; the key is kebab-case or a Wikidata anchor such as Q42 or P610.
func ParseID(id string) (ID, error) {
	m := factIDRe.FindStringSubmatch(id)
	if m == nil {
		return ID{}, fmt.Errorf("id %q is not fact.<CC>.<key> with a kebab-case or Wikidata key", id)
	}
	return ID{Kind: "fact", Code: m[1], Key: m[2]}, nil
}
