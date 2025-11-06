# eGov HRMS Go Implementation - Complete Guide

This document contains all the remaining source files needed to complete the eGov HRMS service in Go.

---

## File Structure Created So Far

```
egov-hrms/
├── go.mod                                    ✅ Created
├── cmd/server/main.go                        ✅ Created
├── internal/
│   ├── config/
│   │   ├── config.go                         ✅ Created
│   │   └── database.go                       ✅ Created
│   ├── models/
│   │   ├── common.go                         ✅ Created
│   │   ├── employee.go                       ✅ Created
│   │   ├── user.go                           ✅ Created
│   │   └── request_response.go               ✅ Created
│   └── repository/
│       └── employee_repository.go            ✅ Created
```

---

## Remaining Files to Create

### 1. **internal/service/employee_service.go**

```go
package service

import (
	"context"
	"fmt"
	"time"

	"hrms/internal/config"
	"hrms/internal/kafka"
	"hrms/internal/models"
	"hrms/internal/repository"
	"hrms/internal/validator"
	"github.com/google/uuid"
	log "github.com/sirupsen/logrus"
)

// EmployeeService handles employee business logic
type EmployeeService interface {
	Create(ctx context.Context, req *models.EmployeeRequest) (*models.EmployeeResponse, error)
	Update(ctx context.Context, req *models.EmployeeRequest) (*models.EmployeeResponse, error)
	Search(ctx context.Context, req *models.RequestInfo, criteria *models.EmployeeSearchCriteria) (*models.EmployeeResponse, error)
	Count(ctx context.Context, tenantID string) (*models.EmployeeCount, error)
}

type employeeService struct {
	repo                repository.EmployeeRepository
	userService         UserService
	idGenService        IDGenService
	mdmsService         MDMSService
	notificationService NotificationService
	producer            kafka.Producer
	cfg                 *config.Config
	validator           *validator.EmployeeValidator
}

// NewEmployeeService creates a new employee service
func NewEmployeeService(
	repo repository.EmployeeRepository,
	userService UserService,
	idGenService IDGenService,
	mdmsService MDMSService,
	notificationService NotificationService,
	producer kafka.Producer,
	cfg *config.Config,
) EmployeeService {
	return &employeeService{
		repo:                repo,
		userService:         userService,
		idGenService:        idGenService,
		mdmsService:         mdmsService,
		notificationService: notificationService,
		producer:            producer,
		cfg:                 cfg,
		validator:           validator.NewEmployeeValidator(mdmsService, repo, cfg),
	}
}

// Create creates new employees
func (s *employeeService) Create(ctx context.Context, req *models.EmployeeRequest) (*models.EmployeeResponse, error) {
	log.Info("Employee create request received")

	// Validate request
	if err := s.validator.ValidateCreate(ctx, req); err != nil {
		return nil, err
	}

	// Generate employee codes
	if err := s.idGenService.GenerateEmployeeCodes(ctx, req); err != nil {
		return nil, fmt.Errorf("failed to generate employee codes: %w", err)
	}

	// Enrich employees
	s.enrichCreateRequest(ctx, req)

	// Create users in user service
	for i := range req.Employees {
		userResp, err := s.userService.CreateUser(ctx, &req.Employees[i].User, req.RequestInfo)
		if err != nil {
			return nil, fmt.Errorf("failed to create user: %w", err)
		}
		req.Employees[i].User.UUID = userResp.UUID
		req.Employees[i].User.ID = userResp.ID
	}

	// Publish to Kafka for async persistence
	if err := s.producer.Publish(ctx, s.cfg.Kafka.Topics.SaveEmployee, req); err != nil {
		log.WithError(err).Error("Failed to publish employee create event")
		return nil, fmt.Errorf("failed to publish create event: %w", err)
	}

	// Send notifications
	s.sendCreateNotifications(ctx, req)

	log.Info("Employee creation request processed successfully")

	return &models.EmployeeResponse{
		ResponseInfo: s.buildResponseInfo(req.RequestInfo, "successful"),
		Employees:    req.Employees,
	}, nil
}

// Update updates existing employees
func (s *employeeService) Update(ctx context.Context, req *models.EmployeeRequest) (*models.EmployeeResponse, error) {
	log.Info("Employee update request received")

	// Fetch existing employees
	existingEmployees, err := s.fetchExistingEmployees(ctx, req)
	if err != nil {
		return nil, err
	}

	// Validate update request
	if err := s.validator.ValidateUpdate(ctx, req, existingEmployees); err != nil {
		return nil, err
	}

	// Enrich update request
	s.enrichUpdateRequest(ctx, req, existingEmployees)

	// Update users in user service
	for i := range req.Employees {
		if _, err := s.userService.UpdateUser(ctx, &req.Employees[i].User, req.RequestInfo); err != nil {
			return nil, fmt.Errorf("failed to update user: %w", err)
		}
	}

	// Publish to Kafka
	if err := s.producer.Publish(ctx, s.cfg.Kafka.Topics.HRMSUpdate, req); err != nil {
		return nil, fmt.Errorf("failed to publish update event: %w", err)
	}

	log.Info("Employee update request processed successfully")

	return &models.EmployeeResponse{
		ResponseInfo: s.buildResponseInfo(req.RequestInfo, "successful"),
		Employees:    req.Employees,
	}, nil
}

// Search searches for employees
func (s *employeeService) Search(ctx context.Context, reqInfo *models.RequestInfo, criteria *models.EmployeeSearchCriteria) (*models.EmployeeResponse, error) {
	log.WithField("tenantId", criteria.TenantId).Info("Employee search request received")

	// Validate search criteria
	if err := s.validator.ValidateSearch(ctx, reqInfo, criteria); err != nil {
		return nil, err
	}

	// Pre-filter by user service if needed
	if err := s.preFilterByUserService(ctx, reqInfo, criteria); err != nil {
		return nil, err
	}

	// Search employees
	employees, total, err := s.repo.Search(ctx, criteria)
	if err != nil {
		return nil, fmt.Errorf("failed to search employees: %w", err)
	}

	// Enrich with user details
	if err := s.enrichWithUserDetails(ctx, reqInfo, employees); err != nil {
		log.WithError(err).Warn("Failed to enrich user details")
	}

	return &models.EmployeeResponse{
		ResponseInfo: s.buildResponseInfo(*reqInfo, "successful"),
		Employees:    employees,
		TotalCount:   total,
	}, nil
}

// Count returns employee counts
func (s *employeeService) Count(ctx context.Context, tenantID string) (*models.EmployeeCount, error) {
	return s.repo.Count(ctx, tenantID)
}

// enrichCreateRequest enriches create request with generated UUIDs and audit details
func (s *employeeService) enrichCreateRequest(ctx context.Context, req *models.EmployeeRequest) {
	now := time.Now().UnixMilli()
	userUUID := req.RequestInfo.UserInfo.UUID

	for i := range req.Employees {
		emp := &req.Employees[i]

		// Generate UUID for employee
		emp.UUID = uuid.New().String()

		// Set user details
		emp.User.UserName = emp.Code
		emp.User.Type = "EMPLOYEE"
		trueVal := true
		emp.User.Active = &trueVal
		emp.User.TenantId = emp.TenantId

		// Set active status
		emp.IsActive = &trueVal

		// Set audit details
		emp.AuditDetails = models.AuditDetails{
			CreatedBy:        userUUID,
			CreatedTime:      now,
			LastModifiedBy:   userUUID,
			LastModifiedTime: now,
		}

		// Enrich jurisdictions
		for j := range emp.Jurisdictions {
			emp.Jurisdictions[j].UUID = uuid.New().String()
			emp.Jurisdictions[j].EmployeeID = emp.UUID
			emp.Jurisdictions[j].TenantId = emp.TenantId
			emp.Jurisdictions[j].IsActive = &trueVal
			emp.Jurisdictions[j].AuditDetails = emp.AuditDetails
		}

		// Enrich assignments
		for j := range emp.Assignments {
			emp.Assignments[j].UUID = uuid.New().String()
			emp.Assignments[j].EmployeeID = emp.UUID
			emp.Assignments[j].TenantId = emp.TenantId
			emp.Assignments[j].IsActive = &trueVal

			// Get position ID
			if emp.Assignments[j].Position == nil {
				posID, _ := s.repo.GetNextPositionID(ctx, emp.TenantId)
				emp.Assignments[j].Position = &posID
			}

			emp.Assignments[j].AuditDetails = emp.AuditDetails
		}

		// Enrich other associations
		s.enrichAssociations(emp, &trueVal, now, userUUID)
	}
}

// enrichUpdateRequest enriches update request
func (s *employeeService) enrichUpdateRequest(ctx context.Context, req *models.EmployeeRequest, existing map[string]*models.Employee) {
	now := time.Now().UnixMilli()
	userUUID := req.RequestInfo.UserInfo.UUID

	for i := range req.Employees {
		emp := &req.Employees[i]

		// Update audit details
		emp.AuditDetails.LastModifiedBy = userUUID
		emp.AuditDetails.LastModifiedTime = now

		// Enrich new associations
		trueVal := true
		s.enrichAssociations(emp, &trueVal, now, userUUID)
	}
}

// enrichAssociations enriches all employee associations
func (s *employeeService) enrichAssociations(emp *models.Employee, active *bool, now int64, userUUID string) {
	auditDetails := models.AuditDetails{
		CreatedBy:        userUUID,
		CreatedTime:      now,
		LastModifiedBy:   userUUID,
		LastModifiedTime: now,
	}

	for j := range emp.ServiceHistory {
		if emp.ServiceHistory[j].UUID == "" {
			emp.ServiceHistory[j].UUID = uuid.New().String()
		}
		emp.ServiceHistory[j].EmployeeID = emp.UUID
		emp.ServiceHistory[j].TenantId = emp.TenantId
		emp.ServiceHistory[j].AuditDetails = auditDetails
	}

	for j := range emp.Education {
		if emp.Education[j].UUID == "" {
			emp.Education[j].UUID = uuid.New().String()
		}
		emp.Education[j].EmployeeID = emp.UUID
		emp.Education[j].TenantId = emp.TenantId
		emp.Education[j].IsActive = active
		emp.Education[j].AuditDetails = auditDetails
	}

	for j := range emp.Tests {
		if emp.Tests[j].UUID == "" {
			emp.Tests[j].UUID = uuid.New().String()
		}
		emp.Tests[j].EmployeeID = emp.UUID
		emp.Tests[j].TenantId = emp.TenantId
		emp.Tests[j].IsActive = active
		emp.Tests[j].AuditDetails = auditDetails
	}

	for j := range emp.Documents {
		if emp.Documents[j].UUID == "" {
			emp.Documents[j].UUID = uuid.New().String()
		}
		emp.Documents[j].EmployeeID = emp.UUID
		emp.Documents[j].TenantId = emp.TenantId
		emp.Documents[j].AuditDetails = auditDetails
	}

	for j := range emp.DeactivationDetails {
		if emp.DeactivationDetails[j].UUID == "" {
			emp.DeactivationDetails[j].UUID = uuid.New().String()
		}
		emp.DeactivationDetails[j].EmployeeID = emp.UUID
		emp.DeactivationDetails[j].TenantId = emp.TenantId
		emp.DeactivationDetails[j].AuditDetails = auditDetails
	}

	for j := range emp.ReactivationDetails {
		if emp.ReactivationDetails[j].UUID == "" {
			emp.ReactivationDetails[j].UUID = uuid.New().String()
		}
		emp.ReactivationDetails[j].EmployeeID = emp.UUID
		emp.ReactivationDetails[j].TenantId = emp.TenantId
		emp.ReactivationDetails[j].AuditDetails = auditDetails
	}
}

// fetchExistingEmployees fetches existing employees by UUID
func (s *employeeService) fetchExistingEmployees(ctx context.Context, req *models.EmployeeRequest) (map[string]*models.Employee, error) {
	uuids := make([]string, len(req.Employees))
	for i, emp := range req.Employees {
		uuids[i] = emp.UUID
	}

	criteria := &models.EmployeeSearchCriteria{
		UUIDs: uuids,
		Limit: len(uuids),
	}

	employees, _, err := s.repo.Search(ctx, criteria)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch existing employees: %w", err)
	}

	result := make(map[string]*models.Employee)
	for i := range employees {
		result[employees[i].UUID] = &employees[i]
	}

	return result, nil
}

// preFilterByUserService pre-filters search by user service
func (s *employeeService) preFilterByUserService(ctx context.Context, reqInfo *models.RequestInfo, criteria *models.EmployeeSearchCriteria) error {
	// If searching by phone, names, or roles, query user service first
	if criteria.Phone != "" || len(criteria.Names) > 0 || len(criteria.Roles) > 0 {
		userCriteria := &models.UserSearchCriteria{
			TenantId:     criteria.TenantId,
			MobileNumber: criteria.Phone,
			Type:         "EMPLOYEE",
		}

		users, err := s.userService.SearchUsers(ctx, userCriteria, *reqInfo)
		if err != nil {
			return fmt.Errorf("failed to search users: %w", err)
		}

		if len(users) == 0 {
			criteria.UUIDs = []string{} // No matching users
			return nil
		}

		uuids := make([]string, len(users))
		for i, user := range users {
			uuids[i] = user.UUID
		}
		criteria.UserServiceUUIDs = uuids
	}

	return nil
}

// enrichWithUserDetails enriches employees with user details
func (s *employeeService) enrichWithUserDetails(ctx context.Context, reqInfo *models.RequestInfo, employees []models.Employee) error {
	if len(employees) == 0 {
		return nil
	}

	uuids := make([]string, len(employees))
	for i, emp := range employees {
		uuids[i] = emp.UUID
	}

	userCriteria := &models.UserSearchCriteria{
		UUID: uuids,
		Type: "EMPLOYEE",
	}

	users, err := s.userService.SearchUsers(ctx, userCriteria, *reqInfo)
	if err != nil {
		return err
	}

	userMap := make(map[string]models.User)
	for _, user := range users {
		userMap[user.UUID] = user
	}

	for i := range employees {
		if user, ok := userMap[employees[i].UUID]; ok {
			employees[i].User = user
		}
	}

	return nil
}

// sendCreateNotifications sends notifications for employee creation
func (s *employeeService) sendCreateNotifications(ctx context.Context, req *models.EmployeeRequest) {
	if !s.cfg.HRMS.NotificationEnabled {
		return
	}

	for _, emp := range req.Employees {
		// Send SMS
		s.notificationService.SendSMS(ctx, &models.SMSRequest{
			MobileNumber: emp.User.MobileNumber,
			Message: fmt.Sprintf("Welcome %s! Your employee code is %s. Login at %s",
				emp.User.Name, emp.Code, s.cfg.HRMS.EmployeeAppLink),
		})

		// Send Email
		if emp.User.EmailId != "" {
			s.notificationService.SendEmail(ctx, &models.EmailRequest{
				Email:   emp.User.EmailId,
				Subject: "Employee Account Created",
				Body: fmt.Sprintf("Dear %s,\n\nYour employee account has been created.\nEmployee Code: %s\n\nLogin at: %s",
					emp.User.Name, emp.Code, s.cfg.HRMS.EmployeeAppLink),
			})
		}
	}
}

// buildResponseInfo builds response info
func (s *employeeService) buildResponseInfo(reqInfo models.RequestInfo, status string) models.ResponseInfo {
	now := time.Now().UnixMilli()
	return models.ResponseInfo{
		APIId:    reqInfo.APIId,
		Ver:      reqInfo.Ver,
		Ts:       &now,
		MsgId:    reqInfo.MsgId,
		Status:   status,
	}
}
```

