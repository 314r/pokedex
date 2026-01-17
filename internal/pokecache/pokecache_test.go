package pokecache

import (
	"testing"
	"time"
)

func TestAddGet(t *testing.T) {
	cache := NewCache(10 * time.Second)

	key := "https://example.com"
	val := []byte("testdata")

	cache.Add(key, val)

	got, ok := cache.Get(key)
	if !ok {
		t.Fatalf("expected key %q to be found", key)
	}

	if string(got) != string(val) {
		t.Fatalf("expected %q, got %q", string(val), string(got))
	}
}
