package cache_test

import (
	"testing"
	"time"

	"github.com/dairoot/diskcache"
)

func TestExpire(t *testing.T) {
	cacheKey := "TestExpire"
	valueStr := "value"

	cache, err := diskcache.NewDiskCache(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer cache.Close()

	if err := cache.Set(cacheKey, valueStr, 0); err != nil {
		t.Fatal(err)
	}
	if err := cache.Expire(cacheKey, 100*time.Millisecond); err != nil {
		t.Fatal(err)
	}

	time.Sleep(200 * time.Millisecond)

	if exists, err := cache.Exists(cacheKey); err != nil || exists {
		t.Fatalf("expire failed: key should have expired (exists=%v, err=%v)", exists, err)
	}

	// 已过期的 key 不能被 Expire 复活
	if err := cache.Expire(cacheKey, 60*time.Second); err == nil {
		t.Fatal("expire should fail for already-expired key")
	}
	if exists, err := cache.Exists(cacheKey); err != nil || exists {
		t.Fatalf("expired key should not be revived by Expire (exists=%v, err=%v)", exists, err)
	}
}
