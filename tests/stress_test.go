package cache_test

import (
	"fmt"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/dairoot/diskcache"
)

func TestStress(t *testing.T) {
	const valueStr = "value"
	const stressCount = 10000
	cache, err := diskcache.NewDiskCache(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer cache.Close()

	var wg sync.WaitGroup
	var errCount atomic.Int64

	// 并发 Set 操作
	start := time.Now()
	for i := range stressCount {
		cacheKey := "TestStress" + strconv.Itoa(i)
		val := strconv.Itoa(i)
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := cache.Set(cacheKey, val, 30*time.Second); err != nil {
				errCount.Add(1)
			}
		}()
	}
	wg.Wait()
	if errCount.Load() > 0 {
		t.Fatalf("concurrent Set had %d errors", errCount.Load())
	}
	fmt.Printf("并发 Set 操作 (%d 次): %v\n", stressCount, time.Since(start))

	// 顺序 Set 操作
	start = time.Now()
	for i := range stressCount {
		cacheKey := "TestStress" + strconv.Itoa(i)
		if err := cache.Set(cacheKey, valueStr, 30*time.Second); err != nil {
			t.Fatalf("sequential Set %s failed: %v", cacheKey, err)
		}
	}
	fmt.Printf("顺序 Set 操作 (%d 次): %v\n", stressCount, time.Since(start))

	// Get 操作
	start = time.Now()
	for i := range stressCount {
		cacheKey := "TestStress" + strconv.Itoa(i)
		got, err := cache.Get(cacheKey)
		if err != nil || got != valueStr {
			t.Fatalf("Get %s failed: got %q, err=%v", cacheKey, got, err)
		}
	}
	fmt.Printf("Get 操作 (%d 次): %v\n", stressCount, time.Since(start))

	// 并发 Incr 一致性验证
	var incrWg sync.WaitGroup
	const incrCount = 200
	for range incrCount {
		incrWg.Add(1)
		go func() {
			defer incrWg.Done()
			if v, err := cache.Incr("concurrent_counter"); err != nil || v <= 0 {
				errCount.Add(1)
			}
		}()
	}
	incrWg.Wait()
	if errCount.Load() > 0 {
		t.Fatalf("concurrent Incr had %d errors", errCount.Load())
	}
	if got, err := cache.Get("concurrent_counter"); err != nil || got != strconv.Itoa(incrCount) {
		t.Fatalf("expected counter %d, got %q (err=%v)", incrCount, got, err)
	}

	// Del 操作
	start = time.Now()
	for i := range stressCount {
		cacheKey := "TestStress" + strconv.Itoa(i)
		if err := cache.Del(cacheKey); err != nil {
			t.Fatalf("Del %s failed: %v", cacheKey, err)
		}
	}
	fmt.Printf("Del 操作 (%d 次): %v\n", stressCount, time.Since(start))

	// LPush 操作
	start = time.Now()
	for i := range stressCount {
		if err := cache.LPush("TestStressList", "TestStress"+strconv.Itoa(i)); err != nil {
			t.Fatalf("LPush failed: %v", err)
		}
	}
	if got, err := cache.LLen("TestStressList"); err != nil || got != stressCount {
		t.Fatalf("expected LLen %d, got %d (err=%v)", stressCount, got, err)
	}
	fmt.Printf("LPush 操作 (%d 次): %v\n", stressCount, time.Since(start))
}
