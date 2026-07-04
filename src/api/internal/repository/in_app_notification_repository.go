package repository

import (
	"errors"

	"github.com/dujiao-next/internal/models"

	"gorm.io/gorm"
)

// InAppNotificationRepository stores in-app notification records.
type InAppNotificationRepository interface {
	Create(item *models.InAppNotification) error
	CreateBatch(items []models.InAppNotification) error
	CountByRecipient(recipientType string, recipientID uint, eventType string) (int64, error)
	WithTx(tx *gorm.DB) InAppNotificationRepository
}

type GormInAppNotificationRepository struct {
	BaseRepository
}

func NewInAppNotificationRepository(db *gorm.DB) *GormInAppNotificationRepository {
	return &GormInAppNotificationRepository{BaseRepository: BaseRepository{db: db}}
}

func (r *GormInAppNotificationRepository) WithTx(tx *gorm.DB) InAppNotificationRepository {
	if tx == nil {
		return r
	}
	return &GormInAppNotificationRepository{BaseRepository: BaseRepository{db: tx}}
}

func (r *GormInAppNotificationRepository) Create(item *models.InAppNotification) error {
	if item == nil {
		return errors.New("in-app notification is nil")
	}
	return r.db.Create(item).Error
}

func (r *GormInAppNotificationRepository) CreateBatch(items []models.InAppNotification) error {
	if len(items) == 0 {
		return nil
	}
	return r.db.CreateInBatches(&items, 100).Error
}

func (r *GormInAppNotificationRepository) CountByRecipient(recipientType string, recipientID uint, eventType string) (int64, error) {
	query := r.db.Model(&models.InAppNotification{}).Where("recipient_type = ?", recipientType)
	if recipientID > 0 {
		query = query.Where("recipient_id = ?", recipientID)
	}
	if eventType != "" {
		query = query.Where("event_type = ?", eventType)
	}
	var count int64
	if err := query.Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}
