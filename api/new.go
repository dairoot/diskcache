package api

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

func newDiskCache(baseDir string, dbName string) (*DiskCache, error) {
	if err := os.MkdirAll(baseDir, 0o755); err != nil {
		return nil, fmt.Errorf("create cache dir %q: %w", baseDir, err)
	}

	dbPath := filepath.Join(baseDir, dbName)
	dsn := dbPath + "?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=synchronous(NORMAL)&_pragma=foreign_keys(ON)&_pragma=auto_vacuum(INCREMENTAL)&_pragma=wal_autocheckpoint(1000)&_pragma=journal_size_limit(67108864)"

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite %q: %w", dbPath, err)
	}
	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(4)

	ctx, cancel := context.WithCancel(context.Background())
	if err := db.PingContext(ctx); err != nil {
		cancel()
		_ = db.Close()
		return nil, fmt.Errorf("ping sqlite %q: %w", dbPath, err)
	}

	dc := &DiskCache{
		ctx:    ctx,
		cancel: cancel,
		db:     db,
		stopCh: make(chan struct{}),
	}
	if err := dc.initDb(); err != nil {
		_ = dc.Close()
		return nil, err
	}
	return dc, nil
}

// NewShardedDiskCache 创建分片 DiskCache，每个分片对应独立的 SQLite 文件
func NewShardedDiskCache(baseDir string, numShards int) (*ShardedDiskCache, error) {
	if numShards <= 0 {
		return nil, fmt.Errorf("numShards must be > 0, got %d", numShards)
	}

	shards := make([]*DiskCache, 0, numShards)
	cleanup := func() {
		for _, dc := range shards {
			_ = dc.Close()
		}
	}

	for i := 0; i < numShards; i++ {
		dc, err := newDiskCache(baseDir, fmt.Sprintf("cache_%d.db", i))
		if err != nil {
			cleanup()
			return nil, err
		}
		_ = dc.DelExpire()
		dc.startMaintenance(5 * time.Minute)
		shards = append(shards, dc)
	}

	return &ShardedDiskCache{
		shards:    shards,
		numShards: uint32(numShards),
	}, nil
}

func (dc *DiskCache) initDb() error {
	stmts := []string{
		"PRAGMA journal_mode = WAL;",
		"PRAGMA foreign_keys = ON;",
		"PRAGMA auto_vacuum = INCREMENTAL;",
		"PRAGMA wal_autocheckpoint = 1000;",
		"PRAGMA journal_size_limit = 67108864;",
		`CREATE TABLE IF NOT EXISTS cache_key (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			key TEXT NOT NULL,
			access_count INTEGER DEFAULT 0,
			expire_time INTEGER,
			access_time INTEGER NOT NULL,
			create_time INTEGER NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS cache_value (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			key_id INTEGER NOT NULL REFERENCES cache_key(id) ON DELETE CASCADE,
			value_md5 TEXT,
			value BLOB NOT NULL
		);`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_cache_key_key ON cache_key(key);`,
		`CREATE INDEX IF NOT EXISTS idx_cache_key_expire_time ON cache_key(expire_time) WHERE expire_time IS NOT NULL;`,
		`CREATE INDEX IF NOT EXISTS idx_cache_value_key_id ON cache_value(key_id);`,
		`CREATE INDEX IF NOT EXISTS idx_cache_value_key_id_md5 ON cache_value(key_id, value_md5) WHERE value_md5 IS NOT NULL;`,
	}

	for _, stmt := range stmts {
		if _, err := dc.db.ExecContext(dc.ctx, stmt); err != nil {
			return fmt.Errorf("init db statement failed: %w", err)
		}
	}
	return nil
}

// Vacuum 执行增量回收和 WAL checkpoint，释放已删除数据占用的磁盘空间
func (dc *DiskCache) Vacuum() error {
	dc.mu.Lock()
	defer dc.mu.Unlock()
	if _, err := dc.db.ExecContext(dc.ctx, "PRAGMA incremental_vacuum(500);"); err != nil {
		return err
	}
	_, err := dc.db.ExecContext(dc.ctx, "PRAGMA wal_checkpoint(PASSIVE);")
	return err
}

func (dc *DiskCache) startMaintenance(interval time.Duration) {
	dc.wg.Add(1)
	go func() {
		defer dc.wg.Done()
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-dc.stopCh:
				return
			case <-ticker.C:
				_ = dc.DelExpire()
				_ = dc.Vacuum()
			}
		}
	}()
}

func (dc *DiskCache) beginTx() (*sql.Tx, error) {
	return dc.db.BeginTx(dc.ctx, nil)
}
