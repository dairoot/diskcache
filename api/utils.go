package api

import (
	"crypto/md5"
	"database/sql"
	"encoding/hex"
	"time"
)

func nowMilli() int64 {
	return time.Now().UnixMilli()
}

func md5Hex(str string) string {
	hash := md5.Sum([]byte(str))
	return hex.EncodeToString(hash[:])
}

func updateKeyIDTTL(tx *sql.Tx, keyID int64, ttl time.Duration, now int64) error {
	var expireTime any
	if ttl != 0 {
		expireTime = now + ttl.Milliseconds()
	}
	_, err := tx.Exec("UPDATE cache_key SET expire_time = ? WHERE id = ?", expireTime, keyID)
	return err
}

func updateKeyID(tx *sql.Tx, keyID int64, now int64) error {
	_, err := tx.Exec("UPDATE cache_key SET access_time = ?, access_count = access_count + 1 WHERE id = ?", now, keyID)
	return err
}

func insertKeyID(tx *sql.Tx, cacheKey string, now int64) (int64, error) {
	result, err := tx.Exec(
		"INSERT INTO cache_key(key, expire_time, access_time, create_time) VALUES(?, NULL, ?, ?)",
		cacheKey, now, now,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func getKeyID(tx *sql.Tx, cacheKey string, now int64) (int64, bool, error) {
	var keyID int64
	var expireTime sql.NullInt64

	err := tx.QueryRow("SELECT id, expire_time FROM cache_key WHERE key = ?", cacheKey).Scan(&keyID, &expireTime)
	if err == sql.ErrNoRows {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}

	if !expireTime.Valid || expireTime.Int64 > now {
		return keyID, true, nil
	}
	// 记录存在但已过期
	return keyID, false, nil
}

// ensureKeyForWrite 获取可写入的 keyID；若 key 不存在则新建，若已过期则清理旧值并重置元数据。
func ensureKeyForWrite(tx *sql.Tx, cacheKey string, now int64) (int64, bool, error) {
	keyID, isExists, err := getKeyID(tx, cacheKey, now)
	if err != nil {
		return 0, false, err
	}

	if keyID == 0 {
		newID, err := insertKeyID(tx, cacheKey, now)
		if err != nil {
			return 0, false, err
		}
		return newID, true, nil
	}

	if !isExists {
		if _, err := tx.Exec("DELETE FROM cache_value WHERE key_id = ?", keyID); err != nil {
			return 0, false, err
		}
		if _, err := tx.Exec(
			"UPDATE cache_key SET expire_time = NULL, access_time = ?, access_count = 1, create_time = ? WHERE id = ?",
			now, now, keyID,
		); err != nil {
			return 0, false, err
		}
		return keyID, true, nil
	}

	if err := updateKeyID(tx, keyID, now); err != nil {
		return 0, false, err
	}
	return keyID, false, nil
}
