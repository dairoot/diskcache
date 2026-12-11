package api

import "database/sql"

func (dc *DiskCache) Exists(cacheKey string) (bool, error) {
	var id int64
	err := dc.db.QueryRowContext(
		dc.ctx,
		"SELECT id FROM cache_key WHERE key = ? AND (expire_time IS NULL OR expire_time > ?) LIMIT 1",
		cacheKey, nowMilli(),
	).Scan(&id)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}
