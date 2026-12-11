package diskcache

import (
	"github.com/dairoot/diskcache/api"
)

const defaultShards = 1

// NewDiskCache 创建默认 1 分片的 DiskCache
func NewDiskCache(baseDir string) (*api.ShardedDiskCache, error) {
	return api.NewShardedDiskCache(baseDir, defaultShards)
}

// NewDiskCacheWithShards 创建自定义分片数的 DiskCache
func NewDiskCacheWithShards(baseDir string, numShards int) (*api.ShardedDiskCache, error) {
	return api.NewShardedDiskCache(baseDir, numShards)
}
