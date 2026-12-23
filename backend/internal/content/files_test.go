package content

import (
	"strings"
	"testing"
	"testing/fstest"
)

func TestReadStrictRejects(t *testing.T) {
	for _, tt := range []struct{ name, raw, want string }{
		{"duplicate key", `{"FR": {"reason": "a"}, "FR": {"reason": "b"}}`, `duplicate object member name "FR"`},
		{"unknown field", `{"FR": {"note": "a"}}`, `unknown object member name "note"`},
		{"trailing data", `{}}`, "after top-level value"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var v map[string]struct {
				Reason string `json:"reason"`
			}
			err := ReadStrict(fstest.MapFS{"a.json": {Data: []byte(tt.raw)}}, "a.json", &v)
			if err == nil || !strings.HasPrefix(err.Error(), "a.json: ") || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error %v, want a.json refused: %s", err, tt.want)
			}
		})
	}
}
