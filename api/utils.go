package api

import (
	"crypto/md5"
	"database/sql"
	"encoding/hex"
	"time"
)

func nowSec() float64 {
	return float64(time.Now().UnixNano()) / 1e9
}

func GetMd5String(str string) string {
	hash := md5.Sum([]byte(str))
	return hex.EncodeToString(hash[:])
}

func GetValue(tx *sql.Tx, keyID int64) (string, error) {
	var value string
	err := tx.QueryRow("SELECT value FROM cache_value WHERE key_id = ?", keyID).Scan(&value)
	return value, err
}

func UpdateKeyIDTTL(tx *sql.Tx, keyID int64, ttl float64) error {
	return updateKeyIDTTL(tx, keyID, ttl, nowSec())
}

func updateKeyIDTTL(tx *sql.Tx, keyID int64, ttl float64, now float64) error {
	var expireTime any
	if ttl != 0 {
		expireTime = now + ttl
	}

	_, err := tx.Exec("UPDATE cache_key SET expire_time = ? WHERE id = ?", expireTime, keyID)
	return err
}

func UpdateKeyID(tx *sql.Tx, keyID int64) error {
	return updateKeyID(tx, keyID, nowSec())
}

func updateKeyID(tx *sql.Tx, keyID int64, now float64) error {
	_, err := tx.Exec("UPDATE cache_key SET access_time = ?, access_count = access_count + 1 WHERE id = ?", now, keyID)
	return err
}

func InsertKeyID(tx *sql.Tx, cacheKey string) (int64, error) {
	return insertKeyID(tx, cacheKey, nowSec())
}

func insertKeyID(tx *sql.Tx, cacheKey string, now float64) (int64, error) {
	result, err := tx.Exec(
		"INSERT INTO cache_key(key, expire_time, access_time, create_time) VALUES(?, NULL, ?, ?)",
		cacheKey, now, now,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func getKeyID(tx *sql.Tx, cacheKey string, now float64) (int64, bool, error) {
	var keyID int64
	var expireTime sql.NullFloat64

	err := tx.QueryRow("SELECT id, expire_time FROM cache_key WHERE key = ?", cacheKey).Scan(&keyID, &expireTime)
	if err == sql.ErrNoRows {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}

	if !expireTime.Valid || expireTime.Float64 > now {
		return keyID, true, nil
	}
	// 记录存在但已过期
	return keyID, false, nil
}

// ensureKeyForWrite 获取可写入的 keyID；若 key 不存在则新建，若已过期则清理旧值并重置元数据。
// 返回值 isNew 表示是否为新创建（含过期后重建）。
func ensureKeyForWrite(tx *sql.Tx, cacheKey string, now float64) (int64, bool, error) {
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
		// 已过期：清理旧的 cache_value，重置 expire_time 与时间戳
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

// GetKeyIDByCU 保留导出以兼容旧调用
func GetKeyIDByCU(tx *sql.Tx, cacheKey string) (int64, int16) {
	keyID, isNew, err := ensureKeyForWrite(tx, cacheKey, nowSec())
	if err != nil {
		return 0, 0
	}
	if isNew {
		return keyID, 1
	}
	return keyID, 0
}
