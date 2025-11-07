package crypto

import (
	"crypto/sha256"
	"fmt"
)

// HashPassword 使用 SHA-256 算法對密碼進行哈希加密
//
//	參數:
//		password string - 明文密碼
//
//	返回:
//		string - SHA-256 哈希值（小寫十六進制字符串）
func HashPassword(password string) string {
	hasher := sha256.New()
	hasher.Write([]byte(password))
	return fmt.Sprintf("%x", hasher.Sum(nil))
}

// VerifyPassword 驗證密碼是否與哈希值匹配
//
//	參數:
//		password string - 明文密碼
//		hash string - 存儲的密碼哈希值
//
//	返回:
//		bool - 密碼是否匹配
func VerifyPassword(password, hash string) bool {
	return HashPassword(password) == hash
}
