package content

import (
	"encoding/json"
	"fmt"
	"path"
	"slices"
	"strings"
)

// Stamp judges every generated item whose id matches pattern, a path.Match glob, with status and the item's
// current hash. It returns the judgements sorted by id and the stamped ids; on an error it stamps nothing.
//
// A glob stamps unjudged items and re-stamps judgements of its own status; it never overrides another
// judgement and never stamps an edited one. An exact id may turn an accepted item rejected or back, and
// re-stamps an edited judgement under status edited when its numbers pass the number check.
func Stamp(judgements []Judgement, res Resolution, status Status, pattern string) ([]Judgement, []string, error) {
	if status != StatusAccepted && status != StatusRejected && status != StatusEdited {
		return nil, nil, fmt.Errorf("status %q is not accepted, rejected or edited", status)
	}
	if _, err := path.Match(pattern, ""); err != nil {
		return nil, nil, fmt.Errorf("ids %q: %w", pattern, err)
	}
	exact := !strings.ContainsAny(pattern, `*?[\`)
	if status == StatusEdited && !exact {
		return nil, nil, fmt.Errorf("a glob never stamps an edited judgement; name the id exactly")
	}
	out := slices.Clone(judgements)
	index := map[string]int{}
	for i, j := range out {
		if _, seen := index[j.ID]; !seen {
			index[j.ID] = i
		}
	}
	var stamped, skipped, refused []string
	for _, rs := range res.Items {
		if rs.Item == nil {
			continue // written: there is no generated hash to stamp
		}
		if ok, _ := path.Match(pattern, rs.ID); !ok {
			continue
		}
		hash := rs.Item.Hash()
		i, judged := index[rs.ID]
		var old Judgement
		if judged {
			old = out[i]
		}
		next := Judgement{ID: rs.ID, Status: status, Hash: hash}
		switch {
		case old.Status == StatusEdited:
			if status != StatusEdited {
				skipped = append(skipped, rs.ID+" is edited")
				continue
			}
			if old.Text != nil && old.Source == nil {
				if reasons := NumberCheck(*old.Text, rs.Item.Basis); len(reasons) > 0 {
					refused = append(refused, rs.ID+": the edit fails the number check: "+strings.Join(reasons, "; "))
					continue
				}
			}
			next = old
			next.Hash = hash
		case status == StatusEdited:
			refused = append(refused, rs.ID+" has no edited judgement; write its text and reason into the curated file")
			continue
		case judged && old.Status != status && !exact:
			skipped = append(skipped, fmt.Sprintf("%s is %s", rs.ID, old.Status))
			continue
		case status == StatusAccepted && len(rs.Invalid) > 0:
			refused = append(refused, rs.ID+" is invalid, so only an edit ships it: "+strings.Join(rs.Invalid, "; "))
			continue
		case old.Status == status:
			next.Reason = old.Reason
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
		return nil, nil, fmt.Errorf("%s", msg)
	}
	slices.SortStableFunc(out, func(a, b Judgement) int { return strings.Compare(a.ID, b.ID) })
	return out, stamped, nil
}

// MarshalCurated renders a curated file: its judgements sorted by id, two-space indented, with a final newline.
func MarshalCurated(judgements []Judgement) []byte {
	file := struct {
		Judgements []Judgement `json:"judgements"`
	}{Judgements: slices.SortedStableFunc(slices.Values(judgements), func(a, b Judgement) int { return strings.Compare(a.ID, b.ID) })}
	if file.Judgements == nil {
		file.Judgements = []Judgement{}
	}
	raw, err := json.MarshalIndent(file, "", "  ")
	if err != nil {
		panic(err) // judgements hold only strings
	}
	return append(raw, '\n')
}
