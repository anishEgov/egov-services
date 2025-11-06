package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"hrms/internal/config"
	"hrms/internal/models"

	"github.com/Shopify/sarama"
	log "github.com/sirupsen/logrus"
)

// MessageHandler is a function type for handling Kafka messages
type MessageHandler func(ctx context.Context, message *sarama.ConsumerMessage) error

// Consumer handles Kafka consumption
type Consumer interface {
	Start(ctx context.Context) error
	Stop() error
	RegisterHandler(topic string, handler MessageHandler)
}

type consumer struct {
	consumerGroup sarama.ConsumerGroup
	handlers      map[string]MessageHandler
	cfg           *config.Config
	ready         chan bool
	wg            sync.WaitGroup
	mu            sync.RWMutex
	running       bool
}

// NewConsumer creates a new Kafka consumer with production-ready configuration
func NewConsumer(cfg *config.Config) (Consumer, error) {
	config := sarama.NewConfig()

	// Consumer configuration
	config.Consumer.Group.Rebalance.Strategy = sarama.BalanceStrategyRoundRobin
	config.Consumer.Offsets.Initial = sarama.OffsetNewest
	config.Consumer.Offsets.AutoCommit.Enable = cfg.Kafka.Consumer.AutoCommit
	config.Consumer.Offsets.AutoCommit.Interval = 1 * time.Second

	// Session and heartbeat configuration
	config.Consumer.Group.Session.Timeout = time.Duration(cfg.Kafka.Consumer.SessionTimeout) * time.Millisecond
	config.Consumer.Group.Heartbeat.Interval = 3 * time.Second
	config.Consumer.MaxProcessingTime = 60 * time.Second

	// Network timeouts
	config.Net.DialTimeout = 30 * time.Second
	config.Net.ReadTimeout = 30 * time.Second
	config.Net.WriteTimeout = 30 * time.Second

	// Retry configuration
	config.Consumer.Retry.Backoff = 2 * time.Second
	config.Metadata.Retry.Max = 3
	config.Metadata.Retry.Backoff = 250 * time.Millisecond

	// Enable error and notification channels
	config.Consumer.Return.Errors = true

	// Set client ID for tracking
	config.ClientID = "egov-hrms-consumer"
	config.Version = sarama.V2_6_0_0 // Use Kafka 2.6.0 features

	brokers := []string{cfg.Kafka.BootstrapServers}

	log.WithFields(log.Fields{
		"brokers":        brokers,
		"consumerGroup":  cfg.Kafka.ConsumerGroup,
		"autoCommit":     cfg.Kafka.Consumer.AutoCommit,
		"sessionTimeout": cfg.Kafka.Consumer.SessionTimeout,
	}).Info("Creating Kafka consumer group")

	consumerGroup, err := sarama.NewConsumerGroup(brokers, cfg.Kafka.ConsumerGroup, config)
	if err != nil {
		return nil, fmt.Errorf("failed to create Kafka consumer group: %w", err)
	}

	log.Info("Kafka consumer group created successfully")

	return &consumer{
		consumerGroup: consumerGroup,
		handlers:      make(map[string]MessageHandler),
		cfg:           cfg,
		ready:         make(chan bool),
		running:       false,
	}, nil
}

// RegisterHandler registers a message handler for a specific topic
func (c *consumer) RegisterHandler(topic string, handler MessageHandler) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.handlers[topic] = handler
	log.WithField("topic", topic).Info("Registered message handler")
}

