package store

import (
	"fmt"

	"chatgpt-account-bot/interfaces"
)

func (s *AccountStore) GetInstanceStats() (interfaces.InstanceStats, error) {
	stats := interfaces.InstanceStats{}

	if err := s.db.Model(&AccountRecord{}).Count(&stats.TotalAccounts).Error; err != nil {
		return stats, fmt.Errorf("failed counting total accounts: %w", err)
	}
	if err := s.db.Model(&AccountRecord{}).Where("success = ?", true).Count(&stats.SuccessAccounts).Error; err != nil {
		return stats, fmt.Errorf("failed counting success accounts: %w", err)
	}
	stats.FailedAccounts = stats.TotalAccounts - stats.SuccessAccounts

	return stats, nil
}

func (s *AccountStore) GetUserSuccessCount(userID int64) (int64, error) {
	var count int64
	err := s.db.Model(&AccountRecord{}).Where("telegram_user_id = ? AND success = ?", userID, true).Count(&count).Error
	if err != nil {
		return 0, fmt.Errorf("failed counting user success accounts: %w", err)
	}
	return count, nil
}
