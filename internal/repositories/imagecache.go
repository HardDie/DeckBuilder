package repositories

import (
	"sync"
	"time"
)

const (
	// linkCacheSize is how many links keep their converted image (a few MB each at most).
	linkCacheSize = 16
	// linkCacheTTL is how long a converted link is reused: long enough for the
	// dialog's preview to be followed by its save.
	linkCacheTTL = 10 * time.Minute
)

// linkCache hands the WebP of a link from the dialog's preview to its save,
// so the save does not download and convert the same link again.
// The preview always downloads fresh and puts; the save takes, which removes the
// entry, so a later save of the same link downloads again (the image may have
// changed). Only successful conversions are kept.
type linkCache struct {
	mu      sync.Mutex
	now     func() time.Time
	entries map[string]linkEntry
	order   []string // oldest first
}

type linkEntry struct {
	data  []byte
	added time.Time
}

var convertedLinks = newLinkCache(time.Now)

func newLinkCache(now func() time.Time) *linkCache {
	return &linkCache{now: now, entries: make(map[string]linkEntry)}
}

// take returns and removes the converted image of link, if it was put within linkCacheTTL.
func (c *linkCache) take(link string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.entries[link]
	if !ok {
		return nil, false
	}
	c.remove(link)
	if c.now().Sub(e.added) > linkCacheTTL {
		return nil, false
	}
	return e.data, true
}

// put stores the converted image of link, dropping the oldest entry when full.
func (c *linkCache) put(link string, data []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.remove(link)
	for len(c.order) >= linkCacheSize {
		c.remove(c.order[0])
	}
	c.entries[link] = linkEntry{data: data, added: c.now()}
	c.order = append(c.order, link)
}

// remove drops link; c.mu must be held.
func (c *linkCache) remove(link string) {
	if _, ok := c.entries[link]; !ok {
		return
	}
	delete(c.entries, link)
	for i, l := range c.order {
		if l == link {
			c.order = append(c.order[:i], c.order[i+1:]...)
			break
		}
	}
}
