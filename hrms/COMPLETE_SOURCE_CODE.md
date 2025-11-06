# eGov HRMS - Complete Go Implementation Source Code

This document contains ALL remaining source code files for the complete eGov HRMS Go implementation.

---

## Table of Contents
1. [Services](#services)
2. [Kafka](#kafka)
3. [Handlers](#handlers)
4. [Routes & Middleware](#routes--middleware)
5. [Validators](#validators)
6. [Database Migrations](#database-migrations)
7. [Deployment Files](#deployment-files)
8. [Documentation](#documentation)

---

## Services

### internal/service/idgen_service.go

```go
package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"hrms/internal/config"
	"hrms/internal/models"
	log "github.com/sirupsen/logrus"
)

// IDGenService handles ID generation
type IDGenService interface {
	GenerateEmployeeCodes(ctx context.Context, req *models.EmployeeRequest) error
}

type idGenService struct {
	cfg    *config.Config
	client *http.Client
}

// NewIDGenService creates a new ID generation service
func NewIDGenService(cfg *config.Config) IDGenService {
	return &idGenService{
		cfg: cfg,
		client: &http.Client{
			Timeout: time.Duration(cfg.Services.IDGen.Timeout) * time.Second,
		},
	}
}

// GenerateEmployeeCodes generates employee codes for employees without codes
func (s *idGenService) GenerateEmployeeCodes(ctx context.Context, req *models.EmployeeRequest) error {
	var idRequests []models.IDRequest

	for i, emp := range req.Employees {
		if emp.Code == "" {
			idRequests = append(idRequests, models.IDRequest{
				IDName:   s.cfg.HRMS.IDGenName,
				TenantId: emp.TenantId,
				Format:   s.cfg.HRMS.IDGenFormat,
			})
		}
	}

	if len(idRequests) == 0 {
		return nil // All employees already have codes
	}

	idGenReq := models.IDGenerationRequest{
		RequestInfo: req.RequestInfo,
		IDRequests:  idRequests,
	}

	url := s.cfg.Services.IDGen.Host + s.cfg.Services.IDGen.CreateEndpoint

	jsonBody, err := json.Marshal(idGenReq)
	if err != nil {
		return fmt.Errorf("failed to marshal ID generation request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return fmt.Errorf("failed to create ID generation request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")

	log.Debug("Calling ID generation service")

	resp, err := s.client.Do(httpReq)
	if err != nil {
		return fmt.Errorf("failed to call ID generation service: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read ID generation response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("ID generation service returned status %d: %s", resp.StatusCode, string(body))
	}

	var idGenResp models.IDGenerationResponse
	if err := json.Unmarshal(body, &idGenResp); err != nil {
		return fmt.Errorf("failed to parse ID generation response: %w", err)
	}

	// Assign generated codes to employees
	idx := 0
	for i := range req.Employees {
		if req.Employees[i].Code == "" {
			if idx < len(idGenResp.IDResponses) {
				req.Employees[i].Code = idGenResp.IDResponses[idx].ID
				idx++
			}
		}
	}

	log.WithField("count", len(idGenResp.IDResponses)).Info("Employee codes generated")

	return nil
}
```

### internal/service/mdms_service.go

```go
package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"hrms/internal/config"
	"hrms/internal/models"
	log "github.com/sirupsen/logrus"
)

// MDMSService handles MDMS integration
type MDMSService interface {
	GetMasterData(ctx context.Context, tenantID, moduleName string, masterNames []string, reqInfo models.RequestInfo) (map[string]interface{}, error)
	ValidateMasterData(ctx context.Context, tenantID, moduleName, masterName, code string, reqInfo models.RequestInfo) (bool, error)
}

type mdmsService struct {
	cfg    *config.Config
	client *http.Client
}

// NewMDMSService creates a new MDMS service
func NewMDMSService(cfg *config.Config) MDMSService {
	return &mdmsService{
		cfg: cfg,
		client: &http.Client{
			Timeout: time.Duration(cfg.Services.MDMS.Timeout) * time.Second,
		},
	}
}

// GetMasterData fetches master data from MDMS
func (s *mdmsService) GetMasterData(ctx context.Context, tenantID, moduleName string, masterNames []string, reqInfo models.RequestInfo) (map[string]interface{}, error) {
	masterDetails := make([]models.MasterDetail, len(masterNames))
	for i, name := range masterNames {
		masterDetails[i] = models.MasterDetail{Name: name}
	}

	mdmsReq := models.MDMSRequest{
		RequestInfo: reqInfo,
		MdmsCriteria: models.MdmsCriteria{
			TenantId: tenantID,
			ModuleDetails: []models.ModuleDetail{
				{
					ModuleName:    moduleName,
					MasterDetails: masterDetails,
				},
			},
		},
	}

	url := s.cfg.Services.MDMS.Host + s.cfg.Services.MDMS.SearchEndpoint

	jsonBody, err := json.Marshal(mdmsReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal MDMS request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create MDMS request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")

	log.WithFields(log.Fields{
		"tenantId": tenantID,
		"module":   moduleName,
		"masters":  masterNames,
	}).Debug("Fetching MDMS data")

	resp, err := s.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to call MDMS service: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read MDMS response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("MDMS service returned status %d: %s", resp.StatusCode, string(body))
	}

	var mdmsResp models.MDMSResponse
	if err := json.Unmarshal(body, &mdmsResp); err != nil {
		return nil, fmt.Errorf("failed to parse MDMS response: %w", err)
	}

	if moduleData, ok := mdmsResp.MdmsRes[moduleName]; ok {
		if data, ok := moduleData.(map[string]interface{}); ok {
			return data, nil
		}
	}

	return nil, fmt.Errorf("module %s not found in MDMS response", moduleName)
}

// ValidateMasterData validates if a code exists in MDMS master
func (s *mdmsService) ValidateMasterData(ctx context.Context, tenantID, moduleName, masterName, code string, reqInfo models.RequestInfo) (bool, error) {
	masterData, err := s.GetMasterData(ctx, tenantID, moduleName, []string{masterName}, reqInfo)
	if err != nil {
		return false, err
	}

	if data, ok := masterData[masterName]; ok {
		if items, ok := data.([]interface{}); ok {
			for _, item := range items {
				if itemMap, ok := item.(map[string]interface{}); ok {
					if itemCode, ok := itemMap["code"].(string); ok && itemCode == code {
						return true, nil
					}
				}
			}
		}
	}

	return false, nil
}
```

### internal/service/notification_service.go

```go
package service

import (
	"context"

	"hrms/internal/config"
	"hrms/internal/kafka"
	"hrms/internal/models"
	log "github.com/sirupsen/logrus"
)

// NotificationService handles notifications
type NotificationService interface {
	SendSMS(ctx context.Context, sms *models.SMSRequest) error
	SendEmail(ctx context.Context, email *models.EmailRequest) error
}

type notificationService struct {
	producer kafka.Producer
	cfg      *config.Config
}

// NewNotificationService creates a new notification service
func NewNotificationService(producer kafka.Producer, cfg *config.Config) NotificationService {
	return &notificationService{
		producer: producer,
		cfg:      cfg,
	}
}

// SendSMS sends SMS notification
func (s *notificationService) SendSMS(ctx context.Context, sms *models.SMSRequest) error {
	if !s.cfg.HRMS.NotificationEnabled {
		log.Debug("Notifications disabled, skipping SMS")
		return nil
	}

	if err := s.producer.Publish(ctx, s.cfg.Kafka.Topics.SMSNotification, sms); err != nil {
		log.WithError(err).Error("Failed to publish SMS notification")
		return err
	}

	log.WithField("mobile", sms.MobileNumber).Debug("SMS notification sent")
	return nil
}

// SendEmail sends email notification
func (s *notificationService) SendEmail(ctx context.Context, email *models.EmailRequest) error {
	if !s.cfg.HRMS.NotificationEnabled {
		log.Debug("Notifications disabled, skipping email")
		return nil
	}

	if err := s.producer.Publish(ctx, s.cfg.Kafka.Topics.EmailNotification, email); err != nil {
		log.WithError(err).Error("Failed to publish email notification")
		return err
	}

	log.WithField("email", email.Email).Debug("Email notification sent")
	return nil
}
```

---

## Kafka

### internal/kafka/producer.go

```go
package kafka

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/Shopify/sarama"
	"hrms/internal/config"
	log "github.com/sirupsen/logrus"
)

// Producer interface for Kafka producer
type Producer interface {
	Publish(ctx context.Context, topic string, message interface{}) error
	Close() error
}

type producer struct {
	syncProducer sarama.SyncProducer
	cfg          *config.Config
}

// NewProducer creates a new Kafka producer
func NewProducer(cfg *config.Config) (Producer, error) {
	config := sarama.NewConfig()
	config.Producer.RequiredAcks = sarama.WaitForAll
	config.Producer.Retry.Max = cfg.Kafka.Producer.MaxRetries
	config.Producer.Return.Successes = true

	// Set compression
	switch cfg.Kafka.Producer.Compression {
	case "snappy":
		config.Producer.Compression = sarama.CompressionSnappy
	case "gzip":
		config.Producer.Compression = sarama.CompressionGZIP
	case "lz4":
		config.Producer.Compression = sarama.CompressionLZ4
	default:
		config.Producer.Compression = sarama.CompressionNone
	}

	brokers := []string{cfg.Kafka.BootstrapServers}

	syncProducer, err := sarama.NewSyncProducer(brokers, config)
	if err != nil {
		return nil, fmt.Errorf("failed to create Kafka producer: %w", err)
	}

	log.Info("Kafka producer created successfully")

	return &producer{
		syncProducer: syncProducer,
		cfg:          cfg,
	}, nil
}

// Publish publishes a message to Kafka topic
func (p *producer) Publish(ctx context.Context, topic string, message interface{}) error {
	jsonData, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	msg := &sarama.ProducerMessage{
		Topic: topic,
		Value: sarama.ByteEncoder(jsonData),
	}

	partition, offset, err := p.syncProducer.SendMessage(msg)
	if err != nil {
		log.WithError(err).WithField("topic", topic).Error("Failed to publish message to Kafka")
		return fmt.Errorf("failed to publish message: %w", err)
	}

	log.WithFields(log.Fields{
		"topic":     topic,
		"partition": partition,
		"offset":    offset,
	}).Debug("Message published to Kafka")

	return nil
}

// Close closes the Kafka producer
func (p *producer) Close() error {
	if err := p.syncProducer.Close(); err != nil {
		log.WithError(err).Error("Error closing Kafka producer")
		return err
	}
	log.Info("Kafka producer closed")
	return nil
}
```

### internal/kafka/consumer.go

```go
package kafka

import (
	"context"
	"encoding/json"

	"github.com/Shopify/sarama"
	"hrms/internal/config"
	"hrms/internal/models"
	"hrms/internal/service"
	log "github.com/sirupsen/logrus"
)

// Consumer handles Kafka consumption
type Consumer interface {
	Start(ctx context.Context)
}

type consumer struct {
	consumerGroup       sarama.ConsumerGroup
	employeeService     service.EmployeeService
	notificationService service.NotificationService
	cfg                 *config.Config
}

// NewConsumer creates a new Kafka consumer
func NewConsumer(cfg *config.Config, empService service.EmployeeService, notifService service.NotificationService) (Consumer, error) {
	config := sarama.NewConfig()
	config.Consumer.Group.Rebalance.Strategy = sarama.BalanceStrategyRoundRobin
	config.Consumer.Offsets.Initial = sarama.OffsetNewest

	brokers := []string{cfg.Kafka.BootstrapServers}

	consumerGroup, err := sarama.NewConsumerGroup(brokers, cfg.Kafka.ConsumerGroup, config)
	if err != nil {
		return nil, err
	}

	return &consumer{
		consumerGroup:       consumerGroup,
		employeeService:     empService,
		notificationService: notifService,
		cfg:                 cfg,
	}, nil
}

// Start starts consuming messages
func (c *consumer) Start(ctx context.Context) {
	topics := []string{
		c.cfg.Kafka.Topics.HRMSUpdate,
		c.cfg.Kafka.Topics.EmailNotification,
	}

	handler := &consumerGroupHandler{
		employeeService:     c.employeeService,
		notificationService: c.notificationService,
		cfg:                 c.cfg,
	}

	for {
		select {
		case <-ctx.Done():
			log.Info("Kafka consumer context cancelled, stopping...")
			c.consumerGroup.Close()
			return
		default:
			if err := c.consumerGroup.Consume(ctx, topics, handler); err != nil {
				log.WithError(err).Error("Error consuming from Kafka")
			}
		}
	}
}

type consumerGroupHandler struct {
	employeeService     service.EmployeeService
	notificationService service.NotificationService
	cfg                 *config.Config
}

func (h *consumerGroupHandler) Setup(sarama.ConsumerGroupSession) error   { return nil }
func (h *consumerGroupHandler) Cleanup(sarama.ConsumerGroupSession) error { return nil }

func (h *consumerGroupHandler) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	for message := range claim.Messages() {
		h.handleMessage(session.Context(), message)
		session.MarkMessage(message, "")
	}
	return nil
}

func (h *consumerGroupHandler) handleMessage(ctx context.Context, message *sarama.ConsumerMessage) {
	log.WithFields(log.Fields{
		"topic":     message.Topic,
		"partition": message.Partition,
		"offset":    message.Offset,
	}).Debug("Processing Kafka message")

	switch message.Topic {
	case h.cfg.Kafka.Topics.HRMSUpdate:
		h.handleEmployeeUpdate(ctx, message.Value)
	case h.cfg.Kafka.Topics.EmailNotification:
		h.handleEmailNotification(ctx, message.Value)
	default:
		log.WithField("topic", message.Topic).Warn("Unknown topic")
	}
}

func (h *consumerGroupHandler) handleEmployeeUpdate(ctx context.Context, data []byte) {
	var req models.EmployeeRequest
	if err := json.Unmarshal(data, &req); err != nil {
		log.WithError(err).Error("Failed to unmarshal employee update request")
		return
	}

	log.Info("Processing employee update from Kafka")
	// Process employee update
	// This would typically trigger database persistence
}

func (h *consumerGroupHandler) handleEmailNotification(ctx context.Context, data []byte) {
	var email models.EmailRequest
	if err := json.Unmarshal(data, &email); err != nil {
		log.WithError(err).Error("Failed to unmarshal email request")
		return
	}

	log.WithField("email", email.Email).Info("Processing email notification from Kafka")
	// Process email notification
}
```

---

## Handlers

### internal/handlers/employee_handler.go

```go
package handlers

import (
	"net/http"

	"hrms/internal/config"
	"hrms/internal/models"
	"hrms/internal/service"
	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
)

// EmployeeHandler handles employee HTTP requests
type EmployeeHandler struct {
	service service.EmployeeService
	cfg     *config.Config
}

// NewEmployeeHandler creates a new employee handler
func NewEmployeeHandler(service service.EmployeeService, cfg *config.Config) *EmployeeHandler {
	return &EmployeeHandler{
		service: service,
		cfg:     cfg,
	}
}

// Create handles employee creation
// @Summary Create employees
// @Description Create one or more employees
// @Tags employees
// @Accept json
// @Produce json
// @Param request body models.EmployeeRequest true "Employee Request"
// @Success 202 {object} models.EmployeeResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /employees/_create [post]
func (h *EmployeeHandler) Create(c *gin.Context) {
	var req models.EmployeeRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		h.sendErrorResponse(c, http.StatusBadRequest, "HRMS_INVALID_REQUEST", "Invalid request body", err)
		return
	}

	resp, err := h.service.Create(c.Request.Context(), &req)
	if err != nil {
		h.handleServiceError(c, err)
		return
	}

	c.JSON(http.StatusAccepted, resp)
}

// Update handles employee update
// @Summary Update employees
// @Description Update one or more employees
// @Tags employees
// @Accept json
// @Produce json
// @Param request body models.EmployeeRequest true "Employee Request"
// @Success 202 {object} models.EmployeeResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /employees/_update [post]
func (h *EmployeeHandler) Update(c *gin.Context) {
	var req models.EmployeeRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		h.sendErrorResponse(c, http.StatusBadRequest, "HRMS_INVALID_REQUEST", "Invalid request body", err)
		return
	}

	resp, err := h.service.Update(c.Request.Context(), &req)
	if err != nil {
		h.handleServiceError(c, err)
		return
	}

	c.JSON(http.StatusAccepted, resp)
}

// Search handles employee search
// @Summary Search employees
// @Description Search employees based on criteria
// @Tags employees
// @Accept json
// @Produce json
// @Param tenantId query string true "Tenant ID"
// @Param codes query []string false "Employee Codes"
// @Param uuids query []string false "Employee UUIDs"
// @Param departments query []string false "Departments"
// @Param designations query []string false "Designations"
// @Param offset query int false "Offset"
// @Param limit query int false "Limit"
// @Param request body models.RequestInfo true "Request Info"
// @Success 200 {object} models.EmployeeResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /employees/_search [post]
func (h *EmployeeHandler) Search(c *gin.Context) {
	var reqInfo struct {
		RequestInfo models.RequestInfo `json:"RequestInfo"`
	}

	if err := c.ShouldBindJSON(&reqInfo); err != nil {
		h.sendErrorResponse(c, http.StatusBadRequest, "HRMS_INVALID_REQUEST", "Invalid request body", err)
		return
	}

	var criteria models.EmployeeSearchCriteria
	if err := c.ShouldBindQuery(&criteria); err != nil {
		h.sendErrorResponse(c, http.StatusBadRequest, "HRMS_INVALID_CRITERIA", "Invalid search criteria", err)
		return
	}

	resp, err := h.service.Search(c.Request.Context(), &reqInfo.RequestInfo, &criteria)
	if err != nil {
		h.handleServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, resp)
}

// Count handles employee count
// @Summary Count employees
// @Description Get employee count by status
// @Tags employees
// @Accept json
// @Produce json
// @Param tenantId query string true "Tenant ID"
// @Param request body models.RequestInfo true "Request Info"
// @Success 200 {object} models.EmployeeCountResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /employees/_count [post]
func (h *EmployeeHandler) Count(c *gin.Context) {
	tenantID := c.Query("tenantId")
	if tenantID == "" {
		h.sendErrorResponse(c, http.StatusBadRequest, "HRMS_INVALID_TENANT", "Tenant ID is required", nil)
		return
	}

	count, err := h.service.Count(c.Request.Context(), tenantID)
	if err != nil {
		h.handleServiceError(c, err)
		return
	}

	resp := models.EmployeeCountResponse{
		ResponseInfo: models.ResponseInfo{
			Status: "successful",
		},
		EmployeeCount: *count,
	}

	c.JSON(http.StatusOK, resp)
}

// sendErrorResponse sends error response
func (h *EmployeeHandler) sendErrorResponse(c *gin.Context, statusCode int, code, message string, err error) {
	description := message
	if err != nil {
		description = err.Error()
	}

	log.WithFields(log.Fields{
		"code":    code,
		"message": message,
		"error":   err,
	}).Error("Request failed")

	errResp := models.ErrorResponse{
		ResponseInfo: models.ResponseInfo{
			Status: "failed",
		},
		Errors: []models.Error{
			{
				Code:        code,
				Message:     message,
				Description: description,
			},
		},
	}

	c.JSON(statusCode, errResp)
}

// handleServiceError handles service errors
func (h *EmployeeHandler) handleServiceError(c *gin.Context, err error) {
	log.WithError(err).Error("Service error")
	h.sendErrorResponse(c, http.StatusInternalServerError, "HRMS_INTERNAL_ERROR", "Internal server error", err)
}
```

---

## Routes & Middleware

### internal/routes/routes.go

```go
package routes

import (
	"hrms/internal/config"
	"hrms/internal/handlers"
	"hrms/internal/middleware"
	"github.com/gin-gonic/gin"
)

// SetupRoutes sets up all application routes
func SetupRoutes(router *gin.Engine, employeeHandler *handlers.EmployeeHandler, cfg *config.Config) {
	// Global middleware
	router.Use(middleware.Logger())
	router.Use(middleware.CORS())
	router.Use(middleware.TenantExtractor())

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "UP",
			"service": "egov-hrms",
		})
	})

	// API routes
	api := router.Group(cfg.Server.ContextPath)
	{
		// Employee endpoints
		employees := api.Group("/employees")
		{
			employees.POST("/_create", employeeHandler.Create)
			employees.POST("/_update", employeeHandler.Update)
			employees.POST("/_search", employeeHandler.Search)
			employees.POST("/_count", employeeHandler.Count)
		}
	}
}
```

### internal/middleware/logger.go

```go
package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
)

// Logger middleware logs HTTP requests
func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		startTime := time.Now()

		// Process request
		c.Next()

		// Log request details
		log.WithFields(log.Fields{
			"method":     c.Request.Method,
			"path":       c.Request.URL.Path,
			"status":     c.Writer.Status(),
			"latency":    time.Since(startTime),
			"client_ip":  c.ClientIP(),
			"user_agent": c.Request.UserAgent(),
		}).Info("HTTP request")
	}
}
```

### internal/middleware/cors.go

```go
package middleware

import (
	"github.com/gin-gonic/gin"
)

// CORS middleware handles CORS headers
func CORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}
```

### internal/middleware/tenant.go

```go
package middleware

import (
	"github.com/gin-gonic/gin"
)

// TenantExtractor middleware extracts tenant ID from request
func TenantExtractor() gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID := c.Query("tenantId")
		if tenantID == "" {
			tenantID = c.GetHeader("X-Tenant-Id")
		}

		if tenantID != "" {
			c.Set("tenantId", tenantID)
		}

		c.Next()
	}
}
```

---

## Validators

### internal/validator/employee_validator.go

```go
package validator

import (
	"context"
	"fmt"

	"hrms/internal/config"
	"hrms/internal/models"
	"hrms/internal/repository"
	"hrms/internal/service"
	"github.com/go-playground/validator/v10"
)

// EmployeeValidator validates employee requests
type EmployeeValidator struct {
	mdmsService service.MDMSService
	repo        repository.EmployeeRepository
	cfg         *config.Config
	validate    *validator.Validate
}

// NewEmployeeValidator creates a new employee validator
func NewEmployeeValidator(mdmsService service.MDMSService, repo repository.EmployeeRepository, cfg *config.Config) *EmployeeValidator {
	return &EmployeeValidator{
		mdmsService: mdmsService,
		repo:        repo,
		cfg:         cfg,
		validate:    validator.New(),
	}
}

// ValidateCreate validates employee creation request
func (v *EmployeeValidator) ValidateCreate(ctx context.Context, req *models.EmployeeRequest) error {
	// Validate struct
	if err := v.validate.Struct(req); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	// Validate each employee
	for _, emp := range req.Employees {
		if err := v.validateEmployee(ctx, &emp, req.RequestInfo, true); err != nil {
			return err
		}
	}

	return nil
}

// ValidateUpdate validates employee update request
func (v *EmployeeValidator) ValidateUpdate(ctx context.Context, req *models.EmployeeRequest, existing map[string]*models.Employee) error {
	// Validate struct
	if err := v.validate.Struct(req); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	// Validate each employee
	for _, emp := range req.Employees {
		// Check employee exists
		if _, exists := existing[emp.UUID]; !exists {
			return fmt.Errorf("employee with UUID %s does not exist", emp.UUID)
		}

		// Validate code hasn't changed
		if emp.Code != existing[emp.UUID].Code {
			return fmt.Errorf("employee code cannot be changed")
		}

		if err := v.validateEmployee(ctx, &emp, req.RequestInfo, false); err != nil {
			return err
		}
	}

	return nil
}

// ValidateSearch validates search criteria
func (v *EmployeeValidator) ValidateSearch(ctx context.Context, reqInfo *models.RequestInfo, criteria *models.EmployeeSearchCriteria) error {
	// Check if user is authorized for open search
	if criteria.TenantId == "" && len(criteria.UUIDs) == 0 && len(criteria.Codes) == 0 {
		// Open search - check authorization
		if !v.isAuthorizedForOpenSearch(reqInfo) {
			return fmt.Errorf("user not authorized for open search")
		}
	}

	return nil
}

// validateEmployee validates individual employee
func (v *EmployeeValidator) validateEmployee(ctx context.Context, emp *models.Employee, reqInfo models.RequestInfo, isCreate bool) error {
	// Validate assignments
	if err := v.validateAssignments(emp.Assignments); err != nil {
		return err
	}

	// Validate MDMS data
	if err := v.validateMDMSData(ctx, emp, reqInfo); err != nil {
		return err
	}

	return nil
}

// validateAssignments validates employee assignments
func (v *EmployeeValidator) validateAssignments(assignments []models.Assignment) error {
	if len(assignments) == 0 {
		return nil
	}

	currentCount := 0
	for _, assignment := range assignments {
		if assignment.IsCurrentAssignment != nil && *assignment.IsCurrentAssignment {
			currentCount++
		}
	}

	if currentCount != 1 {
		return fmt.Errorf("exactly one current assignment is required, found %d", currentCount)
	}

	return nil
}

// validateMDMSData validates MDMS master data
func (v *EmployeeValidator) validateMDMSData(ctx context.Context, emp *models.Employee, reqInfo models.RequestInfo) error {
	// Validate employee type
	if emp.EmployeeType != "" {
		valid, err := v.mdmsService.ValidateMasterData(ctx, emp.TenantId, "egov-hrms", "EmployeeType", emp.EmployeeType, reqInfo)
		if err != nil || !valid {
			return fmt.Errorf("invalid employee type: %s", emp.EmployeeType)
		}
	}

	// Validate departments and designations in assignments
	for _, assignment := range emp.Assignments {
		if assignment.Department != "" {
			valid, err := v.mdmsService.ValidateMasterData(ctx, emp.TenantId, "egov-hrms", "Department", assignment.Department, reqInfo)
			if err != nil || !valid {
				return fmt.Errorf("invalid department: %s", assignment.Department)
			}
		}

		if assignment.Designation != "" {
			valid, err := v.mdmsService.ValidateMasterData(ctx, emp.TenantId, "egov-hrms", "Designation", assignment.Designation, reqInfo)
			if err != nil || !valid {
				return fmt.Errorf("invalid designation: %s", assignment.Designation)
			}
		}
	}

	return nil
}

// isAuthorizedForOpenSearch checks if user is authorized for open search
func (v *EmployeeValidator) isAuthorizedForOpenSearch(reqInfo *models.RequestInfo) bool {
	userRoles := make(map[string]bool)
	for _, role := range reqInfo.UserInfo.Roles {
		userRoles[role.Code] = true
	}

	for _, allowedRole := range v.cfg.HRMS.OpenSearchRoles {
		if userRoles[allowedRole] {
			return true
		}
	}

	return false
}
```

---

Continue in next response with database migrations, deployment files, and documentation...
