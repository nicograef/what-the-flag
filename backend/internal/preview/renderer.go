package preview

import (
	"container/list"
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"time"
)

const (
	// cacheSize is how many encoded previews the renderer keeps, least recently used out first.
	cacheSize = 256
	// renderSlots is how many renders run at once: one, so a render storm leaves the host's second core free.
	renderSlots = 1
	// maxWaiting is how many requests may wait for a render slot; the next one gets ErrBusy.
	maxWaiting = 8
	// maxWait bounds a wait for a slot, as the server's write timeout does not end a request's context.
	maxWait = 2 * time.Second
)

// ErrBusy reports that the render queue is full or a slot did not free up within maxWait.
var ErrBusy = errors.New("preview: the renderer is busy")

// Renderer renders previews through a cache, one render at a time and a bounded queue in front of it.
type Renderer struct {
	mu      sync.Mutex
	order   *list.List // of *entry, most recently used first
	entries map[cacheKey]*list.Element
	slots   chan struct{}
	waiting atomic.Int32
}

type cacheKey struct {
	card   Card
	locale Locale
}

type entry struct {
	key cacheKey
	png []byte
}

// NewRenderer returns a Renderer with an empty cache.
func NewRenderer() *Renderer {
	return &Renderer{order: list.New(), entries: map[cacheKey]*list.Element{}, slots: make(chan struct{}, renderSlots)}
}

// PNG returns the card's preview in the locale from the cache, or renders it once a slot frees up.
// It returns ErrBusy when the queue is full or the wait runs out, and ctx's error when ctx ends first.
func (r *Renderer) PNG(ctx context.Context, card Card, locale Locale) ([]byte, error) {
	key := cacheKey{card: card, locale: locale}
	if png, ok := r.cached(key); ok {
		return png, nil
	}
	if err := r.acquire(ctx); err != nil {
		return nil, err
	}
	defer func() { <-r.slots }()
	// A request that waited for a slot may find its preview rendered by the one it waited behind.
	if png, ok := r.cached(key); ok {
		return png, nil
	}
	png, err := Render(card, locale)
	if err != nil {
		return nil, err
	}
	r.store(key, png)
	return png, nil
}

// acquire takes a render slot, waiting behind at most maxWaiting-1 others for up to maxWait.
func (r *Renderer) acquire(ctx context.Context) error {
	defer r.waiting.Add(-1)
	if r.waiting.Add(1) > maxWaiting {
		return ErrBusy
	}
	ctx, cancel := context.WithTimeoutCause(ctx, maxWait, ErrBusy)
	defer cancel()
	select {
	case r.slots <- struct{}{}:
		return nil
	case <-ctx.Done():
		return context.Cause(ctx)
	}
}

func (r *Renderer) cached(key cacheKey) ([]byte, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	el, ok := r.entries[key]
	if !ok {
		return nil, false
	}
	r.order.MoveToFront(el)
	return el.Value.(*entry).png, true
}

func (r *Renderer) store(key cacheKey, png []byte) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if el, ok := r.entries[key]; ok {
		r.order.MoveToFront(el)
		return
	}
	r.entries[key] = r.order.PushFront(&entry{key: key, png: png})
	if r.order.Len() > cacheSize {
		oldest := r.order.Back()
		r.order.Remove(oldest)
		delete(r.entries, oldest.Value.(*entry).key)
	}
}
