package cache_test

import (
	"testing"
	"time"

	"github.com/dairoot/diskcache"
)

func TestSetNx(t *testing.T) {
	cache := diskcache.NewDiskCache(t.TempDir())
	defer cache.Close()

	isInsert, err := cache.SetNx("TestSetNx", "v1", 0.15)
	if err != nil || isInsert != 1 {
		t.Fatalf("expected insert=1, got %d (err=%v)", isInsert, err)
	}

	// 未过期时再次 SetNx 必须返回 0 且不覆盖原值
	isInsert, err = cache.SetNx("TestSetNx", "v2", 5)
	if err != nil || isInsert != 0 {
		t.Fatalf("expected insert=0 when key exists, got %d (err=%v)", isInsert, err)
	}
	if got, err := cache.Get("TestSetNx"); err != nil || got != "v1" {
		t.Fatalf("SetNx should not overwrite existing value: got %q (err=%v)", got, err)
	}

	// 等待过期后再次 SetNx 应返回 1 并写入新值
	time.Sleep(250 * time.Millisecond)
	isInsert, err = cache.SetNx("TestSetNx", "v3", 5)
	if err != nil || isInsert != 1 {
		t.Fatalf("expected insert=1 after expire, got %d (err=%v)", isInsert, err)
	}
	if got, err := cache.Get("TestSetNx"); err != nil || got != "v3" {
		t.Fatalf("expected v3 after expire, got %q (err=%v)", got, err)
	}

	isInsert, err = cache.SetNx("TestSetNx", "v4", 5)
	if err != nil || isInsert != 0 {
		t.Fatalf("expected insert=0, got %d (err=%v)", isInsert, err)
	}
	if got, err := cache.Get("TestSetNx"); err != nil || got != "v3" {
		t.Fatalf("expected v3 to remain unchanged, got %q (err=%v)", got, err)
	}
}
