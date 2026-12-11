package api

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

func OpenDiskCacheConn(baseDir string, dbName string) (*DiskCache, error) {
	if err := os.MkdirAll(baseDir, 0o755); err != nil {
		return nil, fmt.Errorf("create cache dir %q: %w", baseDir, err)
	}

	dbPath := filepath.Join(baseDir, dbName)
	dsn := dbPath + "?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=synchronous(NORMAL)&_pragma=auto_vacuum(INCREMENTAL)&_pragma=wal_autocheckpoint(1000)&_pragma=journal_size_limit(67108864)"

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

	return &DiskCache{
		Ctx:    ctx,
		cancel: cancel,
		DB:     db,
		stopCh: make(chan struct{}),
	}, nil
}

func CreateDiskCacheConn(baseDir string, dbName string) *DiskCache {
	dc, err := OpenDiskCacheConn(baseDir, dbName)
	if err != nil {
		log.Fatal(err)
	}
	return dc
}

// OpenShardedConn 创建分片 DiskCache，每个分片对应独立的 SQLite 文件
func OpenShardedConn(baseDir string, numShards int) (*ShardedDiskCache, error) {
	if numShards <= 0 {
		numShards = 1
	}

	shards := make([]*DiskCache, 0, numShards)
	cleanup := func() {
		for _, dc := range shards {
			_ = dc.Close()
		}
	}

	for i := 0; i < numShards; i++ {
		dc, err := OpenDiskCacheConn(baseDir, fmt.Sprintf("cache_%d.db", i))
		if err != nil {
			cleanup()
			return nil, err
		}
		if err := dc.initDb(); err != nil {
			_ = dc.Close()
			cleanup()
			return nil, err
		}
		_ = dc.DelExpire()
		dc.StartMaintenance(5 * time.Minute)
		shards = append(shards, dc)
	}

	return &ShardedDiskCache{
		shards:    shards,
		numShards: uint32(numShards),
	}, nil
}

// CreateShardedConn 创建分片 DiskCache，初始化失败时终止进程
func CreateShardedConn(baseDir string, numShards int) *ShardedDiskCache {
	sc, err := OpenShardedConn(baseDir, numShards)
	if err != nil {
		log.Fatal(err)
	}
	return sc
}

func (dc *DiskCache) InitDb() {
	if err := dc.initDb(); err != nil {
		log.Fatal(err)
	}
}

func (dc *DiskCache) initDb() error {
	stmts := []string{
		"PRAGMA journal_mode = WAL;",
		"PRAGMA auto_vacuum = INCREMENTAL;",
		"PRAGMA wal_autocheckpoint = 1000;",
		"PRAGMA journal_size_limit = 67108864;",
		`CREATE TABLE IF NOT EXISTS cache_key (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			key TEXT NOT NULL,
			access_count INTEGER DEFAULT 0,
			expire_time REAL,
			access_time REAL NOT NULL,
			create_time REAL NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS cache_value (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			key_id INTEGER NOT NULL,
			value_md5 TEXT,
			value BLOB NOT NULL
		);`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_cache_key_key ON cache_key(key);`,
		`CREATE INDEX IF NOT EXISTS idx_cache_key_expire_time ON cache_key(expire_time) WHERE expire_time IS NOT NULL;`,
		`CREATE INDEX IF NOT EXISTS idx_cache_value_value_md5 ON cache_value(value_md5) WHERE value_md5 IS NOT NULL;`,
		`CREATE INDEX IF NOT EXISTS idx_cache_value_key_id ON cache_value(key_id);`,
		`CREATE INDEX IF NOT EXISTS idx_cache_value_key_id_md5 ON cache_value(key_id, value_md5) WHERE value_md5 IS NOT NULL;`,
	}

	for _, stmt := range stmts {
		if _, err := dc.DB.ExecContext(dc.Ctx, stmt); err != nil {
			return fmt.Errorf("init db statement failed: %w", err)
		}
	}
	return nil
}

// Vacuum 执行增量回收和 WAL checkpoint，释放已删除数据占用的磁盘空间
func (dc *DiskCache) Vacuum() {
	dc.mu.Lock()
	defer dc.mu.Unlock()
	_, _ = dc.DB.ExecContext(dc.Ctx, "PRAGMA incremental_vacuum(500);")
	_, _ = dc.DB.ExecContext(dc.Ctx, "PRAGMA wal_checkpoint(PASSIVE);")
}

// StartMaintenance 启动后台 goroutine，定期清理过期数据并回收磁盘空间
func (dc *DiskCache) StartMaintenance(interval time.Duration) {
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
				dc.Vacuum()
			}
		}
	}()
}

func (dc *DiskCache) beginTx() (*sql.Tx, error) {
	return dc.DB.BeginTx(dc.Ctx, nil)
}

// Tx 开启一个事务（保留以兼容旧调用，新代码请使用 beginTx）
func (dc *DiskCache) Tx() *sql.Tx {
	tx, err := dc.beginTx()
	if err != nil {
		return nil
	}
	return tx
}
