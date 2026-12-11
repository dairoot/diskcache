package cache_test

import (
	"testing"
	"time"

	"github.com/dairoot/diskcache"
)

func TestIncr(t *testing.T) {
	cacheKey := "TestIncr"
	cache := diskcache.NewDiskCache(t.TempDir())
	defer cache.Close()

	// 第一次 Incr，值从 0 变为 1，返回 1
	if firstValue := cache.Incr(cacheKey); firstValue != 1 {
		t.Fatalf("First Incr should return 1, got %d", firstValue)
	}

	// 第二次 Incr，值从 1 变为 2，返回 2
	if secondValue := cache.Incr(cacheKey); secondValue != 2 {
		t.Fatalf("Second Incr should return 2, got %d", secondValue)
	}

	// 过期后再 Incr 应从 1 重新开始且可被 Get 读取
	if err := cache.Expire(cacheKey, 0.1); err != nil {
		t.Fatal(err)
	}
	time.Sleep(200 * time.Millisecond)
	if afterExpire := cache.Incr(cacheKey); afterExpire != 1 {
		t.Fatalf("Incr after expire should return 1, got %d", afterExpire)
	}
	if got, err := cache.Get(cacheKey); err != nil || got != "1" {
		t.Fatalf("expected '1' after Incr on expired key, got %q (err=%v)", got, err)
	}

	// 非数字值不应被破坏
	if err := cache.Set("non_int", "hello", 0); err != nil {
		t.Fatal(err)
	}
	if v := cache.Incr("non_int"); v != 0 {
		t.Fatalf("Incr on non-integer should return 0, got %d", v)
	}
	if got, err := cache.Get("non_int"); err != nil || got != "hello" {
		t.Fatalf("Incr on non-integer should not overwrite value, got %q (err=%v)", got, err)
	}
}
