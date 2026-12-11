package cache_test

import (
	"testing"

	"github.com/dairoot/diskcache"
)

func TestInvalidShardsAndIdempotentClose(t *testing.T) {
	for _, n := range []int{0, -3} {
		if _, err := diskcache.NewDiskCacheWithShards(t.TempDir(), n); err == nil {
			t.Fatalf("expected error for numShards=%d", n)
		}
	}

	cache, err := diskcache.NewDiskCacheWithShards(t.TempDir(), 4)
	if err != nil {
		t.Fatalf("NewDiskCacheWithShards failed: %v", err)
	}
	if err := cache.Set("k", "v", 0); err != nil {
		t.Fatalf("Set failed: %v", err)
	}
	if got, err := cache.Get("k"); err != nil || got != "v" {
		t.Fatalf("Get failed: got %q, err=%v", got, err)
	}
	if err := cache.Vacuum(); err != nil {
		t.Fatalf("Vacuum failed: %v", err)
	}
	// 重复 Close 不应 panic
	if err := cache.Close(); err != nil {
		t.Fatalf("first Close failed: %v", err)
	}
	if err := cache.Close(); err != nil {
		t.Fatalf("second Close failed: %v", err)
	}
}
