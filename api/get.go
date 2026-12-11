package api

func (dc *DiskCache) GetKeyIDNotTx(cacheKey string) (int64, error) {
	var keyID int64
	err := dc.DB.QueryRowContext(
		dc.Ctx,
		"SELECT id FROM cache_key WHERE key = ? AND (expire_time IS NULL OR expire_time > ?)",
		cacheKey, nowSec(),
	).Scan(&keyID)
	if err != nil {
		return 0, err
	}
	return keyID, nil
}

func (dc *DiskCache) Get(cacheKey string) (string, error) {
	var value string
	err := dc.DB.QueryRowContext(
		dc.Ctx,
		`SELECT v.value
		 FROM cache_value v
		 JOIN cache_key k ON v.key_id = k.id
		 WHERE k.key = ? AND (k.expire_time IS NULL OR k.expire_time > ?)
		 LIMIT 1`,
		cacheKey, nowSec(),
	).Scan(&value)
	if err != nil {
		return "", err
	}
	return value, nil
}
