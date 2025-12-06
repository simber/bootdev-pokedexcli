package pokecache

import (
	"sync"
	"time"
)

type Cache struct {
	data     map[string]cacheEntry
	mtx      sync.Mutex
	interval time.Duration
}

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

func (cache *Cache) Add(key string, val []byte) {
	cache.mtx.Lock()
	cache.data[key] = cacheEntry{
		createdAt: time.Now(),
		val:       val,
	}
	cache.mtx.Unlock()
}

func (cache *Cache) Get(key string) ([]byte, bool) {
	cache.mtx.Lock()
	defer cache.mtx.Unlock()
	val, found := cache.data[key]
	if !found {
		return nil, false
	}
	return val.val, true
}

func (cache *Cache) reapLoop() {
	ticker := time.NewTicker(time.Millisecond)
	for range ticker.C {
		cache.mtx.Lock()
		for key, val := range cache.data {
			if time.Since(val.createdAt) > cache.interval {
				delete(cache.data, key)
			}
		}
		cache.mtx.Unlock()
	}
}

func NewCache(interval time.Duration) *Cache {
	cache := Cache{
		data:     make(map[string]cacheEntry),
		mtx:      sync.Mutex{},
		interval: interval,
	}
	go cache.reapLoop()
	return &cache
}
