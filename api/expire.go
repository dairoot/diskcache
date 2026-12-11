package api

import "database/sql"

func (dc *DiskCache) Expire(cacheKey string, ttl float64) error {
	dc.mu.Lock()
	defer dc.mu.Unlock()

	tx, err := dc.beginTx()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	now := nowSec()
	keyID, isExists, err := getKeyID(tx, cacheKey, now)
	if err != nil {
		return err
	}
	if !isExists {
		return sql.ErrNoRows
	}

	if err := updateKeyID(tx, keyID, now); err != nil {
		return err
	}
	if err := updateKeyIDTTL(tx, keyID, ttl, now); err != nil {
		return err
	}

	return tx.Commit()
}
