package api

import (
	"strings"
)

const delExpireBatchSize = 500

func (dc *DiskCache) DelExpire() error {
	for {
		deleted, err := dc.delExpireBatch(delExpireBatchSize)
		if err != nil {
			return err
		}
		if deleted < delExpireBatchSize {
			return nil
		}
	}
}

func (dc *DiskCache) delExpireBatch(limit int) (int, error) {
	dc.mu.Lock()
	defer dc.mu.Unlock()

	rows, err := dc.DB.QueryContext(
		dc.Ctx,
		"SELECT id FROM cache_key WHERE expire_time IS NOT NULL AND expire_time <= ? LIMIT ?",
		nowSec(), limit,
	)
	if err != nil {
		return 0, err
	}

	var keyIDs []any
	for rows.Next() {
		var keyID int64
		if err := rows.Scan(&keyID); err != nil {
			_ = rows.Close()
			return 0, err
		}
		keyIDs = append(keyIDs, keyID)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return 0, err
	}
	_ = rows.Close()

	if len(keyIDs) == 0 {
		return 0, nil
	}

	tx, err := dc.beginTx()
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	placeholders := strings.Repeat("?,", len(keyIDs))
	placeholders = placeholders[:len(placeholders)-1]

	if _, err := tx.Exec("DELETE FROM cache_value WHERE key_id IN ("+placeholders+")", keyIDs...); err != nil {
		return 0, err
	}
	if _, err := tx.Exec("DELETE FROM cache_key WHERE id IN ("+placeholders+")", keyIDs...); err != nil {
		return 0, err
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return len(keyIDs), nil
}

func (dc *DiskCache) Del(cacheKey string) error {
	dc.mu.Lock()
	defer dc.mu.Unlock()

	tx, err := dc.beginTx()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	var keyID int64
	err = tx.QueryRow("SELECT id FROM cache_key WHERE key = ?", cacheKey).Scan(&keyID)
	if err != nil {
		return err
	}

	if _, err := tx.Exec("DELETE FROM cache_value WHERE key_id = ?", keyID); err != nil {
		return err
	}
	if _, err := tx.Exec("DELETE FROM cache_key WHERE id = ?", keyID); err != nil {
		return err
	}

	return tx.Commit()
}
