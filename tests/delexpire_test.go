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

	cache, err := diskcache.NewDiskCache(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer cache.Close()

	for i := 0; i < 10; i++ {
		if err := cache.Set(cacheKey+strconv.Itoa(i), valueStr, 50*time.Millisecond); err != nil {
			t.Fatal(err)
		}
	}
	time.Sleep(150 * time.Millisecond)
	if err := cache.DelExpire(); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 10; i++ {
		exists, err := cache.Exists(cacheKey + strconv.Itoa(i))
		if err != nil {
			t.Fatal(err)
		}
		if exists {
			t.Fatalf("expected key %s to be deleted", cacheKey+strconv.Itoa(i))
		}
	}
}
