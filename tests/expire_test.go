package cache_test

import (
	"testing"
	"time"

	"github.com/dairoot/diskcache"
)

func TestExpire(t *testing.T) {
	cacheKey := "TestExpire"
	valueStr := "value"

	cache := diskcache.NewDiskCache(t.TempDir())
	defer cache.Close()

	if err := cache.Set(cacheKey, valueStr, 0); err != nil {
		t.Fatal(err)
	}
	if err := cache.Expire(cacheKey, 0.1); err != nil {
		t.Fatal(err)
	}

	time.Sleep(200 * time.Millisecond)

	if cache.Exists(cacheKey) {
		t.Fatal("expire failed: key should have expired")
	}

	// 已过期的 key 不能被 Expire 复活
	if err := cache.Expire(cacheKey, 60); err == nil {
		t.Fatal("expire should fail for already-expired key")
	}
	if cache.Exists(cacheKey) {
		t.Fatal("expired key should not be revived by Expire")
	}
}
