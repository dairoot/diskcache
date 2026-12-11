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
	cache, err := diskcache.NewDiskCache(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer cache.Close()

	cacheKey := "TestList"
	valuesList := []string{"1", "2", "3", "4", "5"}
	for _, value := range valuesList {
		if err := cache.LPush(cacheKey, value); err != nil {
			t.Fatal(err)
		}
	}

	llen, err := cache.LLen(cacheKey)
	if err != nil || llen != int64(len(valuesList)) {
		t.Fatalf("LLen API failed: got %d (err=%v)", llen, err)
	}

	cacheList, err := cache.LRange(cacheKey, 0, llen)
	if err != nil || strings.Join(cacheList, ",") != strings.Join(reverse(valuesList)[0:llen], ",") {
		t.Fatalf("LRange API failed: got %v (err=%v)", cacheList, err)
	}

	cacheList, err = cache.RRange(cacheKey, 0, llen)
	if err != nil || strings.Join(cacheList, ",") != strings.Join(valuesList[0:llen], ",") {
		t.Fatalf("RRange API failed: got %v (err=%v)", cacheList, err)
	}

	cacheData, err := cache.LPop(cacheKey)
	if err != nil || cacheData != valuesList[len(valuesList)-1] {
		t.Fatalf("LPop API failed: got %q, err=%v", cacheData, err)
	}

	cacheData, err = cache.RPop(cacheKey)
	if err != nil || cacheData != valuesList[0] {
		t.Fatalf("RPop API failed: got %q, err=%v", cacheData, err)
	}

	cacheListV1, err := cache.LRange(cacheKey, 0, llen)
	if err != nil {
		t.Fatal(err)
	}
	if err := cache.LRem(cacheKey, cacheListV1[0]); err != nil {
		t.Fatal(err)
	}
	cacheListV2, err := cache.LRange(cacheKey, 0, llen)
	if err != nil || strings.Join(cacheListV1[1:], ",") != strings.Join(cacheListV2, ",") {
		t.Fatalf("LRem/LRange API failed: got %v (err=%v)", cacheListV2, err)
	}

	if err := cache.Expire(cacheKey, 100*time.Millisecond); err != nil {
		t.Fatal(err)
	}
	time.Sleep(200 * time.Millisecond)
	if exists, err := cache.Exists(cacheKey); err != nil || exists {
		t.Fatalf("expire failed (exists=%v, err=%v)", exists, err)
	}

	// 过期后再次 LPush 不应复活旧元素且新元素可见
	if err := cache.LPush(cacheKey, "fresh"); err != nil {
		t.Fatal(err)
	}
	if gotLen, err := cache.LLen(cacheKey); err != nil || gotLen != 1 {
		t.Fatalf("expected len 1 after expire + LPush, got %d (err=%v)", gotLen, err)
	}
	if got, err := cache.LRange(cacheKey, 0, 10); err != nil || len(got) != 1 || got[0] != "fresh" {
		t.Fatalf("expected [fresh], got %v (err=%v)", got, err)
	}
}
