package models

// EmployeeRequest represents a request to create/update employees
type EmployeeRequest struct {
	RequestInfo RequestInfo `json:"RequestInfo" validate:"required"`
	Employees   []Employee  `json:"Employees" validate:"required,min=1,dive"`
}

// EmployeeResponse represents a response containing employee data
type EmployeeResponse struct {
	ResponseInfo ResponseInfo `json:"ResponseInfo"`
	Employees    []Employee   `json:"Employees,omitempty"`
	TotalCount   int64        `json:"TotalCount,omitempty"`
}

// EmployeeSearchCriteria represents search criteria for employees
type EmployeeSearchCriteria struct {
	TenantId          string   `json:"tenantId" form:"tenantId"`
	Codes             []string `json:"codes,omitempty" form:"codes"`
	Names             []string `json:"names,omitempty" form:"names"`
	Departments       []string `json:"departments,omitempty" form:"departments"`
	Designations      []string `json:"designations,omitempty" form:"designations"`
	Roles             []string `json:"roles,omitempty" form:"roles"`
	IDs               []int64  `json:"ids,omitempty" form:"ids"`
	EmployeeStatuses  []string `json:"employeestatuses,omitempty" form:"employeestatuses"`
	EmployeeTypes     []string `json:"employeetypes,omitempty" form:"employeetypes"`
	UUIDs             []string `json:"uuids,omitempty" form:"uuids"`
	UserServiceUUIDs  []string `json:"userServiceUuids,omitempty" form:"userServiceUuids"`
	Positions         []int64  `json:"positions,omitempty" form:"positions"`
	Phone             string   `json:"phone,omitempty" form:"phone"`
	IsActive          *bool    `json:"isActive,omitempty" form:"isActive"`
	AsOnDate          *int64   `json:"asOnDate,omitempty" form:"asOnDate"`
	IncludeUnassigned *bool    `json:"includeUnassigned,omitempty" form:"includeUnassigned"`
	Offset            int      `json:"offset,omitempty" form:"offset"`
	Limit             int      `json:"limit,omitempty" form:"limit"`
}

// EmployeeCountResponse represents employee count response
type EmployeeCountResponse struct {
	ResponseInfo ResponseInfo  `json:"ResponseInfo"`
	EmployeeCount EmployeeCount `json:"EmployeCount"`
}

// EmployeeCount represents employee count by status
type EmployeeCount struct {
	TotalEmployee    string `json:"totalEmployee"`
	ActiveEmployee   string `json:"activeEmployee"`
	InactiveEmployee string `json:"inactiveEmployee"`
}

// IDGenerationRequest represents a request to generate IDs
type IDGenerationRequest struct {
	RequestInfo RequestInfo   `json:"RequestInfo"`
	IDRequests  []IDRequest   `json:"idRequests"`
}

// IDRequest represents a single ID generation request
type IDRequest struct {
	IDName   string `json:"idName"`
	TenantId string `json:"tenantId"`
	Format   string `json:"format,omitempty"`
	Count    int    `json:"count,omitempty"`
}

// IDGenerationResponse represents ID generation response
type IDGenerationResponse struct {
	ResponseInfo ResponseInfo  `json:"ResponseInfo"`
	IDResponses  []IDResponse  `json:"idResponses"`
}

// IDResponse represents a single ID generation response
type IDResponse struct {
	ID string `json:"id"`
}

// MDMSRequest represents MDMS search request
type MDMSRequest struct {
	RequestInfo  RequestInfo   `json:"RequestInfo"`
	MdmsCriteria MdmsCriteria  `json:"MdmsCriteria"`
}

// MdmsCriteria represents MDMS search criteria
type MdmsCriteria struct {
	TenantId      string              `json:"tenantId"`
	ModuleDetails []ModuleDetail      `json:"moduleDetails"`
}

// ModuleDetail represents MDMS module details
type ModuleDetail struct {
	ModuleName   string         `json:"moduleName"`
	MasterDetails []MasterDetail `json:"masterDetails"`
}

// MasterDetail represents MDMS master details
type MasterDetail struct {
	Name   string `json:"name"`
	Filter string `json:"filter,omitempty"`
}

// MDMSResponse represents MDMS response
type MDMSResponse struct {
	ResponseInfo ResponseInfo           `json:"ResponseInfo"`
	MdmsRes      map[string]interface{} `json:"MdmsRes"`
}

// SMSRequest represents SMS notification request
type SMSRequest struct {
	MobileNumber string            `json:"mobileNumber"`
	Message      string            `json:"message"`
	Category     string            `json:"category,omitempty"`
	ExpiryTime   *int64            `json:"expiryTime,omitempty"`
	UserName     string            `json:"userName,omitempty"`
	Params       map[string]string `json:"params,omitempty"`
}

// EmailRequest represents email notification request
type EmailRequest struct {
	Email      string `json:"email"`
	Subject    string `json:"subject"`
	Body       string `json:"body"`
	IsHTML     bool   `json:"isHTML,omitempty"`
	Attachment string `json:"attachment,omitempty"`
}
