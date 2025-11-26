package api

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/Semadincer03/auto-message-sender/internal/models"
	"github.com/Semadincer03/auto-message-sender/internal/scheduler"
	"github.com/Semadincer03/auto-message-sender/internal/service"
)

type Handler struct {
	messageService service.MessageService
	scheduler      *scheduler.Scheduler
}

func NewHandler(messageService service.MessageService, scheduler *scheduler.Scheduler) *Handler {
	return &Handler{
		messageService: messageService,
		scheduler:      scheduler,
	}
}

// StartScheduler godoc
// @Summary Start the message scheduler
// @Description Starts the automatic message sending scheduler
// @Tags Scheduler
// @Accept json
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Router /scheduler/start [post]
func (h *Handler) StartScheduler(c *gin.Context) {
	if h.scheduler.IsRunning() {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Scheduler is already running",
			"success": false,
		})
		return
	}

	h.scheduler.Start()
	c.JSON(http.StatusOK, gin.H{
		"message": "Scheduler started successfully",
		"success": true,
	})
}

// StopScheduler godoc
// @Summary Stop the message scheduler
// @Description Stops the automatic message sending scheduler
// @Tags Scheduler
// @Accept json
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Router /scheduler/stop [post]
func (h *Handler) StopScheduler(c *gin.Context) {
	if !h.scheduler.IsRunning() {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Scheduler is not running",
			"success": false,
		})
		return
	}

	h.scheduler.Stop()
	c.JSON(http.StatusOK, gin.H{
		"message": "Scheduler stopped successfully",
		"success": true,
	})
}

// GetSchedulerStatus godoc
// @Summary Get scheduler status
// @Description Get the current status of the message scheduler
// @Tags Scheduler
// @Accept json
// @Produce json
// @Success 200 {object} models.SchedulerStatusResponse
// @Router /scheduler/status [get]
func (h *Handler) GetSchedulerStatus(c *gin.Context) {
	isRunning, lastRun, messagesSent, nextRunIn := h.scheduler.GetStatus()

	response := models.SchedulerStatusResponse{
		IsRunning:    isRunning,
		MessagesSent: messagesSent,
	}

	if !lastRun.IsZero() {
		response.LastRunTime = lastRun
	}

	if nextRunIn > 0 {
		response.NextRunIn = nextRunIn.String()
	}

	c.JSON(http.StatusOK, response)
}

// GetSentMessages godoc
// @Summary Get list of sent messages
// @Description Retrieves a paginated list of all sent messages
// @Tags Messages
// @Accept json
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Number of items per page" default(10)
// @Success 200 {object} models.SentMessagesResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /messages/sent [get]
func (h *Handler) GetSentMessages(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	messages, total, err := h.messageService.GetSentMessages(page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve sent messages",
		})
		return
	}

	c.JSON(http.StatusOK, models.SentMessagesResponse{
		Messages: messages,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	})
}
