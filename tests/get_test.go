package cache_test

import (
	"testing"

	"github.com/dairoot/diskcache"
)

func TestGet(t *testing.T) {
	cacheKey := "TestGet"
	valueStr := "value"

	cache := diskcache.NewDiskCache(t.TempDir())
	defer cache.Close()

	if err := cache.Set(cacheKey, valueStr, 0); err != nil {
		t.Fatal(err)
	}

	got, err := cache.Get(cacheKey)
	if err != nil {
		t.Fatal(err)
	}
	if got != valueStr {
		t.Fatalf("expected %q, got %q", valueStr, got)
	}
}
