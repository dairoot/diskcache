package cache_test

import (
	"strings"
	"testing"
	"time"

	"github.com/dairoot/diskcache"
)

func reverse(slice []string) []string {
	reversed := make([]string, len(slice))
	for i, v := range slice {
		reversed[len(slice)-1-i] = v
	}
	return reversed
}

func TestList(t *testing.T) {
	cache := diskcache.NewDiskCache(t.TempDir())
	defer cache.Close()

	cacheKey := "TestList"
	valuesList := []string{"1", "2", "3", "4", "5"}
	for _, value := range valuesList {
		if err := cache.LPush(cacheKey, value); err != nil {
			t.Fatal(err)
		}
	}

	if cache.LLen(cacheKey) != int64(len(valuesList)) {
		t.Fatal("LLen API failed")
	}
	llen := cache.LLen(cacheKey)

	cacheList := cache.LRange(cacheKey, 0, llen)
	if strings.Join(cacheList, ",") != strings.Join(reverse(valuesList)[0:llen], ",") {
		t.Fatal("LRange API failed")
	}

	cacheList = cache.RRange(cacheKey, 0, llen)
	if strings.Join(cacheList, ",") != strings.Join(valuesList[0:llen], ",") {
		t.Fatal("RRange API failed")
	}

	cacheData, err := cache.LPop(cacheKey)
	if err != nil || cacheData != valuesList[len(valuesList)-1] {
		t.Fatalf("LPop API failed: got %q, err=%v", cacheData, err)
	}

	cacheData, err = cache.RPop(cacheKey)
	if err != nil || cacheData != valuesList[0] {
		t.Fatalf("RPop API failed: got %q, err=%v", cacheData, err)
	}

	cacheListV1 := cache.LRange(cacheKey, 0, llen)
	if err := cache.LRem(cacheKey, cacheListV1[0]); err != nil {
		t.Fatal(err)
	}
	cacheListV2 := cache.LRange(cacheKey, 0, llen)
	if strings.Join(cacheListV1[1:], ",") != strings.Join(cacheListV2, ",") {
		t.Fatal("LRem/LRange API failed")
	}

	if err := cache.Expire(cacheKey, 0.1); err != nil {
		t.Fatal(err)
	}
	time.Sleep(200 * time.Millisecond)
	if cache.Exists(cacheKey) {
		t.Fatal("expire failed")
	}

	// 过期后再次 LPush 不应复活旧元素且新元素可见
	if err := cache.LPush(cacheKey, "fresh"); err != nil {
		t.Fatal(err)
	}
	if cache.LLen(cacheKey) != 1 {
		t.Fatalf("expected len 1 after expire + LPush, got %d", cache.LLen(cacheKey))
	}
	if got := cache.LRange(cacheKey, 0, 10); len(got) != 1 || got[0] != "fresh" {
		t.Fatalf("expected [fresh], got %v", got)
	}
}
