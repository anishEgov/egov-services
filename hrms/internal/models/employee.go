package models

// Employee represents an employee in the HRMS system
type Employee struct {
	ID                   int64                   `json:"id,omitempty" gorm:"column:id;primaryKey;autoIncrement"`
	UUID                 string                  `json:"uuid" gorm:"column:uuid;uniqueIndex;type:varchar(1024);not null"`
	Code                 string                  `json:"code,omitempty" gorm:"column:code;type:varchar(250);uniqueIndex:idx_employee_code_tenant"`
	TenantId             string                  `json:"tenantId" gorm:"column:tenantid;type:varchar(250);not null;uniqueIndex:idx_employee_code_tenant" validate:"required,max=250"`
	EmployeeStatus       string                  `json:"employeeStatus,omitempty" gorm:"column:employeestatus;type:varchar(250)"`
	EmployeeType         string                  `json:"employeeType" gorm:"column:employeetype;type:varchar(250)" validate:"required,max=250"`
	DateOfAppointment    *int64                  `json:"dateOfAppointment,omitempty" gorm:"column:dateofappointment"`
	IsActive             *bool                   `json:"IsActive,omitempty" gorm:"column:active"`
	ReActivateEmployee   *bool                   `json:"reActivateEmployee,omitempty" gorm:"column:reactivateemployee"`

	// Associations
	Jurisdictions        []Jurisdiction          `json:"jurisdictions,omitempty" gorm:"foreignKey:EmployeeID;references:UUID" validate:"required,min=1,max=50,dive"`
	Assignments          []Assignment            `json:"assignments,omitempty" gorm:"foreignKey:EmployeeID;references:UUID" validate:"max=50,dive"`
	ServiceHistory       []ServiceHistory        `json:"serviceHistory,omitempty" gorm:"foreignKey:EmployeeID;references:UUID" validate:"max=25,dive"`
	Education            []EducationalQualification `json:"education,omitempty" gorm:"foreignKey:EmployeeID;references:UUID" validate:"max=25,dive"`
	Tests                []DepartmentalTest      `json:"tests,omitempty" gorm:"foreignKey:EmployeeID;references:UUID" validate:"max=25,dive"`
	Documents            []EmployeeDocument      `json:"documents,omitempty" gorm:"foreignKey:EmployeeID;references:UUID" validate:"max=50,dive"`
	DeactivationDetails  []DeactivationDetails   `json:"deactivationDetails,omitempty" gorm:"foreignKey:EmployeeID;references:UUID"`
	ReactivationDetails  []ReactivationDetails   `json:"reactivationDetails,omitempty" gorm:"foreignKey:EmployeeID;references:UUID"`

	User                 User                    `json:"user" gorm:"-" validate:"required"`
	AuditDetails         AuditDetails            `json:"auditDetails,omitempty" gorm:"embedded"`
}

// TableName specifies the table name for Employee
func (Employee) TableName() string {
	return "eg_hrms_employee"
}

// Assignment represents an employee's job assignment
type Assignment struct {
	UUID               string       `json:"uuid" gorm:"column:uuid;primaryKey;type:varchar(1024)"`
	EmployeeID         string       `json:"-" gorm:"column:employeeid;type:varchar(1024);not null"`
	Position           *int64       `json:"position,omitempty" gorm:"column:position"`
	Department         string       `json:"department,omitempty" gorm:"column:department;type:varchar(250)" validate:"max=250"`
	Designation        string       `json:"designation,omitempty" gorm:"column:designation;type:varchar(250)" validate:"max=250"`
	FromDate           *int64       `json:"fromDate,omitempty" gorm:"column:fromdate"`
	ToDate             *int64       `json:"toDate,omitempty" gorm:"column:todate"`
	GovtOrderNumber    string       `json:"govtOrderNumber,omitempty" gorm:"column:govtordernumber;type:varchar(250)"`
	ReportingTo        string       `json:"reportingTo,omitempty" gorm:"column:reportingto;type:varchar(250)"`
	IsHOD              *bool        `json:"isHOD,omitempty" gorm:"column:ishod"`
	IsCurrentAssignment *bool       `json:"isCurrentAssignment,omitempty" gorm:"column:iscurrentassignment"`
	TenantId           string       `json:"tenantId" gorm:"column:tenantid;type:varchar(250);not null" validate:"required,max=250"`
	IsActive           *bool        `json:"isActive,omitempty" gorm:"column:isactive"`
	AuditDetails       AuditDetails `json:"auditDetails,omitempty" gorm:"embedded"`
}

