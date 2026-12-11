package api

import (
	"database/sql"
	"fmt"
	"strconv"
)

func (dc *DiskCache) Incr(cacheKey string) (int64, error) {
	dc.mu.Lock()
	defer dc.mu.Unlock()

	tx, err := dc.beginTx()
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	keyID, _, err := ensureKeyForWrite(tx, cacheKey, nowMilli())
	if err != nil {
		return 0, err
	}

	var valueID int64
	var value string
	err = tx.QueryRow("SELECT id, value FROM cache_value WHERE key_id = ? LIMIT 1", keyID).Scan(&valueID, &value)
	if err == nil {
		currentValue, parseErr := strconv.ParseInt(value, 10, 64)
		if parseErr != nil {
			return 0, fmt.Errorf("value %q is not an integer: %w", value, parseErr)
		}
		newValue := currentValue + 1
		if _, err := tx.Exec("UPDATE cache_value SET value = ? WHERE id = ?", strconv.FormatInt(newValue, 10), valueID); err != nil {
			return 0, err
		}
		if err := tx.Commit(); err != nil {
			return 0, err
		}
		return newValue, nil
	}
	if err != sql.ErrNoRows {
		return 0, err
	}

	if _, err := tx.Exec("INSERT INTO cache_value(key_id, value) VALUES(?, ?)", keyID, "1"); err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return 1, nil
}
