package cache_test

import (
	"testing"

	"github.com/dairoot/diskcache"
)

func TestDel(t *testing.T) {
	cacheKey := "TestDel"
	valueStr := "value"

	cache := diskcache.NewDiskCache(t.TempDir())
	defer cache.Close()

	if err := cache.Set(cacheKey, valueStr, 10); err != nil {
		t.Fatal(err)
	}
	if err := cache.Del(cacheKey); err != nil {
		t.Fatal(err)
	}
	if _, err := cache.Get(cacheKey); err == nil {
		t.Fatal("del failed: key still exists")
	}
}
