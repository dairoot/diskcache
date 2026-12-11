package cache_test

import (
	"testing"

	"github.com/dairoot/diskcache"
)

func TestInvalidShardsFallbackAndIdempotentClose(t *testing.T) {
	for _, n := range []int{0, -3} {
		cache, err := diskcache.OpenDiskCache(t.TempDir(), n)
		if err != nil {
			t.Fatalf("OpenDiskCache(%d) failed: %v", n, err)
		}
		if err := cache.Set("k", "v", 0); err != nil {
			t.Fatalf("Set failed: %v", err)
		}
		if got, err := cache.Get("k"); err != nil || got != "v" {
			t.Fatalf("Get failed: got %q, err=%v", got, err)
		}
		// 重复 Close 不应 panic
		if err := cache.Close(); err != nil {
			t.Fatalf("first Close failed: %v", err)
		}
		if err := cache.Close(); err != nil {
			t.Fatalf("second Close failed: %v", err)
		}
	}
}
