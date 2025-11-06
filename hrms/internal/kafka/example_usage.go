package kafka

// This file provides example usage patterns for the Kafka producer and consumer.
// These examples demonstrate production-ready integration patterns.

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"hrms/internal/config"
	"hrms/internal/models"

	"github.com/Shopify/sarama"
	log "github.com/sirupsen/logrus"
)

// ExampleProducerUsage demonstrates how to use the Kafka producer
func ExampleProducerUsage() {
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal("Failed to load config:", err)
		return
	}

	// Create producer
	producer, err := NewProducer(cfg)
	if err != nil {
		log.Fatal("Failed to create producer:", err)
		return
	}
	defer producer.Close()

	// Example 1: Publish employee update
	employeeRequest := &models.EmployeeRequest{
		RequestInfo: models.RequestInfo{
			APIId:  "egov-hrms",
			Ver:    "1.0",
			Action: "create",
		},
		Employees: []models.Employee{
			{
				UUID:     "emp-uuid-123",
				Code:     "EMP001",
				TenantId: "pb.amritsar",
			},
		},
	}

	ctx := context.Background()
	err = producer.Publish(ctx, cfg.Kafka.Topics.HRMSUpdate, employeeRequest)
	if err != nil {
		log.Error("Failed to publish employee update:", err)
		return
	}

	log.Info("Employee update published successfully")

	// Example 2: Publish email notification
	emailRequest := &models.EmailRequest{
		Email:   "employee@example.com",
		Subject: "Welcome to eGov HRMS",
		Body:    "Your account has been created successfully.",
		IsHTML:  false,
	}

	err = producer.Publish(ctx, cfg.Kafka.Topics.EmailNotification, emailRequest)
	if err != nil {
		log.Error("Failed to publish email notification:", err)
		return
	}

	log.Info("Email notification published successfully")

	// Example 3: Publish with partition key for ordering
	tenantID := "pb.amritsar"
	err = producer.PublishWithKey(ctx, cfg.Kafka.Topics.HRMSUpdate, tenantID, employeeRequest)
	if err != nil {
		log.Error("Failed to publish with key:", err)
		return
	}

	log.Info("Message published with partition key")
}

// ExampleConsumerUsage demonstrates how to use the Kafka consumer
func ExampleConsumerUsage() {
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal("Failed to load config:", err)
		return
	}

	// Create consumer
	consumer, err := NewConsumer(cfg)
	if err != nil {
		log.Fatal("Failed to create consumer:", err)
		return
	}

	// Register handlers for different topics
	consumer.RegisterHandler(cfg.Kafka.Topics.HRMSUpdate, DefaultEmployeeUpdateHandler)
	consumer.RegisterHandler(cfg.Kafka.Topics.EmailNotification, DefaultEmailNotificationHandler)

	// Setup context with cancellation
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start consumer in a goroutine
	go func() {
		if err := consumer.Start(ctx); err != nil {
			log.Fatal("Consumer error:", err)
		}
	}()

	// Setup signal handling for graceful shutdown
	sigterm := make(chan os.Signal, 1)
	signal.Notify(sigterm, syscall.SIGINT, syscall.SIGTERM)

	log.Info("Consumer started, waiting for messages...")

	// Wait for shutdown signal
	<-sigterm
	log.Info("Shutdown signal received, stopping consumer...")

	// Cancel context to stop consumer
	cancel()

	// Graceful shutdown
	if err := consumer.Stop(); err != nil {
		log.Error("Error stopping consumer:", err)
	}

	log.Info("Consumer stopped successfully")
}

// ExampleCustomHandler demonstrates creating a custom message handler
func ExampleCustomHandler(employeeService interface{}) MessageHandler {
	return func(ctx context.Context, message *sarama.ConsumerMessage) error {
		var req models.EmployeeRequest

		// Unmarshal message
		if err := json.Unmarshal(message.Value, &req); err != nil {
			log.WithError(err).Error("Failed to unmarshal employee request")
			return fmt.Errorf("unmarshal failed: %w", err)
		}

		log.WithFields(log.Fields{
			"topic":         message.Topic,
			"partition":     message.Partition,
			"offset":        message.Offset,
			"employeeCount": len(req.Employees),
		}).Info("Processing employee request")

		// Process each employee
		for i, emp := range req.Employees {
			log.WithFields(log.Fields{
				"index":    i,
				"uuid":     emp.UUID,
				"code":     emp.Code,
				"tenantId": emp.TenantId,
			}).Debug("Processing employee")

			// Your business logic here
			// For example:
			// - Validate employee data
			// - Save to database
			// - Send notifications
			// - Update search index
			// - etc.

			// Example: Simulate processing time
			time.Sleep(10 * time.Millisecond)
		}

		log.WithField("employeeCount", len(req.Employees)).Info("Employee request processed successfully")
		return nil
	}
}

// ExampleWithRetry demonstrates implementing retry logic in a handler
func ExampleWithRetry(maxRetries int) MessageHandler {
	return func(ctx context.Context, message *sarama.ConsumerMessage) error {
		var lastErr error

		for attempt := 1; attempt <= maxRetries; attempt++ {
			// Try to process the message
			err := processMessage(ctx, message)
			if err == nil {
				// Success
				log.WithFields(log.Fields{
					"topic":   message.Topic,
					"offset":  message.Offset,
					"attempt": attempt,
				}).Info("Message processed successfully")
				return nil
			}

			lastErr = err
			log.WithError(err).WithFields(log.Fields{
				"topic":      message.Topic,
				"offset":     message.Offset,
				"attempt":    attempt,
				"maxRetries": maxRetries,
			}).Warn("Failed to process message, will retry")

			// Wait before retry with exponential backoff
			if attempt < maxRetries {
				backoff := time.Duration(attempt) * 100 * time.Millisecond
				time.Sleep(backoff)
			}
		}

		// All retries failed
		log.WithError(lastErr).WithFields(log.Fields{
			"topic":      message.Topic,
			"offset":     message.Offset,
			"maxRetries": maxRetries,
		}).Error("Failed to process message after all retries")

		return fmt.Errorf("failed after %d retries: %w", maxRetries, lastErr)
	}
}

