// Package utils 工具函数
package utils

import (
	"github.com/google/uuid"
)

// GenerateUUID 生成 UUID
func GenerateUUID() string {
	return uuid.New().String()
}

// GetPtr 获取值的指针
func GetPtr[T any](v T) *T {
	return &v
}

// DerefPtr 获取指针的值
func DerefPtr[T any](p *T, defaultValue T) T {
	if p == nil {
		return defaultValue
	}
	return *p
}
