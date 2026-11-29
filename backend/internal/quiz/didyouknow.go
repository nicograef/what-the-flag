package quiz

import (
	"crypto/sha256"
	"encoding/binary"

	"github.com/nicograef/what-the-flag/internal/country"
)

// DidYouKnow is the did-you-know card of a missed run, about the missed question's target:
// exactly one of a shipped fact and a shipped phrase set.
type DidYouKnow struct {
	Fact    *country.Fact
	Phrases *country.PhraseSet
}

// PickDidYouKnow returns the card for a run that ended with reason on a question about target, or nil for a
// completed run and a target without shipped content. The run id seeds the pick, so a run always shows the same card.
func PickDidYouKnow(target *country.Country, reason EndReason, id RunID) *DidYouKnow {
	if reason != EndWrong && reason != EndTimeout {
		return nil
	}
	facts, sets := len(target.Facts), len(target.PhraseSets)
	if facts == 0 && sets == 0 {
		return nil
	}
	sum := sha256.Sum256(id[:])
	phrases := sets > 0 && (facts == 0 || sum[0]&1 == 1)
	n := uint64(facts)
	if phrases {
		n = uint64(sets)
	}
	i := binary.BigEndian.Uint64(sum[8:16]) % n
	if phrases {
		return &DidYouKnow{Phrases: &target.PhraseSets[i]}
	}
	return &DidYouKnow{Fact: &target.Facts[i]}
}
