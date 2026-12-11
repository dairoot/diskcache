package api

func (dc *DiskCache) Get(cacheKey string) (string, error) {
	var value string
	err := dc.db.QueryRowContext(
		dc.ctx,
		`SELECT v.value
		 FROM cache_value v
		 JOIN cache_key k ON v.key_id = k.id
		 WHERE k.key = ? AND (k.expire_time IS NULL OR k.expire_time > ?)
		 LIMIT 1`,
		cacheKey, nowMilli(),
	).Scan(&value)
	if err != nil {
		return "", err
	}
	return value, nil
}
