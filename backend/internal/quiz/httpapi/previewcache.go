package httpapi

import (
	"container/list"
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"time"

	"github.com/nicograef/what-the-flag/internal/preview"
)

const (
	// cacheSize is how many encoded previews the cache keeps, least recently used out first.
	cacheSize = 256
	// renderSlots is how many renders run at once: one, so a render storm leaves the host's second core free.
	renderSlots = 1
	// maxWaiting is how many requests may wait for a render slot; the next one gets errPreviewBusy.
	maxWaiting = 8
	// maxWait bounds a wait for a slot, as the server's write timeout does not end a request's context.
	maxWait = 2 * time.Second
)

// errPreviewBusy reports that the render queue is full or a slot did not free up within maxWait.
var errPreviewBusy = errors.New("preview: the renderer is busy")

// previewCache renders previews through a cache, one render at a time and a bounded queue in front of it.
type previewCache struct {
	mu      sync.Mutex
	order   *list.List // of *cachedPreview, most recently used first
	entries map[previewKey]*list.Element
	slots   chan struct{}
	waiting atomic.Int32
}

type previewKey struct {
	card   preview.Card
	locale preview.Locale
}

type cachedPreview struct {
	key previewKey
	png []byte
}

func newPreviewCache() *previewCache {
	return &previewCache{order: list.New(), entries: map[previewKey]*list.Element{}, slots: make(chan struct{}, renderSlots)}
}

// PNG returns the card's preview in the locale from the cache, or renders it once a slot frees up.
// It returns errPreviewBusy when the queue is full or the wait runs out, and ctx's error when ctx ends first.
func (c *previewCache) PNG(ctx context.Context, card preview.Card, locale preview.Locale) ([]byte, error) {
	key := previewKey{card: card, locale: locale}
	if png, ok := c.cached(key); ok {
		return png, nil
	}
	if err := c.acquire(ctx); err != nil {
		return nil, err
	}
	defer func() { <-c.slots }()
	// A request that waited for a slot may find its preview rendered by the one it waited behind.
	if png, ok := c.cached(key); ok {
		return png, nil
	}
	png, err := preview.Render(card, locale)
	if err != nil {
		return nil, err
	}
	c.store(key, png)
	return png, nil
}

// acquire takes a render slot, waiting behind at most maxWaiting-1 others for up to maxWait.
func (c *previewCache) acquire(ctx context.Context) error {
	defer c.waiting.Add(-1)
	if c.waiting.Add(1) > maxWaiting {
		return errPreviewBusy
	}
	ctx, cancel := context.WithTimeoutCause(ctx, maxWait, errPreviewBusy)
	defer cancel()
	select {
	case c.slots <- struct{}{}:
		return nil
	case <-ctx.Done():
		return context.Cause(ctx)
	}
}

func (c *previewCache) cached(key previewKey) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	el, ok := c.entries[key]
	if !ok {
		return nil, false
	}
	c.order.MoveToFront(el)
	p, ok := el.Value.(*cachedPreview)
	if !ok {
		return nil, false
	}
	return p.png, true
}

func (c *previewCache) store(key previewKey, png []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if el, ok := c.entries[key]; ok {
		c.order.MoveToFront(el)
		return
	}
	c.entries[key] = c.order.PushFront(&cachedPreview{key: key, png: png})
	if c.order.Len() > cacheSize {
		oldest := c.order.Back()
		c.order.Remove(oldest)
		if p, ok := oldest.Value.(*cachedPreview); ok {
			delete(c.entries, p.key)
		}
	}
}
