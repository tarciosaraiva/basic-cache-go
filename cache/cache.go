package cache

import (
	"sync"
	"time"
)

type CacheItem struct {
	value      string
	expiration int64
}

type Cache struct {
	data  map[string]CacheItem
	mutex sync.RWMutex
}

// NewCache creates an instance of a cache
func NewCache() *Cache {
	cache := &Cache{
		data: make(map[string]CacheItem),
	}

	go cache.Cleanup(&realTicker{time.NewTicker(5 * time.Second)})
	return cache
}

// Set modifies the cache by adding a new item
func (c *Cache) Set(key string, value string, ttl time.Duration) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	c.data[key] = CacheItem{
		value:      value,
		expiration: time.Now().Add(ttl).UnixNano(),
	}
}

// Get retrieves a key from the cache
func (c *Cache) Get(key string) (string, bool) {
	c.mutex.RLock()
	item, ok := c.data[key]
	c.mutex.RUnlock()

	if !ok {
		return "", false
	}

	if time.Now().UnixNano() > item.expiration {
		c.deleteEntry(key)
		return "", false
	}

	return item.value, ok
}

// Delete simply deletes the item specified by key returning the value of the item
func (c *Cache) Delete(key string) string {
	c.mutex.RLock()
	item, ok := c.data[key]
	c.mutex.RUnlock()

	if !ok {
		// item does not exist or already deleted
		return ""
	}
	c.deleteEntry(key)
	return item.value
}

// Ticker is an interface for a time ticker, allowing for easy mocking in tests
type Ticker interface {
	Chan() <-chan time.Time
	Stop()
}

type realTicker struct {
	t *time.Ticker
}

func (r *realTicker) Chan() <-chan time.Time { return r.t.C }
func (r *realTicker) Stop()                 { r.t.Stop() }

// Cleanup runs a timer that constantly checks for expired entries
func (c *Cache) Cleanup(ticker Ticker) {
	defer ticker.Stop()

	for range ticker.Chan() {
		c.mutex.Lock()
		now := time.Now().UnixNano()

		for key, item := range c.data {
			if now > item.expiration {
				delete(c.data, key)
			}
		}

		c.mutex.Unlock()
	}
}

// deleteEntry is a wrapper around the delete built-in function
// that adds a mutex protection around it
func (c *Cache) deleteEntry(key string) {
	c.mutex.Lock()
	delete(c.data, key)
	c.mutex.Unlock()
}
