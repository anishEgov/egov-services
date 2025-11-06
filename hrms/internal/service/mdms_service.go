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
