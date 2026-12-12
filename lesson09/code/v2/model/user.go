package model

import "time"

// User 对应 users 表，显式列出需要保存的字段。
type User struct {
	ID           uint   `gorm:"primaryKey"`
	Username     string `gorm:"size:32;uniqueIndex;not null"`
	PasswordHash string `gorm:"size:255;not null" json:"-"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
