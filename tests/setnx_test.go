package cache_test

import (
	"testing"
	"time"

	"github.com/dairoot/diskcache"
)

func TestSetNx(t *testing.T) {
	cache, err := diskcache.NewDiskCache(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer cache.Close()

	inserted, err := cache.SetNx("TestSetNx", "v1", 150*time.Millisecond)
	if err != nil || !inserted {
		t.Fatalf("expected inserted=true, got %v (err=%v)", inserted, err)
	}

	// 未过期时再次 SetNx 必须返回 false 且不覆盖原值
	inserted, err = cache.SetNx("TestSetNx", "v2", 5*time.Second)
	if err != nil || inserted {
		t.Fatalf("expected inserted=false when key exists, got %v (err=%v)", inserted, err)
	}
	if got, err := cache.Get("TestSetNx"); err != nil || got != "v1" {
		t.Fatalf("SetNx should not overwrite existing value: got %q (err=%v)", got, err)
	}

	// 等待过期后再次 SetNx 应返回 true 并写入新值
	time.Sleep(250 * time.Millisecond)
	inserted, err = cache.SetNx("TestSetNx", "v3", 5*time.Second)
	if err != nil || !inserted {
		t.Fatalf("expected inserted=true after expire, got %v (err=%v)", inserted, err)
	}
	if got, err := cache.Get("TestSetNx"); err != nil || got != "v3" {
		t.Fatalf("expected v3 after expire, got %q (err=%v)", got, err)
	}

	inserted, err = cache.SetNx("TestSetNx", "v4", 5*time.Second)
	if err != nil || inserted {
		t.Fatalf("expected inserted=false, got %v (err=%v)", inserted, err)
	}
	if got, err := cache.Get("TestSetNx"); err != nil || got != "v3" {
		t.Fatalf("expected v3 to remain unchanged, got %q (err=%v)", got, err)
	}
}
