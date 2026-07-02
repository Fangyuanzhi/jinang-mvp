package user

import (
	"context"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/jinang/mvp-backend/internal/model"
)

// CleanupService handles account cleanup tasks.
type CleanupService struct {
	db     *gorm.DB
	logger *zap.Logger
}

// NewCleanupService creates a cleanup service.
func NewCleanupService(db *gorm.DB, logger *zap.Logger) *CleanupService {
	return &CleanupService{
		db:     db,
		logger: logger,
	}
}

// ProcessCancellations processes accounts pending cancellation (older than 7 days).
func (s *CleanupService) ProcessCancellations(ctx context.Context) error {
	cutoff := time.Now().Add(-7 * 24 * time.Hour)

	var users []model.User
	if err := s.db.WithContext(ctx).
		Where("status = ? AND cancel_requested_at < ?", 9, cutoff).
		Find(&users).Error; err != nil {
		return err
	}

	for _, user := range users {
		if err := s.deleteUserData(ctx, user.ID); err != nil {
			s.logger.Error("failed to delete user data",
				zap.Uint("user_id", user.ID),
				zap.Error(err))
			continue
		}

		s.logger.Info("user account deleted",
			zap.Uint("user_id", user.ID),
			zap.Time("cancel_requested_at", *user.CancelRequestedAt))
	}

	return nil
}

// deleteUserData permanently deletes all user data.
// Note: Aggregated reward stats are kept but anonymized.
func (s *CleanupService) deleteUserData(ctx context.Context, uid uint) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Delete contacts
		if err := tx.Where("user_id = ?", uid).Delete(&model.Contact{}).Error; err != nil {
			return err
		}

		// Delete calendar nodes (user-created only, not system)
		if err := tx.Where("user_id = ?", uid).Delete(&model.CalendarNode{}).Error; err != nil {
			return err
		}

		// Delete pouches
		if err := tx.Where("user_id = ?", uid).Delete(&model.Pouch{}).Error; err != nil {
			return err
		}

		// Delete pouch favorites
		if err := tx.Where("user_id = ?", uid).Delete(&model.PouchFavorite{}).Error; err != nil {
			return err
		}

		// Delete share logs (keep invite_reward for stats but anonymize)
		if err := tx.Where("user_id = ? AND kind != ?", uid, "invite_reward").Delete(&model.ShareLog{}).Error; err != nil {
			return err
		}
		// Anonymize invite_reward records
		if err := tx.Model(&model.ShareLog{}).
			Where("user_id = ? AND kind = ?", uid, "invite_reward").
			Updates(map[string]interface{}{
				"user_id":    0, // anonymized
				"invitee_id": 0,
			}).Error; err != nil {
			return err
		}

		// Delete user preferences
		if err := tx.Where("user_id = ?", uid).Delete(&model.UserPreferences{}).Error; err != nil {
			return err
		}

		// Delete export jobs
		if err := tx.Where("user_id = ?", uid).Delete(&model.ExportJob{}).Error; err != nil {
			return err
		}

		// Delete quota history
		if err := tx.Where("user_id = ?", uid).Delete(&model.QuotaHistory{}).Error; err != nil {
			return err
		}

		// Finally, delete the user
		if err := tx.Delete(&model.User{}, uid).Error; err != nil {
			return err
		}

		return nil
	})
}

// GetPendingCancellations returns count of accounts pending deletion.
func (s *CleanupService) GetPendingCancellations(ctx context.Context) (int64, error) {
	cutoff := time.Now().Add(-7 * 24 * time.Hour)

	var count int64
	if err := s.db.WithContext(ctx).
		Model(&model.User{}).
		Where("status = ? AND cancel_requested_at < ?", 9, cutoff).
		Count(&count).Error; err != nil {
		return 0, err
	}

	return count, nil
}
