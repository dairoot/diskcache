# DiskCache: Disk Backed Cache

DiskCache is a disk and file-backed caching library, used in the same way as Redis.

### Installation

```sh
go get github.com/dairoot/diskcache
```

### Usage

```go
package main

import (
	"log"
	"time"

	"github.com/dairoot/diskcache"
)

func main() {
	cacheKey := "cache_key"
	valueStr := "value"
	cache, err := diskcache.NewDiskCache(".cache/")
	if err != nil {
		log.Fatal(err)
	}
	defer cache.Close()

	// Add an item that never expires.
	_ = cache.Set(cacheKey, valueStr, 0)

	// Set the item in the cache if it doesn't already exist.
	_, _ = cache.SetNx(cacheKey, valueStr, 0)

	// Get the item from the cache.
	_, _ = cache.Get(cacheKey)

	// Remove the item from the cache.
	_ = cache.Del(cacheKey)

	// Check if the item exists in the cache.
	_, _ = cache.Exists(cacheKey)

	// Set an item that expires in 60 seconds.
	_ = cache.Expire(cacheKey, 60*time.Second)

	// Adds a list item
	_ = cache.LPush(cacheKey, "xx1")
	_ = cache.LPush(cacheKey, "xx2")
	_ = cache.LPush(cacheKey, "xx3")

	// Removes the specified values from the list stored at key
	_ = cache.LRem(cacheKey, "xx2")

	// Returns the length of the list stored at key
	_, _ = cache.LLen(cacheKey)

	// Removes and returns the first element of the list
	_, _ = cache.LPop(cacheKey)

	// Removes and returns the last element of the list
	_, _ = cache.RPop(cacheKey)

	// Returns elements within the specified interval in the list
	_, _ = cache.LRange(cacheKey, 0, 3)

	// Adds the specified members to the set stored at key
	_ = cache.SAdd(cacheKey, "xx1")
	_ = cache.SAdd(cacheKey, "xx2")
	_ = cache.SAdd(cacheKey, "xx3")

	// Removes the specified values from the set stored at key
	_ = cache.SRem(cacheKey, "xx2")

	// Removes and returns one random element from the set value stored at key
	_, _ = cache.SPop(cacheKey)

	// Increment the integer value of a key by one
	_, _ = cache.Incr("counter_key")
}
```