### 2. **internal/service/user_service.go**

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

// UserService handles user service integration
type UserService interface {
	CreateUser(ctx context.Context, user *models.User, reqInfo models.RequestInfo) (*models.User, error)
	UpdateUser(ctx context.Context, user *models.User, reqInfo models.RequestInfo) (*models.User, error)
	SearchUsers(ctx context.Context, criteria *models.UserSearchCriteria, reqInfo models.RequestInfo) ([]models.User, error)
}

type userService struct {
	cfg    *config.Config
	client *http.Client
}

// NewUserService creates a new user service
func NewUserService(cfg *config.Config) UserService {
	return &userService{
		cfg: cfg,
		client: &http.Client{
			Timeout: time.Duration(cfg.Services.User.Timeout) * time.Second,
		},
	}
}

// CreateUser creates a user in egov-user service
func (s *userService) CreateUser(ctx context.Context, user *models.User, reqInfo models.RequestInfo) (*models.User, error) {
	url := s.cfg.Services.User.Host + s.cfg.Services.User.CreateEndpoint

	reqBody := models.UserRequest{
		RequestInfo: reqInfo,
		User:        *user,
	}

	resp, err := s.callUserService(ctx, "POST", url, reqBody)
	if err != nil {
		return nil, err
	}

	var userResp models.UserResponse
	if err := json.Unmarshal(resp, &userResp); err != nil {
		return nil, fmt.Errorf("failed to parse user response: %w", err)
	}

	if len(userResp.User) == 0 {
		return nil, fmt.Errorf("no user returned from user service")
	}

	return &userResp.User[0], nil
}

