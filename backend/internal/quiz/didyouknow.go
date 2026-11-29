package quiz

import (
	"crypto/sha256"
	"encoding/binary"

	"github.com/nicograef/what-the-flag/internal/country"
)

// DidYouKnow is the did-you-know card of a missed run: one shipped fact about the missed question's target.
type DidYouKnow struct {
	Fact *country.Fact
}

// PickDidYouKnow returns the card for a run that ended with reason on a question about target, or nil for a
// completed run and a target without shipped content. The run id seeds the pick, so a run always shows the same card.
func PickDidYouKnow(target *country.Country, reason EndReason, id RunID) *DidYouKnow {
	if (reason != EndWrong && reason != EndTimeout) || len(target.Facts) == 0 {
		return nil
	}
	sum := sha256.Sum256(id[:])
	i := binary.BigEndian.Uint64(sum[8:16]) % uint64(len(target.Facts))
	return &DidYouKnow{Fact: &target.Facts[i]}
}