// Start starts consuming messages from Kafka topics
func (c *consumer) Start(ctx context.Context) error {
	c.mu.Lock()
	if c.running {
		c.mu.Unlock()
		return fmt.Errorf("consumer is already running")
	}
	c.running = true
	c.mu.Unlock()

	topics := []string{
		c.cfg.Kafka.Topics.HRMSUpdate,
		c.cfg.Kafka.Topics.EmailNotification,
	}

	log.WithField("topics", topics).Info("Starting Kafka consumer")

	handler := &consumerGroupHandler{
		handlers: c.handlers,
		cfg:      c.cfg,
		ready:    c.ready,
	}

	c.wg.Add(1)
	go func() {
		defer c.wg.Done()
		for {
			// Check if context is cancelled
			if ctx.Err() != nil {
				log.Info("Context cancelled, stopping consumer")
				return
			}

			// Consume should be called inside an infinite loop
			// When a rebalance happens, the consumer session will need to be recreated
			if err := c.consumerGroup.Consume(ctx, topics, handler); err != nil {
				log.WithError(err).Error("Error consuming from Kafka, will retry")
				time.Sleep(5 * time.Second) // Wait before retrying
				continue
			}

			// Check if context was cancelled
			if ctx.Err() != nil {
				log.Info("Context cancelled during consume")
				return
			}
		}
	}()

	// Monitor errors
	c.wg.Add(1)
	go func() {
		defer c.wg.Done()
		for {
			select {
			case err, ok := <-c.consumerGroup.Errors():
				if !ok {
					log.Info("Consumer error channel closed")
					return
				}
				log.WithError(err).Error("Consumer group error")
			case <-ctx.Done():
				log.Info("Error monitor stopped")
				return
			}
		}
	}()

	// Wait for consumer to be ready
	<-c.ready
	log.Info("Kafka consumer is ready and consuming messages")

	return nil
}

// Stop stops the consumer gracefully
func (c *consumer) Stop() error {
	c.mu.Lock()
	if !c.running {
		c.mu.Unlock()
		log.Info("Consumer is not running")
		return nil
	}
	c.mu.Unlock()

	log.Info("Stopping Kafka consumer...")

	// Close consumer group with timeout
	done := make(chan error, 1)
	go func() {
		err := c.consumerGroup.Close()
		done <- err
	}()

	select {
	case err := <-done:
		if err != nil {
			log.WithError(err).Error("Error closing consumer group")
		}
	case <-time.After(30 * time.Second):
		log.Warn("Consumer group close timed out after 30 seconds")
	}

	// Wait for all goroutines to finish
	waitDone := make(chan struct{})
	go func() {
		c.wg.Wait()
		close(waitDone)
	}()

	select {
	case <-waitDone:
		log.Info("All consumer goroutines stopped")
	case <-time.After(10 * time.Second):
		log.Warn("Timeout waiting for consumer goroutines to stop")
	}

	c.mu.Lock()
	c.running = false
	c.mu.Unlock()

	log.Info("Kafka consumer stopped successfully")
	return nil
}

// consumerGroupHandler implements sarama.ConsumerGroupHandler
type consumerGroupHandler struct {
	handlers map[string]MessageHandler
	cfg      *config.Config
	ready    chan bool
}

// Setup is called at the beginning of a new session, before ConsumeClaim
func (h *consumerGroupHandler) Setup(session sarama.ConsumerGroupSession) error {
	log.WithFields(log.Fields{
		"memberID":     session.MemberID(),
		"generationID": session.GenerationID(),
		"claims":       session.Claims(),
	}).Info("Consumer group session started")

	// Mark consumer as ready
	select {
	case h.ready <- true:
	default:
	}

	return nil
}

// Cleanup is called at the end of a session, once all ConsumeClaim goroutines have exited
func (h *consumerGroupHandler) Cleanup(session sarama.ConsumerGroupSession) error {
	log.WithField("memberID", session.MemberID()).Info("Consumer group session ended")
	return nil
}

// ConsumeClaim processes messages from a topic partition
func (h *consumerGroupHandler) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	log.WithFields(log.Fields{
		"topic":     claim.Topic(),
		"partition": claim.Partition(),
		"offset":    claim.InitialOffset(),
	}).Info("Started consuming partition")

	// Process messages
	for {
		select {
		case message, ok := <-claim.Messages():
			if !ok {
				log.Info("Message channel closed")
				return nil
			}

			// Process the message
			h.handleMessage(session.Context(), message)

			// Mark message as processed
			session.MarkMessage(message, "")

		case <-session.Context().Done():
			log.Info("Session context done, stopping claim consumption")
			return nil
		}
	}
}

