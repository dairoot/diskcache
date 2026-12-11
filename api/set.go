package api

func (dc *DiskCache) SetNx(cacheKey string, cacheValue string, ttl float64) (int16, error) {
	dc.mu.Lock()
	defer dc.mu.Unlock()

	tx, err := dc.beginTx()
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	now := nowSec()
	keyID, isExists, err := getKeyID(tx, cacheKey, now)
	if err != nil {
		return 0, err
	}
	// key 已存在且未过期：不覆盖原值也不修改 TTL
	if isExists {
		return 0, nil
	}

	if keyID == 0 {
		keyID, err = insertKeyID(tx, cacheKey, now)
		if err != nil {
			return 0, err
		}
	} else {
		// key 已过期：清理旧值并重置元数据
		if _, err := tx.Exec("DELETE FROM cache_value WHERE key_id = ?", keyID); err != nil {
			return 0, err
		}
		if _, err := tx.Exec(
			"UPDATE cache_key SET expire_time = NULL, access_time = ?, access_count = 1, create_time = ? WHERE id = ?",
			now, now, keyID,
		); err != nil {
			return 0, err
		}
	}

	if err := updateKeyIDTTL(tx, keyID, ttl, now); err != nil {
		return 0, err
	}

	if _, err := tx.Exec("INSERT INTO cache_value(key_id, value) VALUES(?, ?)", keyID, cacheValue); err != nil {
		return 0, err
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return 1, nil
}

func (dc *DiskCache) Set(cacheKey string, cacheValue string, ttl float64) error {
	dc.mu.Lock()
	defer dc.mu.Unlock()

	tx, err := dc.beginTx()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	now := nowSec()
	keyID, _, err := ensureKeyForWrite(tx, cacheKey, now)
	if err != nil {
		return err
	}

	if err := updateKeyIDTTL(tx, keyID, ttl, now); err != nil {
		return err
	}

	// 清除旧值再写入，避免同 key 从 List/Set 切为 String 时残留多条记录
	if _, err := tx.Exec("DELETE FROM cache_value WHERE key_id = ?", keyID); err != nil {
		return err
	}
	if _, err := tx.Exec("INSERT INTO cache_value(key_id, value) VALUES(?, ?)", keyID, cacheValue); err != nil {
		return err
	}

	return tx.Commit()
}
