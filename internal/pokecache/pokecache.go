package pokecache

import (
	"time"
	"sync"
)

type Cache struct {
	 data map[string]cacheEntry
	 mu sync.Mutex
	 interval time.Duration
}

type cacheEntry struct {
	createdAt time.Time
	val []byte
}

func NewCache(interval time.Duration) *Cache {
	var cache Cache
	cache.interval = interval 
	cache.data = make(map[string]cacheEntry)
	go cache.reapLoop()
	return &cache
}

func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	c.data[key] = cacheEntry{
		createdAt: time.Now(),
		val: val,
	}
	c.mu.Unlock()
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	if d, ok := c.data[key]; ok {
		c.mu.Unlock()
		return d.val, true
	}
	c.mu.Unlock()
	return nil, false
}

func (c *Cache) reapLoop() {
	ticker := time.NewTicker(c.interval)
	for range ticker.C {
		c.mu.Lock()
		for k, v := range c.data {
			if time.Since(v.createdAt) > c.interval {
				delete(c.data, k)
			}
		}
	c.mu.Unlock()	
	}
}