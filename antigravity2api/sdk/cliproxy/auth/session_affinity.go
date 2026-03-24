package auth

import (
	"sync"
	"time"
)

const sessionAffinityTTL = 30 * time.Minute

type affinityEntry struct {
	authID    string
	expiresAt time.Time
}

// SessionAffinityCache maps session IDs to auth IDs with a sliding TTL.
// Each successful lookup refreshes the expiry so that active sessions
// remain sticky while idle ones are automatically reclaimed.
type SessionAffinityCache struct {
	mu      sync.RWMutex
	entries map[string]*affinityEntry
	ttl     time.Duration
	stopCh  chan struct{}
}

var (
	defaultAffinityCache     *SessionAffinityCache
	defaultAffinityCacheOnce sync.Once
)

// GetSessionAffinityCache returns the process-wide singleton cache.
func GetSessionAffinityCache() *SessionAffinityCache {
	defaultAffinityCacheOnce.Do(func() {
		defaultAffinityCache = newSessionAffinityCache(sessionAffinityTTL)
	})
	return defaultAffinityCache
}

func newSessionAffinityCache(ttl time.Duration) *SessionAffinityCache {
	c := &SessionAffinityCache{
		entries: make(map[string]*affinityEntry),
		ttl:     ttl,
		stopCh:  make(chan struct{}),
	}
	go c.cleanupLoop()
	return c
}

// Lookup returns the bound auth ID for sessionID if the mapping exists and
// has not expired. A hit refreshes the TTL.
func (c *SessionAffinityCache) Lookup(sessionID string) string {
	if sessionID == "" {
		return ""
	}
	now := time.Now()

	c.mu.RLock()
	entry, ok := c.entries[sessionID]
	if !ok || now.After(entry.expiresAt) {
		c.mu.RUnlock()
		return ""
	}
	authID := entry.authID
	c.mu.RUnlock()

	// Refresh TTL under write lock.
	c.mu.Lock()
	if e, exists := c.entries[sessionID]; exists {
		e.expiresAt = now.Add(c.ttl)
	}
	c.mu.Unlock()
	return authID
}

// Bind creates or overwrites the session→auth mapping with a fresh TTL.
func (c *SessionAffinityCache) Bind(sessionID, authID string) {
	if sessionID == "" || authID == "" {
		return
	}
	c.mu.Lock()
	c.entries[sessionID] = &affinityEntry{
		authID:    authID,
		expiresAt: time.Now().Add(c.ttl),
	}
	c.mu.Unlock()
}

// Evict removes a session mapping immediately.
func (c *SessionAffinityCache) Evict(sessionID string) {
	if sessionID == "" {
		return
	}
	c.mu.Lock()
	delete(c.entries, sessionID)
	c.mu.Unlock()
}

func (c *SessionAffinityCache) cleanupLoop() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			c.sweep()
		case <-c.stopCh:
			return
		}
	}
}

func (c *SessionAffinityCache) sweep() {
	now := time.Now()
	c.mu.Lock()
	for k, e := range c.entries {
		if now.After(e.expiresAt) {
			delete(c.entries, k)
		}
	}
	c.mu.Unlock()
}
