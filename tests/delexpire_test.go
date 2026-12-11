package cache_test

import (
	"strconv"
	"testing"
	"time"

	"github.com/dairoot/diskcache"
)

func TestDelExpire(t *testing.T) {
	cacheKey := "TestDelExpire"
	valueStr := "value"

	cache := diskcache.NewDiskCache(t.TempDir())
	defer cache.Close()

	for i := 0; i < 10; i++ {
		if err := cache.Set(cacheKey+strconv.Itoa(i), valueStr, 0.05); err != nil {
			t.Fatal(err)
		}
	}
	time.Sleep(150 * time.Millisecond)
	if err := cache.DelExpire(); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 10; i++ {
		if cache.Exists(cacheKey + strconv.Itoa(i)) {
			t.Fatalf("expected key %s to be deleted", cacheKey+strconv.Itoa(i))
		}
	}
}
