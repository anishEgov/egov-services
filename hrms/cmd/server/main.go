package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"hrms/internal/config"
	"hrms/internal/handlers"
	"hrms/internal/kafka"
	"hrms/internal/repository"
	"hrms/internal/routes"
	"hrms/internal/service"

	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "hrms/docs" // Import swagger docs
)

// @title eGov HRMS API
// @version 1.0
// @description Human Resource Management System API for eGov DIGIT Platform
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.egovernments.org/support
// @contact.email contact@egovernments.org

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8080
// @BasePath /egov-hrms
// @schemes http https

func main() {
	// Initialize logger
	initLogger()

	log.Info("Starting eGov HRMS Service...")

	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize database
	db, err := config.InitDB(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	log.Info("Database connection established")

	// Initialize Kafka producer
	producer, err := kafka.NewProducer(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize Kafka producer: %v", err)
	}
	defer producer.Close()
	log.Info("Kafka producer initialized")

	// Initialize repositories
	employeeRepo := repository.NewEmployeeRepository(db, cfg)

	// Initialize services
	idGenService := service.NewIDGenService(cfg)
	mdmsService := service.NewMDMSService(cfg)
	userService := service.NewUserService(cfg)
	notificationService := service.NewNotificationService(producer, cfg)
	employeeService := service.NewEmployeeService(
		employeeRepo,
		userService,
		idGenService,
		mdmsService,
		notificationService,
		producer,
		cfg,
	)

	// Initialize handlers
	employeeHandler := handlers.NewEmployeeHandler(employeeService, cfg)

	// Initialize Kafka consumers
	consumer, err := kafka.NewConsumer(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize Kafka consumer: %v", err)
	}

	// Start Kafka consumers in background
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go consumer.Start(ctx)
	log.Info("Kafka consumers started")

	// Setup Gin router
	if cfg.Server.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	router.Use(gin.Recovery())

	// Setup routes
	routes.SetupRoutes(router, employeeHandler, cfg)

	// Swagger documentation
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Create HTTP server
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  time.Duration(cfg.Server.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(cfg.Server.WriteTimeout) * time.Second,
		IdleTimeout:  time.Duration(cfg.Server.IdleTimeout) * time.Second,
	}

	// Start server in goroutine
	go func() {
		log.Infof("Server starting on port %d", cfg.Server.Port)
		log.Infof("Swagger documentation available at http://localhost:%d/swagger/index.html", cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal for graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("Shutting down server...")

	// Cancel context for consumers
	cancel()

	// Graceful shutdown with timeout
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Info("Server exited")
}

func initLogger() {
	log.SetFormatter(&log.JSONFormatter{
		TimestampFormat: time.RFC3339,
		FieldMap: log.FieldMap{
			log.FieldKeyTime:  "timestamp",
			log.FieldKeyLevel: "level",
			log.FieldKeyMsg:   "message",
		},
	})
	log.SetOutput(os.Stdout)
	log.SetLevel(log.InfoLevel)

	// Check for log level in environment
	if level := os.Getenv("LOG_LEVEL"); level != "" {
		if parsedLevel, err := log.ParseLevel(level); err == nil {
			log.SetLevel(parsedLevel)
		}
	}
}
