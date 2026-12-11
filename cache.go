package diskcache

import (
	"github.com/dairoot/diskcache/api"
)

const defaultShards = 1

// NewDiskCache 创建默认 1 分片的 DiskCache
func NewDiskCache(baseDir string) *api.ShardedDiskCache {
	return api.CreateShardedConn(baseDir, defaultShards)
}

// NewDiskCacheWithShards 创建自定义分片数的 DiskCache
func NewDiskCacheWithShards(baseDir string, numShards int) *api.ShardedDiskCache {
	return api.CreateShardedConn(baseDir, numShards)
}

// OpenDiskCache 创建分片 DiskCache 并返回初始化错误（推荐新代码使用）
func OpenDiskCache(baseDir string, numShards int) (*api.ShardedDiskCache, error) {
	return api.OpenShardedConn(baseDir, numShards)
}
