package api

import (
	"database/sql"
	"fmt"
)

func (dc *DiskCache) LPush(cacheKey string, cacheValue string) error {
	dc.mu.Lock()
	defer dc.mu.Unlock()

	tx, err := dc.beginTx()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	keyID, _, err := ensureKeyForWrite(tx, cacheKey, nowMilli())
	if err != nil {
		return err
	}

	valueMd5 := md5Hex(cacheValue)
	if _, err := tx.Exec("INSERT INTO cache_value(key_id, value, value_md5) VALUES(?, ?, ?)",
		keyID, cacheValue, valueMd5); err != nil {
		return err
	}

	return tx.Commit()
}

func (dc *DiskCache) LPop(cacheKey string) (string, error) {
	return dc.pop(cacheKey, "left")
}

func (dc *DiskCache) RPop(cacheKey string) (string, error) {
	return dc.pop(cacheKey, "right")
}

func (dc *DiskCache) pop(cacheKey string, turnTo string) (string, error) {
	orderBy := "id ASC"
	if turnTo == "left" {
		orderBy = "id DESC"
	}

	dc.mu.Lock()
	defer dc.mu.Unlock()

	tx, err := dc.beginTx()
	if err != nil {
		return "", err
	}
	defer func() { _ = tx.Rollback() }()

	keyID, isExists, err := getKeyID(tx, cacheKey, nowMilli())
	if err != nil {
		return "", err
	}
	if !isExists {
		return "", sql.ErrNoRows
	}

	var value string
	var valueID int64
	query := fmt.Sprintf("SELECT id, value FROM cache_value WHERE key_id = ? ORDER BY %s LIMIT 1", orderBy)
	if err := tx.QueryRow(query, keyID).Scan(&valueID, &value); err != nil {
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

func (dc *DiskCache) RRange(cacheKey string, offset int64, limit int64) ([]string, error) {
	return dc.listRange(cacheKey, offset, limit, "right")
}

func (dc *DiskCache) LRange(cacheKey string, offset int64, limit int64) ([]string, error) {
	return dc.listRange(cacheKey, offset, limit, "left")
}

func (dc *DiskCache) listRange(cacheKey string, offset int64, limit int64, turnTo string) ([]string, error) {
	orderBy := "v.id ASC"
	if turnTo == "left" {
		orderBy = "v.id DESC"
	}

	query := fmt.Sprintf(
		`SELECT v.value
		 FROM cache_value v
		 JOIN cache_key k ON v.key_id = k.id
		 WHERE k.key = ? AND (k.expire_time IS NULL OR k.expire_time > ?)
		 ORDER BY %s LIMIT ?, ?`,
		orderBy,
	)
	rows, err := dc.db.QueryContext(dc.ctx, query, cacheKey, nowMilli(), offset, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	values := []string{}
	for rows.Next() {
		var value string
		if err := rows.Scan(&value); err != nil {
			return nil, err
		}
		values = append(values, value)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return values, nil
}

func (dc *DiskCache) LLen(cacheKey string) (int64, error) {
	var c int64
	err := dc.db.QueryRowContext(
		dc.ctx,
		`SELECT COUNT(*)
		 FROM cache_value v
		 JOIN cache_key k ON v.key_id = k.id
		 WHERE k.key = ? AND (k.expire_time IS NULL OR k.expire_time > ?)`,
		cacheKey, nowMilli(),
	).Scan(&c)
	return c, err
}

func (dc *DiskCache) LRem(cacheKey string, cacheValue string) error {
	dc.mu.Lock()
	defer dc.mu.Unlock()

	tx, err := dc.beginTx()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	keyID, isExists, err := getKeyID(tx, cacheKey, nowMilli())
	if err != nil {
		return err
	}
	if !isExists {
		return sql.ErrNoRows
	}

	valueMd5 := md5Hex(cacheValue)
	if _, err := tx.Exec("DELETE FROM cache_value WHERE key_id = ? AND value_md5 = ? AND value = ?",
		keyID, valueMd5, cacheValue); err != nil {
		return err
	}
	return tx.Commit()
}
