package project

import (
	"encoding/hex"
	"testing"
)

func TestNewID(t *testing.T) {
	generatedID, err := NewID()

	if err != nil {
		t.Fatalf("生成 ID 失败：%v", err)
	}

	decodedBytes, err := hex.DecodeString(generatedID)

	if err != nil {
		t.Fatalf("ID 不是有效的十六进制字符串：%v", err)
	}

	if len(decodedBytes) != 16 {
		t.Fatalf("ID 应包含 16 个字节，实际为 %d ", len(decodedBytes))
	}

	t.Logf("生成的项目ID: %s", generatedID)
}
