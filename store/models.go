package store

import "time"

type AccountRecord struct {
	ID              uint      `gorm:"primaryKey"`
	CreatedAt       time.Time `gorm:"index"`
	UpdatedAt       time.Time
	BatchID         string `gorm:"size:64;index"`
	TelegramUserID  int64  `gorm:"index"`
	TelegramUser    string `gorm:"size:255"`
	AccountIndex    int
	Success         bool
	Email           string `gorm:"size:255"`
	Password        string `gorm:"size:255"`
	Name            string `gorm:"size:255"`
	Dob             string `gorm:"size:64"`
	ErrorMessage    string `gorm:"type:text"`
	AutomationTrace string `gorm:"type:text"`
}

type AccessUserRecord struct {
	ID             uint      `gorm:"primaryKey"`
	CreatedAt      time.Time `gorm:"index"`
	UpdatedAt      time.Time
	TelegramUserID int64  `gorm:"uniqueIndex"`
	Username       string `gorm:"size:255"`
	Role           string `gorm:"size:32"`
	AddedByUserID  int64
}

type BatchRequestRecord struct {
	ID             uint      `gorm:"primaryKey"`
	CreatedAt      time.Time `gorm:"index"`
	UpdatedAt      time.Time
	BatchID        string `gorm:"size:64;uniqueIndex"`
	TelegramUserID int64  `gorm:"index"`
	TelegramUser   string `gorm:"size:255"`
	RequestedCount int
	SuccessCount   int
	FailedCount    int
	Debug          bool
	Status         string `gorm:"size:32;index"`
}
