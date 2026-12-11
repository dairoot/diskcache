package cache_test

import (
	"testing"

	"github.com/dairoot/diskcache"
)

func TestSList(t *testing.T) {
	cache, err := diskcache.NewDiskCache(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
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

	if gotLen, err := cache.LLen(cacheKey); err != nil || gotLen != int64(len(uniqueMap)) {
		t.Fatalf("SAdd API failed: expected %d, got %d (err=%v)", len(uniqueMap), gotLen, err)
	}

	popped, err := cache.SPop(cacheKey)
	if err != nil {
		t.Fatalf("SPop API failed: %v", err)
	}
	if _, ok := uniqueMap[popped]; !ok {
		t.Fatalf("SPop returned unexpected member: %q", popped)
	}
	if gotLen, err := cache.LLen(cacheKey); err != nil || gotLen != int64(len(uniqueMap)-1) {
		t.Fatalf("SPop API failed: unexpected length %d (err=%v)", gotLen, err)
	}

	if err := cache.SRem(cacheKey, "1"); err != nil {
		t.Fatalf("SRem API failed: %v", err)
	}
}
