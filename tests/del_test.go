package cache_test

import (
	"testing"
	"time"

	"github.com/dairoot/diskcache"
)

func TestDel(t *testing.T) {
	cacheKey := "TestDel"
	valueStr := "value"

	cache, err := diskcache.NewDiskCache(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer cache.Close()

	if err := cache.Set(cacheKey, valueStr, 10*time.Second); err != nil {
		t.Fatal(err)
	}
	if err := cache.Del(cacheKey); err != nil {
		t.Fatal(err)
	}
	if _, err := cache.Get(cacheKey); err == nil {
		t.Fatal("del failed: key still exists")
	}
}
