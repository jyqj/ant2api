// Package cache provides caching utilities for the Antigravity 2API server.
// This file implements a generic response cache with configurable TTL and
// a three-state machine (MISS → FRESH → STALE) aligned with the Antigravity
// internal cache design documented in 06-cache-system.md.
package cache

import (
	"sync"
	"time"

	log "github.com/sirupsen/logrus"
)

// CacheState represents the three states of a cache entry.
type CacheState int

const (
	// CacheMiss indicates no entry exists for the key.
	CacheMiss CacheState = iota
	// CacheFresh indicates the entry is within its TTL.
	CacheFresh
	// CacheStale indicates the entry exists but has expired.
	CacheStale
)

const (
	// DefaultResponseCacheTTL is the default time-to-live for cache entries (5 minutes).
	// This matches the Antigravity internal cache TTL documented in 06-cache-system.md.
	DefaultResponseCacheTTL = 5 * time.Minute

	// responseCacheCleanupInterval is how often stale entries are purged.
	responseCacheCleanupInterval = 10 * time.Minute
)

// CacheEntry holds a cached response with metadata.
type CacheEntry struct {
	Data      []byte
	FetchedAt time.Time
	// refreshing indicates a background refresh is in progress for this entry.
	refreshing bool
}

// State returns the current state of the cache entry relative to the given TTL.
func (e *CacheEntry) State(ttl time.Duration) CacheState {
	if e == nil {
		return CacheMiss
	}
	if time.Since(e.FetchedAt) <= ttl {
		return CacheFresh
	}
	return CacheStale
}

// ResponseCache is a generic TTL-based cache supporting the three-state machine.
// It is safe for concurrent access.
type ResponseCache struct {
	mu          sync.RWMutex
	entries     map[string]*CacheEntry
	ttl         time.Duration
	name        string // for log messages
	cleanupOnce sync.Once
}

// NewResponseCache creates a new ResponseCache with the specified TTL.
// If ttl <= 0, DefaultResponseCacheTTL is used.
func NewResponseCache(name string, ttl time.Duration) *ResponseCache {
	if ttl <= 0 {
		ttl = DefaultResponseCacheTTL
	}
	return &ResponseCache{
		entries: make(map[string]*CacheEntry),
		ttl:     ttl,
		name:    name,
	}
}

// Get retrieves a cache entry by key.
// Returns the data, the cache state, and whether a value was returned.
// On CacheFresh: returns cached data immediately.
// On CacheStale: returns cached data and triggers background refresh if fetchFn is provided.
// On CacheMiss: returns nil data.
func (c *ResponseCache) Get(key string) ([]byte, CacheState) {
	c.ensureCleanup()
	c.mu.RLock()
	entry := c.entries[key]
	c.mu.RUnlock()

	if entry == nil {
		return nil, CacheMiss
	}

	state := entry.State(c.ttl)
	switch state {
	case CacheFresh:
		return entry.Data, CacheFresh
	case CacheStale:
		return entry.Data, CacheStale
	default:
		return nil, CacheMiss
	}
}

// GetOrFetch retrieves a cache entry or fetches it using the provided function.
// On CacheFresh: returns cached data immediately.
// On CacheStale: returns stale data and triggers background refresh.
// On CacheMiss: calls fetchFn synchronously and caches the result.
func (c *ResponseCache) GetOrFetch(key string, fetchFn func() ([]byte, error)) ([]byte, error) {
	data, state := c.Get(key)

	switch state {
	case CacheFresh:
		return data, nil

	case CacheStale:
		// Return stale data immediately, refresh in background
		c.mu.Lock()
		entry := c.entries[key]
		if entry != nil && !entry.refreshing {
			entry.refreshing = true
			c.mu.Unlock()
			go func() {
				newData, err := fetchFn()
				if err != nil {
					log.Debugf("cache %s: background refresh failed for key %s: %v", c.name, key, err)
					c.mu.Lock()
					if e := c.entries[key]; e != nil {
						e.refreshing = false
					}
					c.mu.Unlock()
					return
				}
				c.Set(key, newData)
			}()
		} else {
			c.mu.Unlock()
		}
		return data, nil

	default: // CacheMiss
		newData, err := fetchFn()
		if err != nil {
			return nil, err
		}
		c.Set(key, newData)
		return newData, nil
	}
}

// Set stores or updates a cache entry.
func (c *ResponseCache) Set(key string, data []byte) {
	c.ensureCleanup()
	c.mu.Lock()
	c.entries[key] = &CacheEntry{
		Data:      append([]byte(nil), data...), // defensive copy
		FetchedAt: time.Now(),
	}
	c.mu.Unlock()
}

// Delete removes a specific cache entry.
func (c *ResponseCache) Delete(key string) {
	c.mu.Lock()
	delete(c.entries, key)
	c.mu.Unlock()
}

// Clear removes all cache entries without logging a token-refresh event.
func (c *ResponseCache) Clear() {
	c.mu.Lock()
	c.entries = make(map[string]*CacheEntry)
	c.mu.Unlock()
}

// ClearAndRefresh invalidates all cache entries.
// This should be called when authentication tokens change, following
// the Antigravity pattern of "clear all caches on token change".
func (c *ResponseCache) ClearAndRefresh() {
	c.mu.Lock()
	c.entries = make(map[string]*CacheEntry)
	c.mu.Unlock()
	log.Debugf("cache %s: cleared all entries (token change)", c.name)
}

// Size returns the number of entries in the cache.
func (c *ResponseCache) Size() int {
	c.mu.RLock()
	n := len(c.entries)
	c.mu.RUnlock()
	return n
}

// ensureCleanup starts the background cleanup goroutine once.
func (c *ResponseCache) ensureCleanup() {
	c.cleanupOnce.Do(func() {
		go func() {
			ticker := time.NewTicker(responseCacheCleanupInterval)
			defer ticker.Stop()
			for range ticker.C {
				c.purgeExpired()
			}
		}()
	})
}

// purgeExpired removes all expired entries from the cache.
func (c *ResponseCache) purgeExpired() {
	c.mu.Lock()
	defer c.mu.Unlock()
	for key, entry := range c.entries {
		if entry.State(c.ttl) != CacheFresh {
			delete(c.entries, key)
		}
	}
}
