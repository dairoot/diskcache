package cache_test

import (
	"encoding/json"
	"testing"

	"github.com/dairoot/diskcache"
)

func TestExists(t *testing.T) {
	cacheKey := "TestExists"

	cache := diskcache.NewDiskCache(t.TempDir())
	defer cache.Close()

	data := map[string]interface{}{"name": "Tom"}
	value, _ := json.Marshal(data)
	valueStr := string(value)

	if err := cache.Set(cacheKey, valueStr, 0); err != nil {
		t.Fatal(err)
	}

	if !cache.Exists(cacheKey) {
		t.Fatal("Exists API failed: expected true")
	}

	if cache.Exists("NonExistentKey") {
		t.Fatal("Exists API failed: expected false")
	}
}
