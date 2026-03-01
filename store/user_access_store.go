package store

import (
	"errors"
	"fmt"
	"sort"

	"chatgpt-account-bot/interfaces"

	"gorm.io/gorm/clause"
)

func (s *AccountStore) AddAllowedUsers(ownerID int64, ownerUsername string, userIDs []int64) ([]int64, []int64, error) {
	if len(userIDs) == 0 {
		return nil, nil, nil
	}

	isOwner, err := s.isOwner(ownerID)
	if err != nil {
		return nil, nil, err
	}
	if !isOwner {
		return nil, nil, errors.New("only owner can add users")
	}

	unique := dedupeUserIDs(userIDs)
	added := make([]int64, 0, len(unique))
	skipped := make([]int64, 0)

	for _, id := range unique {
		record := AccessUserRecord{
			TelegramUserID: id,
			Username:       "",
			Role:           "member",
			AddedByUserID:  ownerID,
		}

		result := s.db.Clauses(clause.OnConflict{DoNothing: true}).Create(&record)
		if result.Error != nil {
			return nil, nil, fmt.Errorf("failed to add allowed user %d: %w", id, result.Error)
		}

		if result.RowsAffected > 0 {
			added = append(added, id)
		} else {
			skipped = append(skipped, id)
		}
	}

	if ownerUsername != "" {
		_ = s.db.Model(&AccessUserRecord{}).
			Where("telegram_user_id = ?", ownerID).
			Update("username", ownerUsername).Error
	}

	return added, skipped, nil
}

func (s *AccountStore) RemoveAllowedUsers(ownerID int64, userIDs []int64) ([]int64, []int64, error) {
	if len(userIDs) == 0 {
		return nil, nil, nil
	}

	isOwner, err := s.isOwner(ownerID)
	if err != nil {
		return nil, nil, err
	}
	if !isOwner {
		return nil, nil, errors.New("only owner can remove users")
	}

	unique := dedupeUserIDs(userIDs)
	removed := make([]int64, 0, len(unique))
	skipped := make([]int64, 0)

	for _, id := range unique {
		if id == ownerID {
			skipped = append(skipped, id)
			continue
		}

		result := s.db.Where("telegram_user_id = ? AND role != ?", id, ownerRole).Delete(&AccessUserRecord{})
		if result.Error != nil {
			return nil, nil, fmt.Errorf("failed removing user %d: %w", id, result.Error)
		}

		if result.RowsAffected > 0 {
			removed = append(removed, id)
		} else {
			skipped = append(skipped, id)
		}
	}

	return removed, skipped, nil
}

func (s *AccountStore) ListAllowedUsers(ownerID int64) ([]interfaces.AccessUser, error) {
	isOwner, err := s.isOwner(ownerID)
	if err != nil {
		return nil, err
	}
	if !isOwner {
		return nil, errors.New("only owner can list users")
	}

	var records []AccessUserRecord
	if err := s.db.Order("role DESC, telegram_user_id ASC").Find(&records).Error; err != nil {
		return nil, fmt.Errorf("failed listing users: %w", err)
	}

	users := make([]interfaces.AccessUser, 0, len(records))
	for _, record := range records {
		users = append(users, interfaces.AccessUser{
			TelegramUserID: record.TelegramUserID,
			Username:       record.Username,
			Role:           record.Role,
			AddedByUserID:  record.AddedByUserID,
		})
	}

	return users, nil
}

func dedupeUserIDs(ids []int64) []int64 {
	seen := make(map[int64]struct{}, len(ids))
	result := make([]int64, 0, len(ids))
	for _, id := range ids {
		if id <= 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		result = append(result, id)
	}
	sort.Slice(result, func(i, j int) bool { return result[i] < result[j] })
	return result
}