// TableName specifies the table name for Assignment
func (Assignment) TableName() string {
	return "eg_hrms_assignment"
}

// Jurisdiction represents an employee's geographical/administrative jurisdiction
type Jurisdiction struct {
	UUID         string       `json:"uuid" gorm:"column:uuid;primaryKey;type:varchar(1024)"`
	EmployeeID   string       `json:"-" gorm:"column:employeeid;type:varchar(1024);not null"`
	Hierarchy    string       `json:"hierarchy" gorm:"column:hierarchy;type:varchar(250);not null" validate:"required,max=250"`
	BoundaryType string       `json:"boundaryType" gorm:"column:boundarytype;type:varchar(250);not null" validate:"required,max=250"`
	Boundary     string       `json:"boundary" gorm:"column:boundary;type:varchar(250);not null" validate:"required,max=250"`
	TenantId     string       `json:"tenantId" gorm:"column:tenantid;type:varchar(250);not null" validate:"required,max=250"`
	IsActive     *bool        `json:"isActive,omitempty" gorm:"column:isactive"`
	AuditDetails AuditDetails `json:"auditDetails,omitempty" gorm:"embedded"`
}

// TableName specifies the table name for Jurisdiction
func (Jurisdiction) TableName() string {
	return "eg_hrms_jurisdiction"
}

// ServiceHistory represents an employee's service history
type ServiceHistory struct {
	UUID              string       `json:"uuid" gorm:"column:uuid;primaryKey;type:varchar(1024)"`
	EmployeeID        string       `json:"-" gorm:"column:employeeid;type:varchar(1024);not null"`
	ServiceStatus     string       `json:"serviceStatus,omitempty" gorm:"column:servicestatus;type:varchar(250)"`
	ServiceFrom       *int64       `json:"serviceFrom,omitempty" gorm:"column:servicefrom"`
	ServiceTo         *int64       `json:"serviceTo,omitempty" gorm:"column:serviceto"`
	OrderNumber       string       `json:"orderNumber,omitempty" gorm:"column:ordernumber;type:varchar(250)"`
	IsCurrentPosition *bool        `json:"isCurrentPosition,omitempty" gorm:"column:iscurrentposition"`
	Location          string       `json:"location,omitempty" gorm:"column:location;type:varchar(250)"`
	TenantId          string       `json:"tenantId" gorm:"column:tenantid;type:varchar(250);not null" validate:"required,max=250"`
	AuditDetails      AuditDetails `json:"auditDetails,omitempty" gorm:"embedded"`
}

// TableName specifies the table name for ServiceHistory
func (ServiceHistory) TableName() string {
	return "eg_hrms_servicehistory"
}

// EducationalQualification represents an employee's educational qualification
type EducationalQualification struct {
	UUID          string       `json:"uuid" gorm:"column:uuid;primaryKey;type:varchar(1024)"`
	EmployeeID    string       `json:"-" gorm:"column:employeeid;type:varchar(1024);not null"`
	Qualification string       `json:"qualification,omitempty" gorm:"column:qualification;type:varchar(250)"`
	Stream        string       `json:"stream,omitempty" gorm:"column:stream;type:varchar(250)"`
	YearOfPassing *int64       `json:"yearOfPassing,omitempty" gorm:"column:yearofpassing"`
	University    string       `json:"university,omitempty" gorm:"column:university;type:varchar(250)"`
	Remarks       string       `json:"remarks,omitempty" gorm:"column:remarks;type:varchar(250)"`
	IsActive      *bool        `json:"isActive,omitempty" gorm:"column:isactive"`
	TenantId      string       `json:"tenantId" gorm:"column:tenantid;type:varchar(250);not null" validate:"required,max=250"`
	AuditDetails  AuditDetails `json:"auditDetails,omitempty" gorm:"embedded"`
}

// TableName specifies the table name for EducationalQualification
func (EducationalQualification) TableName() string {
	return "eg_hrms_educationaldetails"
}

