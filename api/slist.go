package api

import "database/sql"

func (dc *DiskCache) SAdd(cacheKey string, cacheValue string) error {
	dc.mu.Lock()
	defer dc.mu.Unlock()

	tx, err := dc.beginTx()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	keyID, _, err := ensureKeyForWrite(tx, cacheKey, nowSec())
	if err != nil {
		return err
	}

	valueMd5 := GetMd5String(cacheValue)
	var valueID int64
	err = tx.QueryRow(
		"SELECT id FROM cache_value WHERE key_id = ? AND value_md5 = ? AND value = ? LIMIT 1",
		keyID, valueMd5, cacheValue,
	).Scan(&valueID)

	if err == nil {
		// 集合中已存在该元素，无需重复插入
		return tx.Commit()
	}
	if err != sql.ErrNoRows {
		return err
	}

	if _, err := tx.Exec(
		"INSERT INTO cache_value(key_id, value, value_md5) VALUES(?, ?, ?)",
		keyID, cacheValue, valueMd5,
	); err != nil {
		return err
	}

	return tx.Commit()
}

func (dc *DiskCache) SPop(cacheKey string) (string, error) {
	dc.mu.Lock()
	defer dc.mu.Unlock()

	tx, err := dc.beginTx()
	if err != nil {
		return "", err
	}
	defer func() { _ = tx.Rollback() }()

	keyID, isExists, err := getKeyID(tx, cacheKey, nowSec())
	if err != nil {
		return "", err
	}
	if !isExists {
		return "", sql.ErrNoRows
	}

	var value string
	var valueID int64
	if err := tx.QueryRow(
		"SELECT id, value FROM cache_value WHERE key_id = ? ORDER BY RANDOM() LIMIT 1",
		keyID,
	).Scan(&valueID, &value); err != nil {
		return "", err
	}

	if _, err := tx.Exec("DELETE FROM cache_value WHERE id = ?", valueID); err != nil {
		return "", err
	}

	if err := tx.Commit(); err != nil {
		return "", err
	}
	return value, nil
}

func (dc *DiskCache) SRem(cacheKey string, cacheValue string) error {
	return dc.LRem(cacheKey, cacheValue)
}