// handleMessage processes a single Kafka message with error handling and retry logic
func (h *consumerGroupHandler) handleMessage(ctx context.Context, message *sarama.ConsumerMessage) {
	startTime := time.Now()

	log.WithFields(log.Fields{
		"topic":     message.Topic,
		"partition": message.Partition,
		"offset":    message.Offset,
		"timestamp": message.Timestamp,
		"size":      len(message.Value),
	}).Debug("Processing Kafka message")

	// Create a timeout context for message processing
	msgCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	// Check if a handler is registered for this topic
	handler, exists := h.handlers[message.Topic]
	if !exists {
		log.WithField("topic", message.Topic).Warn("No handler registered for topic, using default handler")
		h.handleDefaultMessage(msgCtx, message)
		return
	}

	// Call the registered handler
	err := handler(msgCtx, message)

	processingTime := time.Since(startTime)

	if err != nil {
		log.WithError(err).WithFields(log.Fields{
			"topic":          message.Topic,
			"partition":      message.Partition,
			"offset":         message.Offset,
			"processingTime": processingTime,
		}).Error("Failed to process message")
		// In production, you might want to publish to a dead letter queue
	} else {
		log.WithFields(log.Fields{
			"topic":          message.Topic,
			"partition":      message.Partition,
			"offset":         message.Offset,
			"processingTime": processingTime,
		}).Debug("Message processed successfully")
	}
}

// handleDefaultMessage provides default message handling for topics without specific handlers
func (h *consumerGroupHandler) handleDefaultMessage(ctx context.Context, message *sarama.ConsumerMessage) {
	log.WithFields(log.Fields{
		"topic":     message.Topic,
		"partition": message.Partition,
		"offset":    message.Offset,
		"size":      len(message.Value),
	}).Info("Processing message with default handler")

	// For demonstration, just log the message
	log.WithField("topic", message.Topic).Info("Message received but no specific handler registered")
}

// DefaultEmployeeUpdateHandler provides a default handler for employee update messages
func DefaultEmployeeUpdateHandler(ctx context.Context, message *sarama.ConsumerMessage) error {
	var req models.EmployeeRequest

	if err := json.Unmarshal(message.Value, &req); err != nil {
		log.WithError(err).WithFields(log.Fields{
			"topic":     message.Topic,
			"partition": message.Partition,
			"offset":    message.Offset,
		}).Error("Failed to unmarshal employee update request")
		return fmt.Errorf("failed to unmarshal employee update: %w", err)
	}

	log.WithFields(log.Fields{
		"employeeCount": len(req.Employees),
		"offset":        message.Offset,
	}).Info("Processing employee update from Kafka")

	// Process employee update
	// This is where you would typically trigger database persistence or other business logic
	for _, emp := range req.Employees {
		log.WithFields(log.Fields{
			"uuid":     emp.UUID,
			"code":     emp.Code,
			"tenantId": emp.TenantId,
		}).Debug("Employee update received")
	}

	log.WithField("employeeCount", len(req.Employees)).Info("Employee update processed successfully")
	return nil
}

// DefaultEmailNotificationHandler provides a default handler for email notification messages
func DefaultEmailNotificationHandler(ctx context.Context, message *sarama.ConsumerMessage) error {
	var email models.EmailRequest

	if err := json.Unmarshal(message.Value, &email); err != nil {
		log.WithError(err).WithFields(log.Fields{
			"topic":     message.Topic,
			"partition": message.Partition,
			"offset":    message.Offset,
		}).Error("Failed to unmarshal email request")
		return fmt.Errorf("failed to unmarshal email request: %w", err)
	}

	log.WithFields(log.Fields{
		"email":   email.Email,
		"subject": email.Subject,
		"offset":  message.Offset,
	}).Info("Processing email notification from Kafka")

	// Validate email data
	if email.Email == "" {
		return fmt.Errorf("email address is required")
	}

	if email.Subject == "" {
		return fmt.Errorf("email subject is required")
	}

	// In a real implementation, you would integrate with an email service
	// For example, using SMTP or an email API service
	log.WithField("email", email.Email).Info("Email notification processed successfully")
	return nil
}
