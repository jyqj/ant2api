package cache

import (
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func TestResponseCache_MissThenFresh(t *testing.T) {
	c := NewResponseCache("test", 1*time.Second)

	// Miss on empty cache
	data, state := c.Get("key1")
	if state != CacheMiss {
		t.Errorf("expected CacheMiss, got %d", state)
	}
	if data != nil {
		t.Errorf("expected nil data, got %v", data)
	}

	// Set and get should be Fresh
	c.Set("key1", []byte("hello"))
	data, state = c.Get("key1")
	if state != CacheFresh {
		t.Errorf("expected CacheFresh, got %d", state)
	}
	if string(data) != "hello" {
		t.Errorf("expected 'hello', got '%s'", string(data))
	}
}

func TestResponseCache_Stale(t *testing.T) {
	c := NewResponseCache("test", 50*time.Millisecond)

	c.Set("key1", []byte("world"))

	// Should be Fresh immediately
	_, state := c.Get("key1")
	if state != CacheFresh {
		t.Errorf("expected CacheFresh, got %d", state)
	}

	// Wait for expiry
	time.Sleep(60 * time.Millisecond)

	data, state := c.Get("key1")
	if state != CacheStale {
		t.Errorf("expected CacheStale, got %d", state)
	}
	if string(data) != "world" {
		t.Errorf("expected 'world', got '%s'", string(data))
	}
}

func TestResponseCache_ClearAndRefresh(t *testing.T) {
	c := NewResponseCache("test", 1*time.Second)

	c.Set("key1", []byte("a"))
	c.Set("key2", []byte("b"))

	if c.Size() != 2 {
		t.Errorf("expected 2 entries, got %d", c.Size())
	}

	c.ClearAndRefresh()

	if c.Size() != 0 {
		t.Errorf("expected 0 entries after clear, got %d", c.Size())
	}

	_, state := c.Get("key1")
	if state != CacheMiss {
		t.Errorf("expected CacheMiss after clear, got %d", state)
	}
}

func TestResponseCache_GetOrFetch_Miss(t *testing.T) {
	c := NewResponseCache("test", 1*time.Second)
	var fetchCalled int32

	data, err := c.GetOrFetch("key1", func() ([]byte, error) {
		atomic.AddInt32(&fetchCalled, 1)
		return []byte("fetched"), nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(data) != "fetched" {
		t.Errorf("expected 'fetched', got '%s'", string(data))
	}
	if atomic.LoadInt32(&fetchCalled) != 1 {
		t.Errorf("expected fetchFn called once, got %d", fetchCalled)
	}

	// Second call should use cache
	data, err = c.GetOrFetch("key1", func() ([]byte, error) {
		atomic.AddInt32(&fetchCalled, 1)
		return []byte("fetched-again"), nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(data) != "fetched" {
		t.Errorf("expected cached 'fetched', got '%s'", string(data))
	}
	if atomic.LoadInt32(&fetchCalled) != 1 {
		t.Errorf("expected fetchFn not called again, got %d", fetchCalled)
	}
}

func TestResponseCache_GetOrFetch_FetchError(t *testing.T) {
	c := NewResponseCache("test", 1*time.Second)

	_, err := c.GetOrFetch("key1", func() ([]byte, error) {
		return nil, errors.New("fetch failed")
	})
	if err == nil {
		t.Fatal("expected error")
	}
	if err.Error() != "fetch failed" {
		t.Errorf("expected 'fetch failed', got '%s'", err.Error())
	}

	// Should still be miss
	_, state := c.Get("key1")
	if state != CacheMiss {
		t.Errorf("expected CacheMiss after fetch error, got %d", state)
	}
}

func TestResponseCache_Delete(t *testing.T) {
	c := NewResponseCache("test", 1*time.Second)

	c.Set("key1", []byte("data"))
	c.Delete("key1")

	_, state := c.Get("key1")
	if state != CacheMiss {
		t.Errorf("expected CacheMiss after delete, got %d", state)
	}
}

func TestResponseCache_DefaultTTL(t *testing.T) {
	c := NewResponseCache("test", 0) // should use default
	if c.ttl != DefaultResponseCacheTTL {
		t.Errorf("expected default TTL %v, got %v", DefaultResponseCacheTTL, c.ttl)
	}
}

func TestCacheEntry_State(t *testing.T) {
	ttl := 100 * time.Millisecond

	// nil entry
	var nilEntry *CacheEntry
	if nilEntry.State(ttl) != CacheMiss {
		t.Error("nil entry should be CacheMiss")
	}

	// Fresh entry
	fresh := &CacheEntry{Data: []byte("x"), FetchedAt: time.Now()}
	if fresh.State(ttl) != CacheFresh {
		t.Error("new entry should be CacheFresh")
	}

	// Stale entry
	stale := &CacheEntry{Data: []byte("x"), FetchedAt: time.Now().Add(-200 * time.Millisecond)}
	if stale.State(ttl) != CacheStale {
		t.Error("old entry should be CacheStale")
	}
}
