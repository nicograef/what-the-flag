package preview

import (
	"container/list"
	"context"
	"sync"
)

const (
	// cacheSize is how many encoded previews the renderer keeps, least recently used out first.
	cacheSize = 256
	// renderSlots is how many renders run at once: one, so a render storm leaves the host's second core free.
	renderSlots = 1
)

// Renderer renders previews through a cache, one render at a time.
type Renderer struct {
	mu      sync.Mutex
	order   *list.List // of *entry, most recently used first
	entries map[cacheKey]*list.Element
	slots   chan struct{}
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
// It returns ctx's error when ctx ends first.
func (r *Renderer) PNG(ctx context.Context, card Card, locale Locale) ([]byte, error) {
	key := cacheKey{card: card, locale: locale}
	if png, ok := r.cached(key); ok {
		return png, nil
	}
	select {
	case r.slots <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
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
