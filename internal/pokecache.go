package pokecache

import (
	"sync"
	"time"
)

type cacheEntry struct {
	CreatedAt time.Time
	Val       []byte
}

type Cache struct {
	Cache map[string]cacheEntry
	mu    *sync.Mutex
}

func NewCache(interval time.Duration) Cache {
	cache := Cache{
		Cache: make(map[string]cacheEntry),
		mu:    &sync.Mutex{},
	}
	cache.reapLoop(interval)
	return cache
}

func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	c.Cache[key] = cacheEntry{
		Val:       val,
		CreatedAt: time.Now(),
	}
	c.mu.Unlock()
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	if val, ok := c.Cache[key]; !ok {
		c.mu.Unlock()
		return []byte{}, false
	} else {
		c.mu.Unlock()
		return val.Val, true
	}
}

func (c *Cache) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)

	go func() {
		for range ticker.C {
			for key, val := range c.Cache {
				if time.Since(val.CreatedAt) > interval {
					c.mu.Lock()
					delete(c.Cache, key)
					c.mu.Unlock()
				}
			}
		}
	}()
}
