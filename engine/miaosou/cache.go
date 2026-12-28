package miaosou

import (
	"sync"
	"time"
)

type sourceCacheEntry struct {
	items     []RawItem
	cursor    string
	expiresAt time.Time
	lastUsed  time.Time
}

type inflightCall struct {
	done   chan struct{}
	items  []RawItem
	cursor string
	err    error
}

// SourceResultCache provides a bounded TTL in-memory cache with in-flight deduplication
// so mode switches (e.g. Telegram -> All), repeated queries, and concurrent identical fetches
// hit memory in 0 ms without hammering upstream sites.
type SourceResultCache struct {
	mu       sync.Mutex
	maxItems int
	ttl      time.Duration
	entries  map[string]sourceCacheEntry
	inflight map[string]*inflightCall
}

var defaultSourceCache = NewSourceResultCache(640, 3*time.Minute)

// NewSourceResultCache creates a bounded TTL source cache.
func NewSourceResultCache(maxItems int, ttl time.Duration) *SourceResultCache {
	if maxItems <= 0 {
		maxItems = 512
	}
	if ttl <= 0 {
		ttl = 3 * time.Minute
	}
	return &SourceResultCache{
		maxItems: maxItems,
		ttl:      ttl,
		entries:  make(map[string]sourceCacheEntry, 128),
		inflight: make(map[string]*inflightCall, 32),
	}
}

// Do returns cached results when fresh, deduplicates concurrent in-flight calls for the same key,
// and caches non-error results (with shorter TTL for empty hits to avoid stale negatives).
func (c *SourceResultCache) Do(key string, bypass bool, fn func() ([]RawItem, string, error)) ([]RawItem, string, bool, error) {
	now := time.Now()
	if !bypass {
		c.mu.Lock()
		if ent, ok := c.entries[key]; ok && now.Before(ent.expiresAt) {
			ent.lastUsed = now
			c.entries[key] = ent
			itemsCopy := cloneRawItems(ent.items)
			cur := ent.cursor
			c.mu.Unlock()
			return itemsCopy, cur, true, nil
		}
		if call, ok := c.inflight[key]; ok {
			c.mu.Unlock()
			<-call.done
			return cloneRawItems(call.items), call.cursor, call.err == nil, call.err
		}
		call := &inflightCall{done: make(chan struct{})}
		c.inflight[key] = call
		c.mu.Unlock()

		items, cursor, err := fn()
		call.items = items
		call.cursor = cursor
		call.err = err
		close(call.done)

		c.mu.Lock()
		delete(c.inflight, key)
		if err == nil {
			ttl := c.ttl
			if len(items) == 0 {
				ttl = 45 * time.Second
			}
			c.putLocked(key, items, cursor, time.Now().Add(ttl))
		}
		c.mu.Unlock()
		return cloneRawItems(items), cursor, false, err
	}

	items, cursor, err := fn()
	if err == nil {
		c.mu.Lock()
		ttl := c.ttl
		if len(items) == 0 {
			ttl = 45 * time.Second
		}
		c.putLocked(key, items, cursor, time.Now().Add(ttl))
		c.mu.Unlock()
	}
	return items, cursor, false, err
}

func (c *SourceResultCache) putLocked(key string, items []RawItem, cursor string, expiresAt time.Time) {
	now := time.Now()
	if len(c.entries) >= c.maxItems {
		// Evict expired first; if still full, evict oldest-used 25%
		for k, v := range c.entries {
			if now.After(v.expiresAt) {
				delete(c.entries, k)
			}
		}
		for len(c.entries) >= c.maxItems {
			var oldestKey string
			var oldestTime time.Time
			for k, v := range c.entries {
				if oldestKey == "" || v.lastUsed.Before(oldestTime) {
					oldestKey = k
					oldestTime = v.lastUsed
				}
			}
			if oldestKey == "" {
				break
			}
			delete(c.entries, oldestKey)
		}
	}
	c.entries[key] = sourceCacheEntry{
		items:     cloneRawItems(items),
		cursor:    cursor,
		expiresAt: expiresAt,
		lastUsed:  now,
	}
}

// Clear removes all cached entries (useful in tests or manual cache flush).
func (c *SourceResultCache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries = make(map[string]sourceCacheEntry, 128)
}

func cloneRawItems(in []RawItem) []RawItem {
	if len(in) == 0 {
		return nil
	}
	out := make([]RawItem, len(in))
	copy(out, in)
	return out
}
