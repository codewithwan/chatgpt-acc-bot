package store

import (
	"errors"
	"fmt"

	"gorm.io/gorm"
)

const ownerRole = "owner"

func (s *AccountStore) IsSetupComplete() (bool, error) {
	_, exists, err := s.GetOwnerID()
	if err != nil {
		return false, err
	}
	return exists, nil
}

func (s *AccountStore) SetupOwner(userID int64, username string) (bool, error) {
	if userID == 0 {
		return false, errors.New("owner user id cannot be zero")
	}

	created := false
	err := s.db.Transaction(func(tx *gorm.DB) error {
		var ownerCount int64
		if err := tx.Model(&AccessUserRecord{}).Where("role = ?", ownerRole).Count(&ownerCount).Error; err != nil {
			return err
		}
		if ownerCount > 0 {
			return nil
		}

		record := AccessUserRecord{
			TelegramUserID: userID,
			Username:       username,
			Role:           ownerRole,
			AddedByUserID:  userID,
		}
		if err := tx.Create(&record).Error; err != nil {
			return err
		}
		created = true
		return nil
	})
	if err != nil {
		return false, fmt.Errorf("failed to setup owner: %w", err)
	}

	return created, nil
}

func (s *AccountStore) GetOwnerID() (int64, bool, error) {
	var owner AccessUserRecord
	err := s.db.Where("role = ?", ownerRole).Order("id ASC").First(&owner).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, false, nil
		}
		return 0, false, fmt.Errorf("failed to get owner: %w", err)
	}

	return owner.TelegramUserID, true, nil
}

func (s *AccountStore) IsUserAllowed(userID int64) (bool, error) {
	if userID == 0 {
		return false, nil
	}

	var count int64
	err := s.db.Model(&AccessUserRecord{}).Where("telegram_user_id = ?", userID).Count(&count).Error
	if err != nil {
		return false, fmt.Errorf("failed to check user access: %w", err)
	}

	return count > 0, nil
}

func (s *AccountStore) isOwner(userID int64) (bool, error) {
	var count int64
	err := s.db.Model(&AccessUserRecord{}).
		Where("telegram_user_id = ? AND role = ?", userID, ownerRole).
		Count(&count).Error
	if err != nil {
		return false, fmt.Errorf("failed checking owner role: %w", err)
	}
	return count > 0, nil
}
