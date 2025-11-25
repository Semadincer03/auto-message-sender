package models

import (
	"time"

	"gorm.io/gorm"
)

type Message struct {
	ID          uint           `gorm:"primarykey" json:"id"`
	PhoneNumber string         `gorm:"not null;type:varchar(20)" json:"phone_number"`
	Content     string         `gorm:"not null;type:varchar(1000)" json:"content"`
	IsSent      bool           `gorm:"default:false;index" json:"is_sent"`
	SentAt      *time.Time     `json:"sent_at,omitempty"`
	MessageID   string         `gorm:"type:varchar(100)" json:"message_id,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

type SendMessageRequest struct {
	PhoneNumber string `json:"phone_number" binding:"required"`
	Content     string `json:"content" binding:"required"`
}

type MessageResponse struct {
	MessageID string    `json:"message_id"`
	Status    string    `json:"status"`
	SentAt    time.Time `json:"sent_at"`
}

type SchedulerStatusResponse struct {
	IsRunning     bool      `json:"is_running"`
	LastRunTime   time.Time `json:"last_run_time,omitempty"`
	MessagesSent  int       `json:"messages_sent"`
	NextRunIn     string    `json:"next_run_in,omitempty"`
}

type SentMessagesResponse struct {
	Messages []Message `json:"messages"`
	Total    int64     `json:"total"`
	Page     int       `json:"page"`
	PageSize int       `json:"page_size"`
}