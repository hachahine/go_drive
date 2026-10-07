package model

import "time"

type User struct {
	Id           uint64 `gorm:"primaryKey"`
	Email        string `gorm:"unique"`
	PasswordHash string
	CreatedAt    time.Time
}
