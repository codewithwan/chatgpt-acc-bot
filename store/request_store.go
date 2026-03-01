package store

import (
	"fmt"

	"chatgpt-account-bot/interfaces"
)

func (s *AccountStore) StartBatchRequest(batchID string, telegramUserID int64, telegramUsername string, requestedCount int, debug bool) error {
	record := BatchRequestRecord{
		BatchID:        batchID,
		TelegramUserID: telegramUserID,
		TelegramUser:   telegramUsername,
		RequestedCount: requestedCount,
		SuccessCount:   0,
		FailedCount:    0,
		Debug:          debug,
		Status:         "running",
	}

	if err := s.db.Create(&record).Error; err != nil {
		return fmt.Errorf("failed to create batch request: %w", err)
	}

	return nil
}

func (s *AccountStore) CompleteBatchRequest(batchID string, successCount int, failedCount int) error {
	status := "completed"
	if failedCount > 0 || successCount == 0 {
		status = "failed"
	}

	result := s.db.Model(&BatchRequestRecord{}).
		Where("batch_id = ?", batchID).
		Updates(map[string]interface{}{
			"success_count": successCount,
			"failed_count":  failedCount,
			"status":        status,
		})

	if result.Error != nil {
		return fmt.Errorf("failed to complete batch request: %w", result.Error)
	}

	return nil
}

func (s *AccountStore) GetRequestStats() (interfaces.RequestStats, error) {
	stats := interfaces.RequestStats{}

	if err := s.db.Model(&BatchRequestRecord{}).Count(&stats.TotalRequests).Error; err != nil {
		return stats, fmt.Errorf("failed counting total requests: %w", err)
	}
	if err := s.db.Model(&BatchRequestRecord{}).Where("status = ?", "completed").Count(&stats.SuccessRequests).Error; err != nil {
		return stats, fmt.Errorf("failed counting success requests: %w", err)
	}
	if err := s.db.Model(&BatchRequestRecord{}).Where("status = ?", "failed").Count(&stats.FailedRequests).Error; err != nil {
		return stats, fmt.Errorf("failed counting failed requests: %w", err)
	}
	if err := s.db.Model(&BatchRequestRecord{}).Where("status = ?", "running").Count(&stats.RunningRequests).Error; err != nil {
		return stats, fmt.Errorf("failed counting running requests: %w", err)
	}

	return stats, nil
}
