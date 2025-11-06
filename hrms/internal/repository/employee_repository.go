package repository

import (
	"context"
	"fmt"
	"strings"

	"hrms/internal/config"
	"hrms/internal/models"

	log "github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

// EmployeeRepository handles database operations for employees
type EmployeeRepository interface {
	Create(ctx context.Context, employee *models.Employee) error
	Update(ctx context.Context, employee *models.Employee) error
	Search(ctx context.Context, criteria *models.EmployeeSearchCriteria) ([]models.Employee, int64, error)
	Count(ctx context.Context, tenantID string) (*models.EmployeeCount, error)
	GetNextPositionID(ctx context.Context, tenantID string) (int64, error)
}

type employeeRepository struct {
	db  *gorm.DB
	cfg *config.Config
}

// NewEmployeeRepository creates a new employee repository
func NewEmployeeRepository(db *gorm.DB, cfg *config.Config) EmployeeRepository {
	return &employeeRepository{
		db:  db,
		cfg: cfg,
	}
}

// Create creates a new employee and all associated records
func (r *employeeRepository) Create(ctx context.Context, employee *models.Employee) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Create employee
		if err := tx.Create(employee).Error; err != nil {
			log.WithError(err).Error("Failed to create employee")
			return fmt.Errorf("failed to create employee: %w", err)
		}

		log.WithFields(log.Fields{
			"employeeUUID": employee.UUID,
			"code":         employee.Code,
			"tenantId":     employee.TenantId,
		}).Info("Employee created successfully")

		return nil
	})
}

// Update updates an existing employee and all associated records
func (r *employeeRepository) Update(ctx context.Context, employee *models.Employee) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Update employee
		if err := tx.Model(&models.Employee{}).Where("uuid = ?", employee.UUID).Updates(employee).Error; err != nil {
			log.WithError(err).Error("Failed to update employee")
			return fmt.Errorf("failed to update employee: %w", err)
		}

		// Update associations
		if err := r.updateAssociations(tx, employee); err != nil {
			return err
		}

		log.WithFields(log.Fields{
			"employeeUUID": employee.UUID,
			"code":         employee.Code,
		}).Info("Employee updated successfully")

		return nil
	})
}

// updateAssociations updates all employee associations
func (r *employeeRepository) updateAssociations(tx *gorm.DB, employee *models.Employee) error {
	// Update assignments
	for _, assignment := range employee.Assignments {
		assignment.EmployeeID = employee.UUID
		if err := tx.Save(&assignment).Error; err != nil {
			return fmt.Errorf("failed to update assignment: %w", err)
		}
	}

	// Update jurisdictions
	for _, jurisdiction := range employee.Jurisdictions {
		jurisdiction.EmployeeID = employee.UUID
		if err := tx.Save(&jurisdiction).Error; err != nil {
			return fmt.Errorf("failed to update jurisdiction: %w", err)
		}
	}

	// Update service history
	for _, history := range employee.ServiceHistory {
		history.EmployeeID = employee.UUID
		if err := tx.Save(&history).Error; err != nil {
			return fmt.Errorf("failed to update service history: %w", err)
		}
	}

	// Update education
	for _, edu := range employee.Education {
		edu.EmployeeID = employee.UUID
		if err := tx.Save(&edu).Error; err != nil {
			return fmt.Errorf("failed to update education: %w", err)
		}
	}

	// Update tests
	for _, test := range employee.Tests {
		test.EmployeeID = employee.UUID
		if err := tx.Save(&test).Error; err != nil {
			return fmt.Errorf("failed to update test: %w", err)
		}
	}

	// Update documents
	for _, doc := range employee.Documents {
		doc.EmployeeID = employee.UUID
		if err := tx.Save(&doc).Error; err != nil {
			return fmt.Errorf("failed to update document: %w", err)
		}
	}

	// Update deactivation details
	for _, deactivation := range employee.DeactivationDetails {
		deactivation.EmployeeID = employee.UUID
		if err := tx.Save(&deactivation).Error; err != nil {
			return fmt.Errorf("failed to update deactivation details: %w", err)
		}
	}

	// Update reactivation details
	for _, reactivation := range employee.ReactivationDetails {
		reactivation.EmployeeID = employee.UUID
		if err := tx.Save(&reactivation).Error; err != nil {
			return fmt.Errorf("failed to update reactivation details: %w", err)
		}
	}

	return nil
}

// Search searches for employees based on criteria
func (r *employeeRepository) Search(ctx context.Context, criteria *models.EmployeeSearchCriteria) ([]models.Employee, int64, error) {
	var employees []models.Employee
	var totalCount int64

	query := r.db.WithContext(ctx).Model(&models.Employee{})

	// Apply filters
	query = r.applyFilters(query, criteria)

	// Get total count
	if err := query.Count(&totalCount).Error; err != nil {
		log.WithError(err).Error("Failed to count employees")
		return nil, 0, fmt.Errorf("failed to count employees: %w", err)
	}

	// Apply pagination
	if criteria.Limit > 0 {
		query = query.Limit(criteria.Limit)
	} else {
		query = query.Limit(r.cfg.HRMS.DefaultPaginationLimit)
	}
	query = query.Offset(criteria.Offset)

	// Preload associations
	query = query.Preload("Jurisdictions").
		Preload("Assignments").
		Preload("ServiceHistory").
		Preload("Education").
		Preload("Tests").
		Preload("Documents").
		Preload("DeactivationDetails").
		Preload("ReactivationDetails")

	// Execute query
	if err := query.Find(&employees).Error; err != nil {
		log.WithError(err).Error("Failed to search employees")
		return nil, 0, fmt.Errorf("failed to search employees: %w", err)
	}

	log.WithFields(log.Fields{
		"count":    len(employees),
		"total":    totalCount,
		"tenantId": criteria.TenantId,
	}).Info("Employee search completed")

	return employees, totalCount, nil
}

