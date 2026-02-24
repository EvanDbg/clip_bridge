package utils

import (
	"crypto/sha256"
	"encoding/hex"
)

// HashContent 计算内容的 SHA-256 哈希值
func HashContent(content string) string {
	hash := sha256.Sum256([]byte(content))
	return hex.EncodeToString(hash[:])
}

// HashBytes 计算字节数组的 SHA-256 哈希值
func HashBytes(data []byte) string {
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:])
}
