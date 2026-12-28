package cache

import (
	"fmt"
	"reflect"
	"sync"
	"testing"
	"time"
)

func TestManagerDefaultsAndStats(t *testing.T) {
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)
	mgr := NewManager(WithClock(func() time.Time { return now }))

	wantNames := []string{"movies", "seatMap", "showtimes"}
	if got := mgr.Names(); !reflect.DeepEqual(got, wantNames) {
		t.Fatalf("Names() = %v, want %v", got, wantNames)
	}

	if !mgr.Set(CacheMovies, "k1", "v1") {
		t.Fatal("Set on movies failed")
	}
	if mgr.Set("unknown", "k1", "v1") {
		t.Fatal("Set on unknown cache must return false")
	}
	if v, ok := mgr.Get(CacheMovies, "k1"); !ok || v != "v1" {
		t.Fatalf("Get hit = (%v, %v), want (v1, true)", v, ok)
	}
	if _, ok := mgr.Get(CacheMovies, "miss"); ok {
		t.Fatal("expected miss")
	}

	// TTL is 10 minutes.
	now = now.Add(DefaultTTL)
	if _, ok := mgr.Get(CacheMovies, "k1"); ok {
		t.Fatal("expected entry to expire at exact TTL boundary")
	}

	st := mgr.Stats()[CacheMovies]
	if st.Hits != 1 || st.Misses != 2 || st.Evictions != 1 || st.Size != 0 {
		t.Errorf("unexpected stats: %+v", st)
	}

	mgr.Set(CacheSeatMap, "s1", 1)
	mgr.Set(CacheShowtimes, "st1", 2)
	mgr.ClearAll()
	if mgr.Stats()[CacheSeatMap].Size != 0 || mgr.Stats()[CacheShowtimes].Size != 0 {
		t.Error("expected ClearAll to empty all caches")
	}
}

func TestCacheMaxSizeEvictionAndMovieListKey(t *testing.T) {
	c := NewCache(10*time.Minute, 3)
	c.Set("k1", 1)
	c.Set("k2", 2)
	c.Set("k3", 3)
	c.Set("k4", 4) // evicts k1

	if _, ok := c.Get("k1"); ok {
		t.Fatal("expected oldest entry k1 to be evicted")
	}
	if v, ok := c.Get("k4"); !ok || v != 4 {
		t.Fatalf("expected k4=4, got (%v, %v)", v, ok)
	}
	if c.Stats().Evictions != 1 {
		t.Errorf("Evictions = %d, want 1", c.Stats().Evictions)
	}

	key := MovieListKey("", 0, 12, "")
	if key != "movies::status::ALL::page::0::size::12::sort::UNSORTED" {
		t.Errorf("MovieListKey = %q", key)
	}
	key2 := MovieListKey("NOW_SHOWING", 1, 20, "releaseDate,desc")
	if key2 != "movies::status::NOW_SHOWING::page::1::size::20::sort::releaseDate,desc" {
		t.Errorf("MovieListKey = %q", key2)
	}
}

func TestCacheConcurrentSafety(t *testing.T) {
	c := NewCache(10*time.Minute, 500)
	var wg sync.WaitGroup
	for g := range 16 {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := range 200 {
				k := fmt.Sprintf("k-%d-%d", id, i%50)
				c.Set(k, i)
				c.Get(k)
				if i%17 == 0 {
					c.Delete(k)
				}
			}
		}(g)
	}
	wg.Wait()
	if c.Stats().Size > 500 {
		t.Fatalf("cache exceeded max size: %d", c.Stats().Size)
	}
}
