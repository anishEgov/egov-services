package validator

import (
	"context"
	"fmt"

	"hrms/internal/common"
	"hrms/internal/config"
	"hrms/internal/models"
	"hrms/internal/repository"
	"hrms/internal/service"

	"github.com/go-playground/validator/v10"
)

type EmployeeValidator struct {
	mdmsService service.MDMSService
	repo        repository.EmployeeRepository
	cfg         *config.Config
	validate    *validator.Validate
}

func NewEmployeeValidator(mdmsService service.MDMSService, repo repository.EmployeeRepository, cfg *config.Config) *EmployeeValidator {
	return &EmployeeValidator{
		mdmsService: mdmsService,
		repo:        repo,
		cfg:         cfg,
		validate:    validator.New(),
	}
}

func (v *EmployeeValidator) ValidateCreate(ctx context.Context, req *models.EmployeeRequest) error {
	if err := v.validate.Struct(req); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	for _, emp := range req.Employees {
		if err := v.validateEmployee(ctx, &emp, req.RequestInfo, true); err != nil {
			return err
		}
	}

	return nil
}

func (v *EmployeeValidator) ValidateUpdate(ctx context.Context, req *models.EmployeeRequest, existing map[string]*models.Employee) error {
	if err := v.validate.Struct(req); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	for _, emp := range req.Employees {
		if _, exists := existing[emp.UUID]; !exists {
			return fmt.Errorf("%s: %s", common.ErrUpdateEmployeeNotExistMsg, emp.UUID)
		}

		if emp.Code != existing[emp.UUID].Code {
			return fmt.Errorf(common.ErrUpdateEmployeeCodeChangeMsg)
		}

		if err := v.validateEmployee(ctx, &emp, req.RequestInfo, false); err != nil {
			return err
		}
	}

	return nil
}

func (v *EmployeeValidator) ValidateSearch(ctx context.Context, reqInfo *models.RequestInfo, criteria *models.EmployeeSearchCriteria) error {
	if criteria.TenantId == "" && len(criteria.UUIDs) == 0 && len(criteria.Codes) == 0 {
		if !v.isAuthorizedForOpenSearch(reqInfo) {
			return fmt.Errorf(common.ErrInvalidSearchRequestMsg)
		}
	}

	return nil
}

func (v *EmployeeValidator) validateEmployee(ctx context.Context, emp *models.Employee, reqInfo models.RequestInfo, isCreate bool) error {
	if err := v.validateAssignments(emp.Assignments); err != nil {
		return err
	}

	if err := v.validateMDMSData(ctx, emp, reqInfo); err != nil {
		return err
	}

	return nil
}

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
		return fmt.Errorf("%s: found %d", common.ErrInvalidCurrentAssignmentMsg, currentCount)
	}

	return nil
}

func (v *EmployeeValidator) validateMDMSData(ctx context.Context, emp *models.Employee, reqInfo models.RequestInfo) error {
	if emp.EmployeeType != "" {
		valid, err := v.mdmsService.ValidateMasterData(ctx, emp.TenantId, common.MDMSHRMasters, common.MDMSEmployeeType, emp.EmployeeType, reqInfo)
		if err != nil || !valid {
			return fmt.Errorf("%s: %s", common.ErrInvalidEmpTypeMsg, emp.EmployeeType)
		}
	}

	for _, assignment := range emp.Assignments {
		if assignment.Department != "" {
			valid, err := v.mdmsService.ValidateMasterData(ctx, emp.TenantId, common.MDMSHRMasters, common.MDMSDepartment, assignment.Department, reqInfo)
			if err != nil || !valid {
				return fmt.Errorf("%s: %s", common.ErrInvalidDeptMsg, assignment.Department)
			}
		}

		if assignment.Designation != "" {
			valid, err := v.mdmsService.ValidateMasterData(ctx, emp.TenantId, common.MDMSHRMasters, common.MDMSDesignation, assignment.Designation, reqInfo)
			if err != nil || !valid {
				return fmt.Errorf("%s: %s", common.ErrInvalidDesgMsg, assignment.Designation)
			}
		}
	}

	return nil
}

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
