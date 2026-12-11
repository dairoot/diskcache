package cache_test

import (
	"testing"
	"time"

	"github.com/dairoot/diskcache"
)

func TestSet(t *testing.T) {
	cache, err := diskcache.NewDiskCache(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer cache.Close()
	valueStr := "value"

	if err := cache.Set("TestSet1", valueStr, time.Second); err != nil {
		t.Fatal(err)
	}
	if got, err := cache.Get("TestSet1"); err != nil || got != valueStr {
		t.Fatalf("expected %q, got %q (err=%v)", valueStr, got, err)
	}

	if err := cache.Set("TestSet2", valueStr, time.Second); err != nil {
		t.Fatal(err)
	}
	if got, err := cache.Get("TestSet2"); err != nil || got != valueStr {
		t.Fatalf("expected %q, got %q (err=%v)", valueStr, got, err)
	}
}
