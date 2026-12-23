package httpapi

import (
	"net/http"
	"strconv"
	"time"

	"github.com/nicograef/what-the-flag/internal/httpx"
	"github.com/nicograef/what-the-flag/internal/ratelimit"
)

// Limits rate-limit run starts, requests on a run, other reads and link previews.
type Limits struct {
	start, run, read, preview limit
}

// NewLimits returns the limits.
func NewLimits(now func() time.Time) Limits {
	start := newLimit(60, 5*time.Second, now, "too many run starts; retry later")
	start.global = ratelimit.New(600, 100*time.Millisecond, now)
	return Limits{
		start: start,
		// Every question takes a read and an answer, so the bucket fits a school class behind one IPv4 address.
		run:     newLimit(600, 50*time.Millisecond, now, "too many run requests; retry later"),
		read:    newLimit(120, 500*time.Millisecond, now, "too many reads; retry later"),
		preview: newLimit(240, 250*time.Millisecond, now, "too many preview requests; retry later"),
	}
}

// limit holds a bucket per client key, one per network key and, unless nil, a global one.
type limit struct {
	client, network, global *ratelimit.Limiter
	refusal                 string
}

// newLimit returns a limit whose network bucket holds four times the client bucket's burst and refills four times
// as fast.
func newLimit(burst int, every time.Duration, now func() time.Time, refusal string) limit {
	return limit{client: ratelimit.New(burst, every, now), network: ratelimit.New(4*burst, every/4, now), refusal: refusal}
}

// guard answers a request that one of the limit's buckets refuses with 429 and a Retry-After in whole seconds.
func (l limit) guard(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		client, network := ratelimit.ClientKeys(r)
		steps := []ratelimit.Step{{Limiter: l.client, Key: client}}
		if network != "" {
			steps = append(steps, ratelimit.Step{Limiter: l.network, Key: network})
		}
		if l.global != nil {
			steps = append(steps, ratelimit.Step{Limiter: l.global})
		}
		if ok, wait := ratelimit.AllowAll(steps...); !ok {
			w.Header().Set("Retry-After", strconv.FormatInt(int64((wait+time.Second-1)/time.Second), 10))
			httpx.WriteError(w, r, &httpx.Error{Status: http.StatusTooManyRequests, Code: "rate_limited", Message: l.refusal})
			return
		}
		next(w, r)
	}
}
