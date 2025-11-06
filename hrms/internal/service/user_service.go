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
		"RequestInfo":  reqInfo,
		"uuid":         criteria.UUID,
		"id":           criteria.ID,
		"userName":     criteria.UserName,
		"name":         criteria.Name,
		"mobileNumber": criteria.MobileNumber,
		"active":       criteria.Active,
		"tenantId":     criteria.TenantId,
		"roleCodes":    criteria.RoleCodes,
		"type":         criteria.Type,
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
