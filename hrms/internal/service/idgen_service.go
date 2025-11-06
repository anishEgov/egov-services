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

	for _, emp := range req.Employees {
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
