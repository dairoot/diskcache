package cache_test

import (
	"testing"

	"github.com/dairoot/diskcache"
)

func TestSet(t *testing.T) {
	cache := diskcache.NewDiskCache(t.TempDir())
	defer cache.Close()
	valueStr := "value"

	if err := cache.Set("TestSet1", valueStr, 1); err != nil {
		t.Fatal(err)
	}
	if got, err := cache.Get("TestSet1"); err != nil || got != valueStr {
		t.Fatalf("expected %q, got %q (err=%v)", valueStr, got, err)
	}

	if err := cache.Set("TestSet2", valueStr, 1); err != nil {
		t.Fatal(err)
	}
	if got, err := cache.Get("TestSet2"); err != nil || got != valueStr {
		t.Fatalf("expected %q, got %q (err=%v)", valueStr, got, err)
	}
}