// applyFilters applies search filters to the query
func (r *employeeRepository) applyFilters(query *gorm.DB, criteria *models.EmployeeSearchCriteria) *gorm.DB {
	if criteria.TenantId != "" {
		query = query.Where("tenantid = ?", criteria.TenantId)
	}

	if len(criteria.UUIDs) > 0 {
		query = query.Where("uuid IN ?", criteria.UUIDs)
	}

	if len(criteria.Codes) > 0 {
		query = query.Where("code IN ?", criteria.Codes)
	}

	if len(criteria.IDs) > 0 {
		query = query.Where("id IN ?", criteria.IDs)
	}

	if len(criteria.EmployeeStatuses) > 0 {
		query = query.Where("employeestatus IN ?", criteria.EmployeeStatuses)
	}

	if len(criteria.EmployeeTypes) > 0 {
		query = query.Where("employeetype IN ?", criteria.EmployeeTypes)
	}

	if criteria.IsActive != nil {
		query = query.Where("active = ?", *criteria.IsActive)
	}

	// Filter by departments and designations through assignments
	if len(criteria.Departments) > 0 || len(criteria.Designations) > 0 || len(criteria.Positions) > 0 {
		subQuery := r.db.Model(&models.Assignment{}).Select("employeeid")

		if len(criteria.Departments) > 0 {
			subQuery = subQuery.Where("department IN ?", criteria.Departments)
		}

		if len(criteria.Designations) > 0 {
			subQuery = subQuery.Where("designation IN ?", criteria.Designations)
		}

		if len(criteria.Positions) > 0 {
			subQuery = subQuery.Where("position IN ?", criteria.Positions)
		}

		if criteria.AsOnDate != nil {
			subQuery = subQuery.Where("fromdate <= ? AND (todate IS NULL OR todate >= ?)",
				*criteria.AsOnDate, *criteria.AsOnDate)
		}

		if criteria.IncludeUnassigned != nil && !*criteria.IncludeUnassigned {
			query = query.Where("uuid IN (?)", subQuery)
		}
	}

	return query
}

// Count returns employee counts by status
func (r *employeeRepository) Count(ctx context.Context, tenantID string) (*models.EmployeeCount, error) {
	var total, active, inactive int64

	// Count total employees
	if err := r.db.WithContext(ctx).Model(&models.Employee{}).
		Where("tenantid = ?", tenantID).
		Count(&total).Error; err != nil {
		return nil, fmt.Errorf("failed to count total employees: %w", err)
	}

	// Count active employees
	trueVal := true
	if err := r.db.WithContext(ctx).Model(&models.Employee{}).
		Where("tenantid = ? AND active = ?", tenantID, trueVal).
		Count(&active).Error; err != nil {
		return nil, fmt.Errorf("failed to count active employees: %w", err)
	}

	// Count inactive employees
	falseVal := false
	if err := r.db.WithContext(ctx).Model(&models.Employee{}).
		Where("tenantid = ? AND active = ?", tenantID, falseVal).
		Count(&inactive).Error; err != nil {
		return nil, fmt.Errorf("failed to count inactive employees: %w", err)
	}

	return &models.EmployeeCount{
		TotalEmployee:    fmt.Sprintf("%d", total),
		ActiveEmployee:   fmt.Sprintf("%d", active),
		InactiveEmployee: fmt.Sprintf("%d", inactive),
	}, nil
}

// GetNextPositionID gets the next position ID from sequence
func (r *employeeRepository) GetNextPositionID(ctx context.Context, tenantID string) (int64, error) {
	var nextVal int64

	// Replace schema placeholder if multi-tenant
	schema := r.getSchema(tenantID)
	query := fmt.Sprintf("SELECT NEXTVAL('%s.EG_HRMS_POSITION')", schema)

	if err := r.db.WithContext(ctx).Raw(query).Scan(&nextVal).Error; err != nil {
		log.WithError(err).Error("Failed to get next position ID")
		return 0, fmt.Errorf("failed to get next position ID: %w", err)
	}

	return nextVal, nil
}

// getSchema returns the schema name based on tenant ID
func (r *employeeRepository) getSchema(tenantID string) string {
	if !r.cfg.MultiTenant.Enabled {
		return "public"
	}

	// Extract state code from tenant ID (e.g., "pb.amritsar" -> "pb")
	parts := strings.Split(tenantID, ".")
	if len(parts) > 0 && len(parts[0]) > 0 {
		return parts[0]
	}

	return r.cfg.MultiTenant.StateLevelTenantID
}
