package cache_test

import (
	"testing"

	"github.com/dairoot/diskcache"
)

func TestSList(t *testing.T) {
	cache := diskcache.NewDiskCache(t.TempDir())
	defer cache.Close()

	cacheKey := "TestSList"
	valuesList := []string{"1", "2", "3", "4", "5", "1", "2", "3", "4", "5"}
	uniqueMap := make(map[string]struct{})
	for _, value := range valuesList {
		uniqueMap[value] = struct{}{}
	}

	for _, value := range valuesList {
		if err := cache.SAdd(cacheKey, value); err != nil {
			t.Fatal(err)
		}
	}

	if cache.LLen(cacheKey) != int64(len(uniqueMap)) {
		t.Fatalf("SAdd API failed: expected %d, got %d", len(uniqueMap), cache.LLen(cacheKey))
	}

	popped, err := cache.SPop(cacheKey)
	if err != nil {
		t.Fatalf("SPop API failed: %v", err)
	}
	if _, ok := uniqueMap[popped]; !ok {
		t.Fatalf("SPop returned unexpected member: %q", popped)
	}
	if cache.LLen(cacheKey) != int64(len(uniqueMap)-1) {
		t.Fatal("SPop API failed: unexpected length")
	}

	if err := cache.SRem(cacheKey, "1"); err != nil {
		t.Fatalf("SRem API failed: %v", err)
	}
}
