package cache

import (
	"testing"
	"time"
)

type mockTicker struct {
	c chan time.Time
}

func (m *mockTicker) Chan() <-chan time.Time { return m.c }
func (m *mockTicker) Stop()                 {}

func TestSet(t *testing.T) {
	t.Run("sets a key that can be retrieved", func(t *testing.T) {
		c := &Cache{data: make(map[string]CacheItem)}
		c.Set("key", "value", time.Minute)

		got, ok := c.Get("key")
		if !ok || got != "value" {
			t.Errorf("expected (value, true), got (%q, %v)", got, ok)
		}
	})

	t.Run("overwrites an existing key", func(t *testing.T) {
		c := &Cache{data: make(map[string]CacheItem)}
		c.Set("key", "first", time.Minute)
		c.Set("key", "second", time.Minute)

		got, ok := c.Get("key")
		if !ok || got != "second" {
			t.Errorf("expected (second, true), got (%q, %v)", got, ok)
		}
	})
}

func TestGet(t *testing.T) {
	t.Run("returns value for existing non-expired key", func(t *testing.T) {
		c := &Cache{data: make(map[string]CacheItem)}
		c.Set("key", "value", time.Minute)

		got, ok := c.Get("key")
		if !ok || got != "value" {
			t.Errorf("expected (value, true), got (%q, %v)", got, ok)
		}
	})

	t.Run("returns empty for missing key", func(t *testing.T) {
		c := &Cache{data: make(map[string]CacheItem)}

		got, ok := c.Get("missing")
		if ok || got != "" {
			t.Errorf("expected (\"\", false), got (%q, %v)", got, ok)
		}
	})

	t.Run("returns empty for expired key", func(t *testing.T) {
		c := &Cache{data: make(map[string]CacheItem)}
		c.Set("key", "value", -time.Second)

		got, ok := c.Get("key")
		if ok || got != "" {
			t.Errorf("expected (\"\", false), got (%q, %v)", got, ok)
		}
	})
}

func TestDelete(t *testing.T) {
	t.Run("returns value and removes key", func(t *testing.T) {
		c := &Cache{data: make(map[string]CacheItem)}
		c.Set("key", "value", time.Minute)

		got := c.Delete("key")
		if got != "value" {
			t.Errorf("expected value, got %q", got)
		}
	})

	t.Run("returns empty for non-existent key", func(t *testing.T) {
		c := &Cache{data: make(map[string]CacheItem)}

		got := c.Delete("missing")
		if got != "" {
			t.Errorf("expected \"\", got %q", got)
		}
	})

	t.Run("key is not retrievable after deletion", func(t *testing.T) {
		c := &Cache{data: make(map[string]CacheItem)}
		c.Set("key", "value", time.Minute)
		c.Delete("key")

		got, ok := c.Get("key")
		if ok || got != "" {
			t.Errorf("expected (\"\", false), got (%q, %v)", got, ok)
		}
	})
}

func TestCleanup(t *testing.T) {
	t.Run("removes expired items on tick", func(t *testing.T) {
		c := &Cache{data: make(map[string]CacheItem)}
		c.Set("expired", "value", -time.Second)

		ticker := &mockTicker{c: make(chan time.Time, 1)}
		go c.Cleanup(ticker)

		ticker.c <- time.Now()
		time.Sleep(10 * time.Millisecond)
		ticker.Stop()

		_, ok := c.Get("expired")
		if ok {
			t.Error("expected expired key to be removed after cleanup")
		}
	})

	t.Run("keeps non-expired items on tick", func(t *testing.T) {
		c := &Cache{data: make(map[string]CacheItem)}
		c.Set("valid", "value", time.Minute)

		ticker := &mockTicker{c: make(chan time.Time, 1)}
		go c.Cleanup(ticker)

		ticker.c <- time.Now()
		time.Sleep(10 * time.Millisecond)
		ticker.Stop()

		got, ok := c.Get("valid")
		if !ok || got != "value" {
			t.Errorf("expected (value, true), got (%q, %v)", got, ok)
		}
	})
}