// processMessage is a helper function for the retry example
func processMessage(ctx context.Context, message *sarama.ConsumerMessage) error {
	// Simulate message processing
	// In real implementation, this would contain your business logic
	var data map[string]interface{}
	if err := json.Unmarshal(message.Value, &data); err != nil {
		return fmt.Errorf("unmarshal failed: %w", err)
	}

	// Your processing logic here
	return nil
}

// ExampleDeadLetterQueue demonstrates publishing failed messages to a DLQ
func ExampleDeadLetterQueue(producer Producer, dlqTopic string) MessageHandler {
	return func(ctx context.Context, message *sarama.ConsumerMessage) error {
		// Try to process the message
		err := processMessage(ctx, message)
		if err != nil {
			log.WithError(err).WithFields(log.Fields{
				"topic":  message.Topic,
				"offset": message.Offset,
			}).Error("Failed to process message, sending to DLQ")

			// Create DLQ message with error information
			dlqMessage := map[string]interface{}{
				"originalTopic":     message.Topic,
				"originalPartition": message.Partition,
				"originalOffset":    message.Offset,
				"originalValue":     string(message.Value),
				"error":             err.Error(),
				"timestamp":         time.Now().Unix(),
			}

			// Publish to dead letter queue
			dlqErr := producer.Publish(ctx, dlqTopic, dlqMessage)
			if dlqErr != nil {
				log.WithError(dlqErr).Error("Failed to publish to DLQ")
				// Return original error
				return fmt.Errorf("processing failed and DLQ publish failed: %w", err)
			}

			log.WithField("dlqTopic", dlqTopic).Info("Message sent to DLQ")
			// Don't return error since we handled it via DLQ
			return nil
		}

		return nil
	}
}

// ExampleBatchProcessor demonstrates batch processing of messages
func ExampleBatchProcessor(batchSize int, flushInterval time.Duration) MessageHandler {
	batch := make([]*sarama.ConsumerMessage, 0, batchSize)
	lastFlush := time.Now()
	var mu sync.Mutex

	return func(ctx context.Context, message *sarama.ConsumerMessage) error {
		mu.Lock()
		defer mu.Unlock()

		// Add message to batch
		batch = append(batch, message)

		// Check if we should flush
		shouldFlush := len(batch) >= batchSize || time.Since(lastFlush) >= flushInterval

		if shouldFlush {
			// Process the batch
			err := processBatch(ctx, batch)
			if err != nil {
				log.WithError(err).WithField("batchSize", len(batch)).Error("Failed to process batch")
				// Clear the batch anyway to avoid blocking
				batch = batch[:0]
				lastFlush = time.Now()
				return err
			}

			log.WithField("batchSize", len(batch)).Info("Batch processed successfully")

			// Clear the batch
			batch = batch[:0]
			lastFlush = time.Now()
		}

		return nil
	}
}

// processBatch is a helper function for batch processing
func processBatch(ctx context.Context, messages []*sarama.ConsumerMessage) error {
	// Process all messages in the batch
	for _, msg := range messages {
		if err := processMessage(ctx, msg); err != nil {
			return fmt.Errorf("failed to process message at offset %d: %w", msg.Offset, err)
		}
	}
	return nil
}

// ExampleFullApplication demonstrates a complete application setup
func ExampleFullApplication() {
	// Initialize logger
	log.SetFormatter(&log.JSONFormatter{})
	log.SetLevel(log.InfoLevel)

	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal("Failed to load config:", err)
	}

	// Create producer
	producer, err := NewProducer(cfg)
	if err != nil {
		log.Fatal("Failed to create producer:", err)
	}
	defer producer.Close()

	// Create consumer
	consumer, err := NewConsumer(cfg)
	if err != nil {
		log.Fatal("Failed to create consumer:", err)
	}

	// Register custom handlers
	consumer.RegisterHandler(cfg.Kafka.Topics.HRMSUpdate, ExampleWithRetry(3))
	consumer.RegisterHandler(cfg.Kafka.Topics.EmailNotification, ExampleDeadLetterQueue(producer, "dlq-emails"))

	// Setup graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start consumer
	go func() {
		if err := consumer.Start(ctx); err != nil {
			log.Fatal("Consumer error:", err)
		}
	}()

	// Setup signal handling
	sigterm := make(chan os.Signal, 1)
	signal.Notify(sigterm, syscall.SIGINT, syscall.SIGTERM)

	log.Info("Application started successfully")

	// Wait for shutdown
	<-sigterm
	log.Info("Shutdown signal received")

	// Graceful shutdown with timeout
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	// Cancel main context
	cancel()

	// Stop consumer
	done := make(chan error, 1)
	go func() {
		done <- consumer.Stop()
	}()

	select {
	case err := <-done:
		if err != nil {
			log.Error("Error during shutdown:", err)
		} else {
			log.Info("Shutdown completed successfully")
		}
	case <-shutdownCtx.Done():
		log.Warn("Shutdown timed out")
	}
}
