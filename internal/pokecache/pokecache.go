// Package pokecache provides a simple in-memory cache with a reaping
// mechanism to remove old entries.
package pokecache

import (
	"sync"
	"time"
)

// Cache is a simple in-memory cache that stores byte slices with string keys.
// The cache is map based and protected by a mutex for concurrent access.
type Cache struct {
	cache map[string]cacheEntry
	mux   *sync.Mutex
}

// cacheEntry represents a single entry in the cache, storing the value and
// the time it was created.
type cacheEntry struct {
	val       []byte
	createdAt time.Time
}

// NewCache creates a new Cache instance and starts the reaping loop with the
// specified interval for removing old entries.
// The interval determines how long entries will be kept in the cache before
// they are considered stale and removed.
func NewCache(interval time.Duration) Cache {
	c := Cache{
		cache: make(map[string]cacheEntry),
		mux:   &sync.Mutex{},
	}

	go c.reapLoop(interval)

	return c
}

// Add adds a new entry to the cache with the specified key and value.
// The value is stored as a byte slice, and the creation time is recorded.
// This method locks the cache to ensure thread safety during the update.
func (c *Cache) Add(key string, val []byte) {
	c.mux.Lock()
	defer c.mux.Unlock()
	c.cache[key] = cacheEntry{
		val:       val,
		createdAt: time.Now().UTC(),
	}
}

// Get retrieves the value associated with the specified key from the cache.
// It returns the value as a byte slice and a boolean indicating whether the
// key exists in the cache. This method locks the cache to ensure thread safety
// during the read operation.
func (c *Cache) Get(key string) ([]byte, bool) {
	c.mux.Lock()
	defer c.mux.Unlock()
	entry, exists := c.cache[key]
	return entry.val, exists
}

// reapLoop continuously runs in the background, periodically calling the reap
// method to remove old entries from the cache. The interval parameter determines
// how often the reaping process runs, and it uses a ticker to trigger the
// reaping at regular intervals.
func (c *Cache) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	for range ticker.C {
		c.reap(time.Now().UTC(), interval)
	}
}

// reap removes entries from the cache that were created before the specified
// time. It iterates through the cache and deletes entries that are older than
// the specified duration. This method locks the cache to ensure thread safety
// during the update.
func (c *Cache) reap(now time.Time, last time.Duration) {
	c.mux.Lock()
	defer c.mux.Unlock()
	for key, entry := range c.cache {
		if entry.createdAt.Before(now.Add(-last)) {
			delete(c.cache, key)
		}
	}
}