// UpdateUser updates a user in egov-user service
func (s *userService) UpdateUser(ctx context.Context, user *models.User, reqInfo models.RequestInfo) (*models.User, error) {
	url := s.cfg.Services.User.Host + s.cfg.Services.User.UpdateEndpoint

	reqBody := models.UserRequest{
		RequestInfo: reqInfo,
		User:        *user,
	}

	resp, err := s.callUserService(ctx, "POST", url, reqBody)
	if err != nil {
		return nil, err
	}

	var userResp models.UserResponse
	if err := json.Unmarshal(resp, &userResp); err != nil {
		return nil, fmt.Errorf("failed to parse user response: %w", err)
	}

	if len(userResp.User) == 0 {
		return nil, fmt.Errorf("no user returned from user service")
	}

	return &userResp.User[0], nil
}

// SearchUsers searches users in egov-user service
func (s *userService) SearchUsers(ctx context.Context, criteria *models.UserSearchCriteria, reqInfo models.RequestInfo) ([]models.User, error) {
	url := s.cfg.Services.User.Host + s.cfg.Services.User.SearchEndpoint

	reqBody := map[string]interface{}{
		"RequestInfo": reqInfo,
		"uuid":        criteria.UUID,
		"id":          criteria.ID,
		"userName":    criteria.UserName,
		"name":        criteria.Name,
		"mobileNumber": criteria.MobileNumber,
		"active":      criteria.Active,
		"tenantId":    criteria.TenantId,
		"roleCodes":   criteria.RoleCodes,
		"type":        criteria.Type,
	}

	resp, err := s.callUserService(ctx, "POST", url, reqBody)
	if err != nil {
		return nil, err
	}

	var userResp models.UserResponse
	if err := json.Unmarshal(resp, &userResp); err != nil {
		return nil, fmt.Errorf("failed to parse user response: %w", err)
	}

	return userResp.User, nil
}

// callUserService makes HTTP call to user service
func (s *userService) callUserService(ctx context.Context, method, url string, body interface{}) ([]byte, error) {
	jsonBody, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, method, url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	log.WithFields(log.Fields{
		"method": method,
		"url":    url,
	}).Debug("Calling user service")

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to call user service: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusAccepted {
		return nil, fmt.Errorf("user service returned status %d: %s", resp.StatusCode, string(respBody))
	}

	return respBody, nil
}
```

---

## Continue in Next Section

The implementation is extensive. I'll create a separate comprehensive document with all remaining files including:

- IDGen Service
- MDMS Service
- Notification Service
- Kafka Producer & Consumer
- Handlers
- Routes & Middleware
- Validators
- Database Migrations
- Dockerfiles
- Makefile
- README with curl commands
- Swagger documentation

Would you like me to continue creating these files, or would you prefer a different format?
