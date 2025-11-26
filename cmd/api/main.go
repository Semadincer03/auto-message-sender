package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"github.com/Semadincer03/auto-message-sender/config"
	_ "github.com/Semadincer03/auto-message-sender/docs"
	"github.com/Semadincer03/auto-message-sender/internal/api"
	"github.com/Semadincer03/auto-message-sender/internal/repository"
	"github.com/Semadincer03/auto-message-sender/internal/scheduler"
	"github.com/Semadincer03/auto-message-sender/internal/service"
)

// @title Auto Message Sender API
// @version 1.0
// @host localhost:8080
// @BasePath /api/v1
func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	cfg := config.Load()

	db, err := config.InitDB(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	redisClient := config.InitRedis(cfg)
	if redisClient != nil {
		defer redisClient.Close()
	}

	messageRepo := repository.NewMessageRepository(db)
	messageService := service.NewMessageService(messageRepo, redisClient, cfg)
	msgScheduler := scheduler.NewScheduler(messageService, 2*time.Minute, 2)
	handler := api.NewHandler(messageService, msgScheduler)
	router := setupRouter(handler)

	msgScheduler.Start()

	srv := &http.Server{
		Addr:    ":" + cfg.ServerPort,
		Handler: router,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	log.Printf("Server started on port %s", cfg.ServerPort)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	msgScheduler.Stop()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}

func setupRouter(handler *api.Handler) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	router := gin.Default()

	// Swagger documentation
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// API routes
	v1 := router.Group("/api/v1")
	{
		v1.POST("/scheduler/start", handler.StartScheduler)
		v1.POST("/scheduler/stop", handler.StopScheduler)
		v1.GET("/scheduler/status", handler.GetSchedulerStatus)
		v1.GET("/messages/sent", handler.GetSentMessages)
	}

	return router
}
