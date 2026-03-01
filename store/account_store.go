package store

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"chatgpt-account-bot/interfaces"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

type AccountStore struct {
	db *gorm.DB
}

func NewAccountStore(databasePath string) (interfaces.IAccountStore, error) {
	trimmed := strings.TrimSpace(databasePath)
	if trimmed == "" {
		trimmed = "./data/accounts.db"
	}

	if !strings.HasPrefix(trimmed, "file:") {
		dir := filepath.Dir(trimmed)
		if dir != "" && dir != "." {
			if err := os.MkdirAll(dir, 0755); err != nil {
				return nil, fmt.Errorf("failed to create database directory: %w", err)
			}
		}
	}

	db, err := gorm.Open(sqlite.Open(trimmed), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := db.AutoMigrate(&AccountRecord{}, &AccessUserRecord{}, &BatchRequestRecord{}); err != nil {
		return nil, fmt.Errorf("failed to migrate database schema: %w", err)
	}

	if err := db.Exec("PRAGMA journal_mode=WAL;").Error; err != nil {
		return nil, fmt.Errorf("failed to enable WAL mode: %w", err)
	}

	return &AccountStore{db: db}, nil
}

func (s *AccountStore) SaveResult(batchID string, telegramUserID int64, telegramUsername string, accountIndex int, result interfaces.AccountResult) error {
	record := AccountRecord{
		BatchID:         batchID,
		TelegramUserID:  telegramUserID,
		TelegramUser:    telegramUsername,
		AccountIndex:    accountIndex,
		Success:         result.Success,
		Email:           result.Email,
		Password:        result.Password,
		Name:            result.Name,
		Dob:             result.Dob,
		ErrorMessage:    result.Error,
		AutomationTrace: result.Verbose,
	}

	if err := s.db.Create(&record).Error; err != nil {
		return fmt.Errorf("failed to save account result: %w", err)
	}

	return nil
}
