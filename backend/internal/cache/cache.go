package cache

import (
	"container/list"
	"fmt"
	"sort"
	"sync"
	"time"
)

const (
	// Cache names matching CacheConfig.java:18.
	CacheMovies    = "movies"
	CacheSeatMap   = "seatMap"
	CacheShowtimes = "showtimes"

	DefaultTTL     = 10 * time.Minute
	DefaultMaxSize = 500
)

// Stats holds a snapshot of cache counters.
type Stats struct {
	Hits      uint64 `json:"hits"`
	Misses    uint64 `json:"misses"`
	Evictions uint64 `json:"evictions"`
	Size      int    `json:"size"`
}

type entry struct {
	key       string
	value     any
	expiresAt time.Time
}

// Cache is a thread-safe TTL cache with bounded max size (expire-after-write).
type Cache struct {
	mu      sync.Mutex
	ttl     time.Duration
	maxSize int
	now     func() time.Time

	items map[string]*list.Element
	order *list.List // front = newest write, back = oldest write

	hits      uint64
	misses    uint64
	evictions uint64
}

// Option customizes a Cache.
type Option func(*Cache)

// WithClock overrides the clock used for TTL calculation (for deterministic tests).
func WithClock(now func() time.Time) Option {
	return func(c *Cache) {
		if now != nil {
			c.now = now
		}
	}
}

// NewCache creates a bounded TTL cache.
func NewCache(ttl time.Duration, maxSize int, opts ...Option) *Cache {
	if ttl <= 0 {
		ttl = DefaultTTL
	}
	if maxSize <= 0 {
		maxSize = DefaultMaxSize
	}
	c := &Cache{
		ttl:     ttl,
		maxSize: maxSize,
		now:     time.Now,
		items:   make(map[string]*list.Element),
		order:   list.New(),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(c)
		}
	}
	return c
}

// Get returns the cached value if present and unexpired.
func (c *Cache) Get(key string) (any, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	elem, ok := c.items[key]
	if !ok {
		c.misses++
		return nil, false
	}
	ent := elem.Value.(*entry)
	if !c.now().Before(ent.expiresAt) {
		c.removeElementLocked(elem, true)
		c.misses++
		return nil, false
	}
	c.hits++
	return ent.value, true
}

// Set stores a value with expire-after-write TTL, evicting expired entries first
// and then the oldest written entry if the cache is full.
func (c *Cache) Set(key string, value any) {
	c.mu.Lock()
	defer c.mu.Unlock()

	now := c.now()
	if elem, ok := c.items[key]; ok {
		ent := elem.Value.(*entry)
		ent.value = value
		ent.expiresAt = now.Add(c.ttl)
		c.order.MoveToFront(elem)
		return
	}

	if len(c.items) >= c.maxSize {
		c.evictExpiredLocked(now)
	}
	for len(c.items) >= c.maxSize {
		oldest := c.order.Back()
		if oldest == nil {
			break
		}
		c.removeElementLocked(oldest, true)
	}

	ent := &entry{
		key:       key,
		value:     value,
		expiresAt: now.Add(c.ttl),
	}
	elem := c.order.PushFront(ent)
	c.items[key] = elem
}

// Delete removes a single entry by key.
func (c *Cache) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if elem, ok := c.items[key]; ok {
		c.removeElementLocked(elem, false)
	}
}

// Clear removes all entries from the cache without resetting counters.
func (c *Cache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.items = make(map[string]*list.Element)
	c.order.Init()
}

// Stats returns current cache counters and entry count.
func (c *Cache) Stats() Stats {
	c.mu.Lock()
	defer c.mu.Unlock()

	return Stats{
		Hits:      c.hits,
		Misses:    c.misses,
		Evictions: c.evictions,
		Size:      len(c.items),
	}
}

func (c *Cache) evictExpiredLocked(now time.Time) {
	for elem := c.order.Back(); elem != nil; {
		prev := elem.Prev()
		ent := elem.Value.(*entry)
		if !now.Before(ent.expiresAt) {
			c.removeElementLocked(elem, true)
		}
		elem = prev
	}
}

func (c *Cache) removeElementLocked(elem *list.Element, countEviction bool) {
	ent := elem.Value.(*entry)
	delete(c.items, ent.key)
	c.order.Remove(elem)
	if countEviction {
		c.evictions++
	}
}

// Manager manages named TTL caches matching CacheConfig.java.
type Manager struct {
	mu     sync.RWMutex
	caches map[string]*Cache
}

// NewManager initializes the three Cinema Hub caches ("movies", "seatMap", "showtimes")
// with 10m TTL and max 500 entries each.
func NewManager(opts ...Option) *Manager {
	m := &Manager{
		caches: make(map[string]*Cache, 3),
	}
	for _, name := range []string{CacheMovies, CacheSeatMap, CacheShowtimes} {
		m.caches[name] = NewCache(DefaultTTL, DefaultMaxSize, opts...)
	}
	return m
}

// Cache returns the named cache, or nil if unknown.
func (m *Manager) Cache(name string) *Cache {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.caches[name]
}

// Names returns all registered cache names sorted alphabetically.
func (m *Manager) Names() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	names := make([]string, 0, len(m.caches))
	for name := range m.caches {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// Get retrieves key from the named cache.
func (m *Manager) Get(name, key string) (any, bool) {
	c := m.Cache(name)
	if c == nil {
		return nil, false
	}
	return c.Get(key)
}

// Set stores key/value in the named cache. Returns false if cache does not exist.
func (m *Manager) Set(name, key string, value any) bool {
	c := m.Cache(name)
	if c == nil {
		return false
	}
	c.Set(key, value)
	return true
}

// Delete removes key from the named cache.
func (m *Manager) Delete(name, key string) {
	if c := m.Cache(name); c != nil {
		c.Delete(key)
	}
}

// Clear clears a single named cache.
func (m *Manager) Clear(name string) {
	if c := m.Cache(name); c != nil {
		c.Clear()
	}
}

// ClearAll clears every managed cache.
func (m *Manager) ClearAll() {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, c := range m.caches {
		c.Clear()
	}
}

// Stats returns a snapshot of stats across all managed caches.
func (m *Manager) Stats() map[string]Stats {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make(map[string]Stats, len(m.caches))
	for name, c := range m.caches {
		out[name] = c.Stats()
	}
	return out
}

// MovieListKey formats the cache key matching MovieServiceImpl.java:62:
// movies::status::<status|ALL>::page::<page>::size::<size>::sort::<sort|UNSORTED>
func MovieListKey(status string, page, size int, sortExpr string) string {
	if status == "" {
		status = "ALL"
	}
	if sortExpr == "" {
		sortExpr = "UNSORTED"
	}
	return fmt.Sprintf("movies::status::%s::page::%d::size::%d::sort::%s", status, page, size, sortExpr)
}
