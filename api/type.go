package api

import (
	"context"
	"database/sql"
	"hash/fnv"
	"sync"
)

type DiskCache struct {
	ctx       context.Context
	cancel    context.CancelFunc
	db        *sql.DB
	mu        sync.Mutex
	stopCh    chan struct{}
	closeOnce sync.Once
	wg        sync.WaitGroup
}

// Close 停止后台维护并关闭数据库连接（幂等且并发安全）
func (dc *DiskCache) Close() error {
	var closeErr error
	dc.closeOnce.Do(func() {
		if dc.stopCh != nil {
			close(dc.stopCh)
		}
		if dc.cancel != nil {
			dc.cancel()
		}
		dc.wg.Wait()
		if dc.db != nil {
			closeErr = dc.db.Close()
		}
	})
	return closeErr
}

// ShardedDiskCache 将 key 按 fnv32a 哈希路由到多个独立 SQLite 分片
type ShardedDiskCache struct {
	shards    []*DiskCache
	numShards uint32
}

func (s *ShardedDiskCache) shard(key string) *DiskCache {
	h := fnv.New32a()
	_, _ = h.Write([]byte(key))
	return s.shards[h.Sum32()%s.numShards]
}

// Close 关闭所有分片
func (s *ShardedDiskCache) Close() error {
	var lastErr error
	for _, dc := range s.shards {
		if err := dc.Close(); err != nil {
			lastErr = err
		}
	}
	return lastErr
}
