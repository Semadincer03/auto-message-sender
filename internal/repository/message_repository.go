package repository

import (
	"github.com/Semadincer03/auto-message-sender/internal/models"
	"time"
	"gorm.io/gorm"
)

type MessageRepository interface {
	GetUnsentMessages(limit int) ([]models.Message, error)
	MarkAsSent(id uint, messageID string) error
	GetSentMessages(page, pageSize int) ([]models.Message, int64, error)
	Create(message *models.Message) error
}

type messageRepository struct {
	db *gorm.DB
}

func NewMessageRepository(db *gorm.DB) MessageRepository {
	return &messageRepository{db: db}
}

func (r *messageRepository) GetUnsentMessages(limit int) ([]models.Message, error) {
	var messages []models.Message
	err := r.db.Where("is_sent = ?", false).
		Order("created_at ASC").
		Limit(limit).
		Find(&messages).Error
	return messages, err
}

func (r *messageRepository) MarkAsSent(id uint, messageID string) error {
	now := time.Now()
	return r.db.Model(&models.Message{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"is_sent":    true,
			"sent_at":    now,
			"message_id": messageID,
		}).Error
}

func (r *messageRepository) GetSentMessages(page, pageSize int) ([]models.Message, int64, error) {
	var messages []models.Message
	var total int64

	offset := (page - 1) * pageSize

	if err := r.db.Model(&models.Message{}).Where("is_sent = ?", true).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := r.db.Where("is_sent = ?", true).
		Order("sent_at DESC").
		Offset(offset).
		Limit(pageSize).
		Find(&messages).Error

	return messages, total, err
}

func (r *messageRepository) Create(message *models.Message) error {
	return r.db.Create(message).Error
}