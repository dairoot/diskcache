package cache_test

import (
	"encoding/json"
	"testing"

	"github.com/dairoot/diskcache"
)

func TestExists(t *testing.T) {
	cacheKey := "TestExists"

	cache, err := diskcache.NewDiskCache(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer cache.Close()

	data := map[string]interface{}{"name": "Tom"}
	value, _ := json.Marshal(data)
	valueStr := string(value)

	if err := cache.Set(cacheKey, valueStr, 0); err != nil {
		t.Fatal(err)
	}

	exists, err := cache.Exists(cacheKey)
	if err != nil || !exists {
		t.Fatalf("Exists API failed: expected true, got %v (err=%v)", exists, err)
	}

	exists, err = cache.Exists("NonExistentKey")
	if err != nil || exists {
		t.Fatalf("Exists API failed: expected false, got %v (err=%v)", exists, err)
	}
}
