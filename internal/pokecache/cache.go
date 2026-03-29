package pokecache

import (
	"sync"
	"time"
)

type cacheEntry struct {
	createdAt time.Time
	Val       []byte
}

type Cache struct {
	CacheEntries map[string]cacheEntry
	mu           *sync.Mutex
	interval     time.Duration
}

func (cache *Cache) Add(key string, val []byte) error {
	cache.mu.Lock()
	defer cache.mu.Unlock()
	cache.CacheEntries[key] = cacheEntry {
		Val:  val,
		createdAt: time.Now(),
	}
	return nil
}

func (cache *Cache) Get(key string) ([]byte, bool) {
	cache.mu.Lock()
	defer cache.mu.Unlock()
	if entry, ok := cache.CacheEntries[key]; ok {
		return entry.Val, true
	}
	return []byte{}, false
}

func NewCache(interval time.Duration) *Cache {
	cache := &Cache{
		interval: interval,
		CacheEntries: make(map[string]cacheEntry),
		mu: &sync.Mutex{},
	}
	cache.reapLoop()
	return cache
}

func (cache *Cache) reapLoop() {
	ticker := time.NewTicker(cache.interval)

	go func() {
		defer ticker.Stop()
		for range ticker.C {
			cache.mu.Lock()
			cutOff := time.Now().Add(-cache.interval)
			for key, entry := range cache.CacheEntries {
				if entry.createdAt.Before(cutOff) {
					delete(cache.CacheEntries, key)
				}
			}
			cache.mu.Unlock()
		}
	}()
}
