package content

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/nicograef/what-the-flag/internal/country"
)

// Stamp judges every generated item whose id matches pattern, a path.Match glob, with status and the item's
// current hash. It returns the judgements sorted by id and the stamped ids; on an error it stamps nothing.
//
// A glob stamps unjudged items and re-stamps judgements of its own status; it never overrides another
// judgement and never stamps an edited one. An exact id may turn an accepted item rejected or back, and
// re-stamps an edited judgement under status edited when its text passes the shipped checks against cat.
// It refuses to accept an unverified draft or an invalid item.
func Stamp(judgements []Judgement, res Resolution, cat *country.Catalogue, status Status, pattern string) ([]Judgement, []string, error) {
	exact, err := stampPattern(status, pattern)
	if err != nil {
		return nil, nil, err
	}
	out := slices.Clone(judgements)
	index := firstIndex(out)
	var stamped, skipped, refused []string
	for _, rs := range res.Items {
		if rs.Item == nil {
			continue // written: there is no generated hash to stamp
		}
		if ok, _ := path.Match(pattern, rs.ID); !ok {
			continue
		}
		i, judged := index[rs.ID]
		var old Judgement
		if judged {
			old = out[i]
		}
		next, skip, refuse := stampOne(old, judged, rs, cat, status, exact)
		switch {
		case skip != "":
			skipped = append(skipped, skip)
			continue
		case refuse != "":
			refused = append(refused, refuse)
			continue
		}
		if judged {
			out[i] = next
		} else {
			index[rs.ID] = len(out)
			out = append(out, next)
		}
		stamped = append(stamped, rs.ID)
	}
	if len(refused) > 0 {
		return nil, nil, fmt.Errorf("refused, nothing stamped:\n%s", strings.Join(refused, "\n"))
	}
	if len(stamped) == 0 {
		msg := fmt.Sprintf("ids %q match no generated item to stamp %s", pattern, status)
		if len(skipped) > 0 {
			msg += "; skipped: " + strings.Join(skipped, ", ")
		}
		return nil, nil, errors.New(msg)
	}
	slices.SortStableFunc(out, func(a, b Judgement) int { return strings.Compare(a.ID, b.ID) })
	return out, stamped, nil
}

// stampPattern checks a stamp's status and pattern and reports whether the pattern is an exact id.
func stampPattern(status Status, pattern string) (bool, error) {
	if status != StatusAccepted && status != StatusRejected && status != StatusEdited {
		return false, fmt.Errorf("status %q is not accepted, rejected or edited", status)
	}
	if _, err := path.Match(pattern, ""); err != nil {
		return false, fmt.Errorf("ids %q: %w", pattern, err)
	}
	exact := !strings.ContainsAny(pattern, `*?[\`)
	if status == StatusEdited && !exact {
		return false, errors.New("a glob never stamps an edited judgement; name the id exactly")
	}
	return exact, nil
}

// firstIndex maps each judgement id to the index of its first occurrence.
func firstIndex(judgements []Judgement) map[string]int {
	index := map[string]int{}
	for i, j := range judgements {
		if _, seen := index[j.ID]; !seen {
			index[j.ID] = i
		}
	}
	return index
}

// stampOne decides one matched item under its judgement old, if judged: the judgement it gets, or why it is skipped
// or refused. It returns exactly one of the three.
func stampOne(old Judgement, judged bool, rs Resolved, cat *country.Catalogue, status Status, exact bool) (next Judgement, skip, refuse string) {
	hash := rs.Item.Hash()
	next = Judgement{ID: rs.ID, Status: status, Hash: hash}
	switch {
	case old.Status == StatusEdited:
		if status != StatusEdited {
			return Judgement{}, rs.ID + " is edited", ""
		}
		if reasons := checkEdit(old, rs, cat); len(reasons) > 0 {
			return Judgement{}, "", rs.ID + ": the edited text cannot ship: " + strings.Join(reasons, "; ")
		}
		next = old
		next.Hash = hash
	case status == StatusEdited:
		return Judgement{}, "", rs.ID + " has no edited judgement; write its text and reason into the curated file"
	case judged && old.Status != status && !exact:
		return Judgement{}, fmt.Sprintf("%s is %s", rs.ID, old.Status), ""
	case status == StatusAccepted && len(rs.Unverified) > 0:
		return Judgement{}, "", rs.ID + " is an unverified draft, so only an edit with its own https source ships it: " +
			strings.Join(rs.Unverified, "; ")
	case status == StatusAccepted && len(rs.Invalid) > 0:
		return Judgement{}, "", rs.ID + " is invalid, so only an edit ships it: " + strings.Join(rs.Invalid, "; ")
	case old.Status == status:
		next.Reason = old.Reason
	}
	return next, "", ""
}

// checkEdit returns why an edit could not ship: a fact's runs editReasons, a phrase set's checkPhraseSet on the edited set.
func checkEdit(j Judgement, rs Resolved, cat *country.Catalogue) []string {
	it := *rs.Item
	pid, err := ParseID(it.ID)
	if err != nil {
		return []string{err.Error()}
	}
	if pid.Kind == KindPhrases {
		if j.Words == nil {
			return []string{"an edited phrase set needs words"}
		}
		set := it.phraseSet()
		set.Words = j.Words
		return checkPhraseSet(set, cat)
	}
	if j.Text == nil {
		return []string{"an edited judgement needs a text"}
	}
	pool := cat.Pool()
	i := slices.IndexFunc(pool, func(c country.Country) bool { return c.Code == pid.Code })
	if i < 0 {
		return []string{"unknown pool code " + pid.Code}
	}
	return editReasons(newCardValueGuard(cat), pool[i], j, rs)
}

// MarshalCurated renders a curated file from its current content: the judgements replaced and sorted by id, every other
// top-level key written back with its value unchanged, two-space indented, with a final newline. It keeps &, < and > as typed.
func MarshalCurated(current []byte, judgements []Judgement) ([]byte, error) {
	var file map[string]json.RawMessage
	if err := json.Unmarshal(current, &file); err != nil {
		return nil, fmt.Errorf("the curated file: %w", err)
	}
	if file == nil {
		file = map[string]json.RawMessage{}
	}
	sorted := slices.SortedStableFunc(slices.Values(judgements), func(a, b Judgement) int { return strings.Compare(a.ID, b.ID) })
	if sorted == nil {
		sorted = []Judgement{}
	}
	var list bytes.Buffer
	enc := json.NewEncoder(&list)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(sorted); err != nil {
		return nil, err
	}
	file["judgements"] = list.Bytes()
	var buf bytes.Buffer
	enc = json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(file); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
