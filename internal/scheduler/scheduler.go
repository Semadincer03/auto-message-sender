package scheduler

import (
	"log"
	"sync"
	"time"

	"github.com/Semadincer03/auto-message-sender/internal/service"
)

type Scheduler struct {
	messageService   service.MessageService
	interval         time.Duration
	messagesPerBatch int
	ticker           *time.Ticker
	stopChan         chan struct{}
	isRunning        bool
	mu               sync.RWMutex
	lastRunTime      time.Time
	messagesSent     int
}

func NewScheduler(messageService service.MessageService, interval time.Duration, messagesPerBatch int) *Scheduler {
	return &Scheduler{
		messageService:   messageService,
		interval:         interval,
		messagesPerBatch: messagesPerBatch,
		stopChan:         make(chan struct{}),
		isRunning:        false,
	}
}

func (s *Scheduler) Start() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.isRunning {
		log.Println("Scheduler is already running")
		return
	}

	s.isRunning = true
	s.ticker = time.NewTicker(s.interval)

	go s.run()
	log.Printf("Scheduler started with interval: %v, messages per batch: %d", s.interval, s.messagesPerBatch)
}

func (s *Scheduler) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.isRunning {
		log.Println("Scheduler is not running")
		return
	}

	select {
	case <-s.stopChan:
		return
	default:
		close(s.stopChan)
	}

	if s.ticker != nil {
		s.ticker.Stop()
	}

	s.isRunning = false
	log.Println("Scheduler stopped")
}

func (s *Scheduler) run() {
	s.sendBatch()

	for {
		select {
		case <-s.ticker.C:
			s.sendBatch()
		case <-s.stopChan:
			return
		}
	}
}

func (s *Scheduler) sendBatch() {
	s.mu.Lock()
	s.lastRunTime = time.Now()
	s.mu.Unlock()

	log.Printf("Starting batch send at %v", s.lastRunTime.Format(time.RFC3339))

	count, err := s.messageService.SendMessages(s.messagesPerBatch)
	if err != nil {
		log.Printf("Error sending messages: %v", err)
		return
	}

	s.mu.Lock()
	s.messagesSent += count
	s.mu.Unlock()

	if count > 0 {
		log.Printf("Successfully sent %d messages", count)
	} else {
		log.Println("No unsent messages found")
	}
}

func (s *Scheduler) IsRunning() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.isRunning
}

func (s *Scheduler) GetStatus() (bool, time.Time, int, time.Duration) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var nextRunIn time.Duration
	if s.isRunning && !s.lastRunTime.IsZero() {
		elapsed := time.Since(s.lastRunTime)
		if elapsed < s.interval {
			nextRunIn = s.interval - elapsed
		}
	}

	return s.isRunning, s.lastRunTime, s.messagesSent, nextRunIn
}
