package project

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
)

func NewID() (string, error) {
	idBytes := make([]byte, 16)

	if _, err := rand.Read(idBytes); err != nil {
		return "", fmt.Errorf("生成项目 ID 时发生错误：%w", err)
	}
	return hex.EncodeToString(idBytes), nil
}
