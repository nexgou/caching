// Package caching provides a thread-safe in-memory cache with TTL support.
//
// For distributed caching, use RedisService directly from the redis module.
//
// Usage:
//
//	func (s *ProductService) GetProduct(id string) (*Product, error) {
//	    if val, ok := s.cache.Get("product:" + id); ok {
//	        return val.(*Product), nil
//	    }
//	    product, err := s.repo.FindByID(id)
//	    if err != nil {
//	        return nil, err
//	    }
//	    s.cache.Set("product:"+id, product, 5*time.Minute)
//	    return product, nil
//	}
package caching

import (
	"sync"
	"time"

	"github.com/nexgou/server/src/logger"
)

// entry holds a cached value and its optional expiration time.
type entry struct {
	value     any
	expiresAt time.Time // zero = no expiration
}

func (e *entry) expired() bool {
	return !e.expiresAt.IsZero() && time.Now().After(e.expiresAt)
}

// CacheService is a thread-safe in-memory key-value store with per-entry TTL.
// Expired entries are lazily evicted on access, and periodically cleaned up
// by a background goroutine started at construction.
type CacheService struct {
	mu      sync.RWMutex
	store   map[string]*entry
	log     *logger.ScopedLogger
	closeCh chan struct{}
}

// NewCacheService creates a new CacheService and starts background eviction.
// Depends on *logger.LoggerService.
func NewCacheService(log *logger.LoggerService) *CacheService {
	s := &CacheService{
		store:   make(map[string]*entry),
		log:     log.WithContext("CacheService"),
		closeCh: make(chan struct{}),
	}
	go s.evictionLoop()
	s.log.Info("initialized (in-memory)")
	return s
}

// Set stores a value under key with the given TTL.
// A TTL of 0 means the entry never expires.
func (s *CacheService) Set(key string, value any, ttl time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	e := &entry{value: value}
	if ttl > 0 {
		e.expiresAt = time.Now().Add(ttl)
	}
	s.store[key] = e
}

// Get retrieves the value stored under key.
// Returns (value, true) on a cache hit, (nil, false) on a miss or expiry.
func (s *CacheService) Get(key string) (any, bool) {
	s.mu.RLock()
	e, ok := s.store[key]
	s.mu.RUnlock()
	if !ok || e.expired() {
		if ok {
			s.Delete(key) // lazy eviction
		}
		return nil, false
	}
	return e.value, true
}

// Has returns true if key exists and has not expired.
func (s *CacheService) Has(key string) bool {
	_, ok := s.Get(key)
	return ok
}

// Delete removes a key from the cache.
func (s *CacheService) Delete(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.store, key)
}

// Flush removes all entries from the cache.
func (s *CacheService) Flush() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.store = make(map[string]*entry)
}

// Size returns the number of entries currently in the cache (including expired ones not yet evicted).
func (s *CacheService) Size() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.store)
}

// TTL returns the remaining time-to-live for key.
// Returns 0 and false if the key does not exist or has no TTL.
func (s *CacheService) TTL(key string) (time.Duration, bool) {
	s.mu.RLock()
	e, ok := s.store[key]
	s.mu.RUnlock()
	if !ok || e.expired() {
		return 0, false
	}
	if e.expiresAt.IsZero() {
		return 0, false // no expiry set
	}
	return time.Until(e.expiresAt), true
}

// GetOrSet returns the cached value if present, otherwise calls fn to compute
// the value, stores it with the given TTL, and returns it.
func (s *CacheService) GetOrSet(key string, ttl time.Duration, fn func() (any, error)) (any, error) {
	if v, ok := s.Get(key); ok {
		return v, nil
	}
	v, err := fn()
	if err != nil {
		return nil, err
	}
	s.Set(key, v, ttl)
	return v, nil
}

// Close stops the background eviction goroutine. Call this when the application shuts down.
func (s *CacheService) Close() {
	close(s.closeCh)
}

// evictionLoop runs a periodic sweep to remove expired entries.
func (s *CacheService) evictionLoop() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			s.evict()
		case <-s.closeCh:
			return
		}
	}
}

func (s *CacheService) evict() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for k, e := range s.store {
		if e.expired() {
			delete(s.store, k)
		}
	}
}