// DepartmentalTest represents a government/departmental test passed by employee
type DepartmentalTest struct {
	UUID          string       `json:"uuid" gorm:"column:uuid;primaryKey;type:varchar(1024)"`
	EmployeeID    string       `json:"-" gorm:"column:employeeid;type:varchar(1024);not null"`
	Test          string       `json:"test,omitempty" gorm:"column:test;type:varchar(250)"`
	YearOfPassing *int64       `json:"yearOfPassing,omitempty" gorm:"column:yearofpassing"`
	Remarks       string       `json:"remarks,omitempty" gorm:"column:remarks;type:varchar(250)"`
	IsActive      *bool        `json:"isActive,omitempty" gorm:"column:isactive"`
	TenantId      string       `json:"tenantId" gorm:"column:tenantid;type:varchar(250);not null" validate:"required,max=250"`
	AuditDetails  AuditDetails `json:"auditDetails,omitempty" gorm:"embedded"`
}

// TableName specifies the table name for DepartmentalTest
func (DepartmentalTest) TableName() string {
	return "eg_hrms_departmentaltests"
}

// EmployeeDocument represents a document associated with an employee
type EmployeeDocument struct {
	UUID          string       `json:"uuid" gorm:"column:uuid;primaryKey;type:varchar(1024)"`
	EmployeeID    string       `json:"-" gorm:"column:employeeid;type:varchar(1024);not null"`
	DocumentID    string       `json:"documentId" gorm:"column:documentid;type:varchar(250);not null" validate:"required,max=250"`
	DocumentName  string       `json:"documentName,omitempty" gorm:"column:documentname;type:varchar(250)"`
	ReferenceType string       `json:"referenceType,omitempty" gorm:"column:referencetype;type:varchar(250)"`
	ReferenceID   string       `json:"referenceId" gorm:"column:referenceid;type:varchar(250);not null" validate:"required,max=250"`
	TenantId      string       `json:"tenantId" gorm:"column:tenantid;type:varchar(250);not null" validate:"required,max=250"`
	AuditDetails  AuditDetails `json:"auditDetails,omitempty" gorm:"embedded"`
}

// TableName specifies the table name for EmployeeDocument
func (EmployeeDocument) TableName() string {
	return "eg_hrms_empdocuments"
}

// DeactivationDetails represents details of employee deactivation
type DeactivationDetails struct {
	UUID                   string       `json:"uuid" gorm:"column:uuid;primaryKey;type:varchar(1024)"`
	EmployeeID             string       `json:"-" gorm:"column:employeeid;type:varchar(1024);not null"`
	ReasonForDeactivation  string       `json:"reasonForDeactivation,omitempty" gorm:"column:reasonfordeactivation;type:varchar(250)"`
	EffectiveFrom          *int64       `json:"effectiveFrom,omitempty" gorm:"column:effectivefrom"`
	OrderNo                string       `json:"orderNo,omitempty" gorm:"column:ordernumber;type:varchar(250)"`
	Remarks                string       `json:"remarks,omitempty" gorm:"column:remarks;type:varchar(250)"`
	TenantId               string       `json:"tenantId" gorm:"column:tenantid;type:varchar(250);not null" validate:"required,max=250"`
	AuditDetails           AuditDetails `json:"auditDetails,omitempty" gorm:"embedded"`
}

// TableName specifies the table name for DeactivationDetails
func (DeactivationDetails) TableName() string {
	return "eg_hrms_deactivationdetails"
}

// ReactivationDetails represents details of employee reactivation
type ReactivationDetails struct {
	UUID                    string       `json:"uuid" gorm:"column:uuid;primaryKey;type:varchar(1024)"`
	EmployeeID              string       `json:"-" gorm:"column:employeeid;type:varchar(1024);not null"`
	ReasonForReactivation   string       `json:"reasonForReactivation,omitempty" gorm:"column:reasonforreactivation;type:varchar(250)"`
	EffectiveFrom           *int64       `json:"effectiveFrom,omitempty" gorm:"column:effectivefrom"`
	OrderNo                 string       `json:"orderNo,omitempty" gorm:"column:ordernumber;type:varchar(250)"`
	Remarks                 string       `json:"remarks,omitempty" gorm:"column:remarks;type:varchar(250)"`
	TenantId                string       `json:"tenantId" gorm:"column:tenantid;type:varchar(250);not null" validate:"required,max=250"`
	AuditDetails            AuditDetails `json:"auditDetails,omitempty" gorm:"embedded"`
}

// TableName specifies the table name for ReactivationDetails
func (ReactivationDetails) TableName() string {
	return "eg_hrms_reactivationdetails"
}
