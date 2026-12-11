package cache_test

import (
	"testing"
	"time"

	"github.com/dairoot/diskcache"
)

func TestDemo(t *testing.T) {
	cacheKey := "cache_key"
	valueStr := "value"
	cache, err := diskcache.NewDiskCache(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer cache.Close()

	if err := cache.Set(cacheKey, valueStr, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := cache.SetNx(cacheKey, valueStr, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := cache.Get(cacheKey); err != nil {
		t.Fatal(err)
	}
	if err := cache.Del(cacheKey); err != nil {
		t.Fatal(err)
	}
	_, _ = cache.Exists(cacheKey)
	_ = cache.Expire(cacheKey, 60*time.Second)

	_ = cache.LPush(cacheKey, "xx1")
	_ = cache.LPush(cacheKey, "xx2")
	_ = cache.LPush(cacheKey, "xx3")
	_ = cache.LRem(cacheKey, "xx2")
	_, _ = cache.LLen(cacheKey)
	_, _ = cache.LPop(cacheKey)
	_, _ = cache.RPop(cacheKey)
	_, _ = cache.LRange(cacheKey, 0, 3)

	_ = cache.SAdd(cacheKey, "xx1")
	_ = cache.SAdd(cacheKey, "xx2")
	_ = cache.SAdd(cacheKey, "xx3")
	_ = cache.SRem(cacheKey, "xx2")
	_, _ = cache.SPop(cacheKey)

	_, _ = cache.Incr("counter_key")
}
