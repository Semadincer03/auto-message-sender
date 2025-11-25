package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/go-redis/redis/v8"

	"github.com/Semadincer03/auto-message-sender/config"
	"github.com/Semadincer03/auto-message-sender/internal/models"
	"github.com/Semadincer03/auto-message-sender/internal/repository"
)

type MessageService interface {
	SendMessages(limit int) (int, error)
	GetSentMessages(page, pageSize int) ([]models.Message, int64, error)
}

type messageService struct {
	repo        repository.MessageRepository
	redisClient *redis.Client
	config      *config.Config
	httpClient  *http.Client
}

func NewMessageService(repo repository.MessageRepository, redisClient *redis.Client, cfg *config.Config) MessageService {
	return &messageService{
		repo:        repo,
		redisClient: redisClient,
		config:      cfg,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (s *messageService) SendMessages(limit int) (int, error) {
	messages, err := s.repo.GetUnsentMessages(limit)
	if err != nil {
		return 0, fmt.Errorf("failed to get unsent messages: %w", err)
	}

	if len(messages) == 0 {
		return 0, nil
	}

	sentCount := 0
	for _, msg := range messages {
		if err := s.sendMessage(&msg); err != nil {
			log.Printf("Failed to send message ID %d: %v", msg.ID, err)
			continue
		}
		sentCount++
	}

	return sentCount, nil
}

func (s *messageService) sendMessage(msg *models.Message) error {
	if len(msg.Content) > s.config.MaxMessageLen {
		return fmt.Errorf("message content exceeds maximum length of %d characters", s.config.MaxMessageLen)
	}

	payload := map[string]string{
		"to":      msg.PhoneNumber,
		"content": msg.Content,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	req, err := http.NewRequest("POST", s.config.WebhookURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-ins-auth-key", s.config.AuthKey)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusAccepted {
		return fmt.Errorf("webhook returned status %d: %s", resp.StatusCode, string(body))
	}

	var response struct {
		Message   string `json:"message"`
		MessageID string `json:"messageId"`
	}

	messageID := fmt.Sprintf("msg_%d_%d", msg.ID, time.Now().Unix())

	if err := json.Unmarshal(body, &response); err == nil {
		if response.MessageID != "" {
			messageID = response.MessageID
		}
	}

	if err := s.repo.MarkAsSent(msg.ID, messageID); err != nil {
		return fmt.Errorf("failed to mark message as sent: %w", err)
	}

	// Cache to Redis
	if s.redisClient != nil {
		s.cacheToRedis(messageID, time.Now())
	}

	log.Printf("Successfully sent message ID %d to %s with messageId: %s", msg.ID, msg.PhoneNumber, messageID)
	return nil
}

func (s *messageService) cacheToRedis(messageID string, sentTime time.Time) {
	ctx := context.Background()
	key := fmt.Sprintf("sent_message:%s", messageID)

	data := map[string]interface{}{
		"message_id": messageID,
		"sent_at":    sentTime.Format(time.RFC3339),
	}

	jsonData, err := json.Marshal(data)
	if err != nil {
		log.Printf("Failed to marshal Redis data: %v", err)
		return
	}

	if err := s.redisClient.Set(ctx, key, jsonData, 24*time.Hour).Err(); err != nil {
		log.Printf("Failed to cache to Redis: %v", err)
	}
}

func (s *messageService) GetSentMessages(page, pageSize int) ([]models.Message, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	return s.repo.GetSentMessages(page, pageSize)
}
