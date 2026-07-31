package pokecache

import (
	"sync"
	"time"
)

type Cache struct {
	Entries	map[string]cacheEntry
	Interval	time.Duration
	Mu	sync.Mutex
}

type cacheEntry struct {
	CreatedAt	time.Time
	Val	[]byte
}

func NewCache(interval time.Duration) *Cache {
	cache := &Cache{
		Entries:	make(map[string]cacheEntry, 0),
		Interval:	interval,
	}

	go cache.ReapLoop()

	return cache
}

func (cache *Cache) Add(key string, val []byte) {
	entry := cacheEntry{
		CreatedAt:	time.Now(),
		Val:	val,
	}
	cache.Mu.Lock()
	defer cache.Mu.Unlock()
	cache.Entries[key] = entry
}

func (cache *Cache) Get(key string) ([]byte, bool) {
	cache.Mu.Lock()
	value, exists := (cache.Entries)[key]
	cache.Mu.Unlock()
	if exists {
		return value.Val, true
	}
	return nil, false
}

func (cache *Cache) ReapLoop() {
	ticker := time.NewTicker(cache.Interval)

	for range ticker.C {
		for entry, _ := range cache.Entries{
			age := time.Since(cache.Entries[entry].CreatedAt)
			if age > cache.Interval {
				cache.Mu.Lock()
				delete(cache.Entries, entry)
				cache.Mu.Unlock()
			}
		}
	}
}