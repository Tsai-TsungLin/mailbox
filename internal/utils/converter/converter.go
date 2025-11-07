package converter

import (
	"database/sql"
	"time"

	"github.com/google/uuid"
)

// ToNullString 將 *string 轉換為 sql.NullString
//
//	參數:
//		val *string - 指向字符串的指針
//
//	返回:
//		sql.NullString - 轉換後的 NullString，如果 val 為 nil 或空字符串則 Valid 為 false
func ToNullString(val *string) sql.NullString {
	if val == nil || *val == "" {
		return sql.NullString{Valid: false}
	}
	return sql.NullString{String: *val, Valid: true}
}

// ToNullInt16 將 *int32 轉換為 sql.NullInt16
//
//	參數:
//		val *int32 - 指向 int32 的指針
//
//	返回:
//		sql.NullInt16 - 轉換後的 NullInt16，如果 val 為 nil 則 Valid 為 false
func ToNullInt16(val *int32) sql.NullInt16 {
	if val == nil {
		return sql.NullInt16{Valid: false}
	}
	return sql.NullInt16{Int16: int16(*val), Valid: true}
}

// ToNullUUID 將 *string 解析為 uuid.NullUUID
//
//	參數:
//		val *string - 指向 UUID 字符串的指針
//
//	返回:
//		uuid.NullUUID - 轉換後的 NullUUID，如果 val 為 nil、空字符串或解析失敗則 Valid 為 false
func ToNullUUID(val *string) uuid.NullUUID {
	if val == nil || *val == "" {
		return uuid.NullUUID{Valid: false}
	}
	parsed, err := uuid.Parse(*val)
	if err != nil {
		return uuid.NullUUID{Valid: false}
	}
	return uuid.NullUUID{UUID: parsed, Valid: true}
}

// ToNullTimeFromString 將 *string 解析為 sql.NullTime
//
//	參數:
//		val *string - 指向日期字符串的指針 (格式: YYYY-MM-DD)
//
//	返回:
//		sql.NullTime - 轉換後的 NullTime，如果 val 為 nil、空字符串或解析失敗則 Valid 為 false
func ToNullTimeFromString(val *string) sql.NullTime {
	if val == nil || *val == "" {
		return sql.NullTime{Valid: false}
	}
	t, err := time.Parse("2006-01-02", *val)
	if err != nil {
		return sql.NullTime{Valid: false}
	}
	return sql.NullTime{Time: t, Valid: true}
}

// ToNullInt16FromEnum 將 proto 枚舉轉換為 sql.NullInt16
//
//	參數:
//		val *T - 指向枚舉值的指針，T 必須是基於 int32 的類型
//
//	返回:
//		sql.NullInt16 - 轉換後的 NullInt16，如果 val 為 nil 則 Valid 為 false
func ToNullInt16FromEnum[T ~int32](val *T) sql.NullInt16 {
	if val == nil {
		return sql.NullInt16{Valid: false}
	}
	return sql.NullInt16{Int16: int16(*val), Valid: true}
}

// StringPtr 將字符串轉換為指針
//
//	參數:
//		s string - 字符串值
//
//	返回:
//		*string - 指向字符串的指針
func StringPtr(s string) *string {
	return &s
}
