package cache

import (
	"bytes"
	"errors"
	"testing"

	"artifact-cache/internal/cas"
)

func newTestCache(t *testing.T) (*Cache, *cas.Store) {
	t.Helper()

	store, err := cas.NewStore(t.TempDir())
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}

	cache, err := NewCache(store)
	if err != nil {
		t.Fatalf("NewCache failed: %v", err)
	}

	return cache, store
}

func TestPutAndGet(t *testing.T) {
	cache, _ := newTestCache(t)

	key := "build-output"
	data := []byte("compiled artifact")

	if err := cache.Put(key, data); err != nil {
		t.Fatalf("Put failed: %v", err)
	}

	got, err := cache.Get(key)
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}

	if !bytes.Equal(got, data) {
		t.Errorf("Get returned %q, want %q", got, data)
	}
}

func TestPutReplacesExistingValue(t *testing.T) {
	cache, _ := newTestCache(t)

	key := "build-output"
	first := []byte("first artifact")
	second := []byte("second artifact")

	if err := cache.Put(key, first); err != nil {
		t.Fatalf("First Put failed: %v", err)
	}

	if err := cache.Put(key, second); err != nil {
		t.Fatalf("Second Put failed: %v", err)
	}

	got, err := cache.Get(key)
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}

	if !bytes.Equal(got, second) {
		t.Errorf("Get returned %q, want %q", got, second)
	}
}

func TestGetMissingKey(t *testing.T) {
	cache, _ := newTestCache(t)

	_, err := cache.Get("nonexistent")
	if !errors.Is(err, ErrCacheMiss) {
		t.Errorf("Get returned error %v, want %v", err, ErrCacheMiss)
	}
}

func TestCachePersistence(t *testing.T) {
	cache1, store := newTestCache(t)

	key := "build-output"
	data := []byte("persistent artifact")

	if err := cache1.Put(key, data); err != nil {
		t.Fatalf("Put failed: %v", err)
	}

	// Create a new cache using the same store.
	cache2, err := NewCache(store)
	if err != nil {
		t.Fatalf("Second NewCache failed: %v", err)
	}

	got, err := cache2.Get(key)
	if err != nil {
		t.Fatalf("Get from second cache failed: %v", err)
	}

	if !bytes.Equal(got, data) {
		t.Errorf("Get returned %q, want %q", got, data)
	}
}
