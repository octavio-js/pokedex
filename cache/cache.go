package cache

import (
	"sync"
	"time"
)

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

type Cache struct {
	caches   map[string]cacheEntry
	mu       sync.Mutex
	interval time.Duration
}

func NewCache(interval time.Duration) (newCache *Cache) {
	nCache := Cache{
		caches:   map[string]cacheEntry{},
		interval: interval,
	}

	go nCache.reapLoop()

	return &nCache
}

func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()

	newCache := cacheEntry{
		createdAt: time.Now(),
		val:       val,
	}
	c.caches[key] = newCache
}

func (c *Cache) Get(key string) (info []byte, found bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	val, ok := c.caches[key]
	if !ok {
		return []byte{}, false
	}

	return val.val, true
}

func (c *Cache) reapLoop() {
	ticker := time.NewTicker(c.interval)

	for range ticker.C {
		c.mu.Lock()
		for k, v := range c.caches {
			duration := time.Since(v.createdAt)
			if duration > c.interval {
				delete(c.caches, k)
			}
		}
		c.mu.Unlock()
	}
}
