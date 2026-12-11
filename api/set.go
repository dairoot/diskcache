package api

import "time"

func (dc *DiskCache) SetNx(cacheKey string, cacheValue string, ttl time.Duration) (bool, error) {
	dc.mu.Lock()
	defer dc.mu.Unlock()

	tx, err := dc.beginTx()
	if err != nil {
		return false, err
	}
	defer func() { _ = tx.Rollback() }()

	now := nowMilli()
	keyID, isExists, err := getKeyID(tx, cacheKey, now)
	if err != nil {
		return false, err
	}
	// key 已存在且未过期：不覆盖原值也不修改 TTL
	if isExists {
		return false, nil
	}

	if keyID == 0 {
		keyID, err = insertKeyID(tx, cacheKey, now)
		if err != nil {
			return false, err
		}
	} else {
		if _, err := tx.Exec("DELETE FROM cache_value WHERE key_id = ?", keyID); err != nil {
			return false, err
		}
		if _, err := tx.Exec(
			"UPDATE cache_key SET expire_time = NULL, access_time = ?, access_count = 1, create_time = ? WHERE id = ?",
			now, now, keyID,
		); err != nil {
			return false, err
		}
	}

	if err := updateKeyIDTTL(tx, keyID, ttl, now); err != nil {
		return false, err
	}
	if _, err := tx.Exec("INSERT INTO cache_value(key_id, value) VALUES(?, ?)", keyID, cacheValue); err != nil {
		return false, err
	}

	if err := tx.Commit(); err != nil {
		return false, err
	}
	return true, nil
}

func (dc *DiskCache) Set(cacheKey string, cacheValue string, ttl time.Duration) error {
	dc.mu.Lock()
	defer dc.mu.Unlock()

	tx, err := dc.beginTx()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	now := nowMilli()
	keyID, _, err := ensureKeyForWrite(tx, cacheKey, now)
	if err != nil {
		return err
	}

	if err := updateKeyIDTTL(tx, keyID, ttl, now); err != nil {
		return err
	}

	if _, err := tx.Exec("DELETE FROM cache_value WHERE key_id = ?", keyID); err != nil {
		return err
	}
	if _, err := tx.Exec("INSERT INTO cache_value(key_id, value) VALUES(?, ?)", keyID, cacheValue); err != nil {
		return err
	}

	return tx.Commit()
}
