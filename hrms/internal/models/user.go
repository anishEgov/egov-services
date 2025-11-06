package models

// User represents a user in the system
type User struct {
	ID               int64    `json:"id,omitempty"`
	UUID             string   `json:"uuid,omitempty"`
	UserName         string   `json:"userName,omitempty"`
	Password         string   `json:"password,omitempty"`
	Salutation       string   `json:"salutation,omitempty"`
	Name             string   `json:"name" validate:"required,max=250"`
	Gender           string   `json:"gender,omitempty"`
	MobileNumber     string   `json:"mobileNumber" validate:"required,min=10,max=10"`
	EmailId          string   `json:"emailId,omitempty" validate:"omitempty,email"`
	AltContactNumber string   `json:"altContactNumber,omitempty"`
	Pan              string   `json:"pan,omitempty"`
	AadhaarNumber    string   `json:"aadhaarNumber,omitempty"`
	PermanentAddress string   `json:"permanentAddress,omitempty"`
	PermanentCity    string   `json:"permanentCity,omitempty"`
	PermanentPinCode string   `json:"permanentPinCode,omitempty"`
	CorrespondenceCity    string   `json:"correspondenceCity,omitempty"`
	CorrespondencePinCode string   `json:"correspondencePinCode,omitempty"`
	CorrespondenceAddress string   `json:"correspondenceAddress,omitempty"`
	Active           *bool    `json:"active,omitempty"`
	DOB              *int64   `json:"dob" validate:"required"`
	PWDExpiryDate    *int64   `json:"pwdExpiryDate,omitempty"`
	Locale           string   `json:"locale,omitempty"`
	Type             string   `json:"type,omitempty"`
	AccountLocked    *bool    `json:"accountLocked,omitempty"`
	Roles            []Role   `json:"roles" validate:"required,min=1,dive"`
	FatherOrHusbandName string `json:"fatherOrHusbandName,omitempty"`
	BloodGroup       string   `json:"bloodGroup,omitempty"`
	IdentificationMark string `json:"identificationMark,omitempty"`
	Signature        string   `json:"signature,omitempty"`
	Photo            string   `json:"photo,omitempty"`
	TenantId         string   `json:"tenantId,omitempty"`
}

// Role represents a user role
type Role struct {
	ID          int64  `json:"id,omitempty"`
	Name        string `json:"name,omitempty"`
	Code        string `json:"code" validate:"required"`
	Description string `json:"description,omitempty"`
	TenantId    string `json:"tenantId" validate:"required"`
}

// UserRequest represents a request to create/update users
type UserRequest struct {
	RequestInfo RequestInfo `json:"RequestInfo" validate:"required"`
	User        User        `json:"user" validate:"required"`
}

// UserResponse represents a response containing user data
type UserResponse struct {
	ResponseInfo ResponseInfo `json:"ResponseInfo"`
	User         []User       `json:"user"`
}

// UserSearchCriteria represents search criteria for users
type UserSearchCriteria struct {
	UUID         []string `json:"uuid,omitempty"`
	ID           []int64  `json:"id,omitempty"`
	UserName     string   `json:"userName,omitempty"`
	Name         string   `json:"name,omitempty"`
	MobileNumber string   `json:"mobileNumber,omitempty"`
	Active       *bool    `json:"active,omitempty"`
	TenantId     string   `json:"tenantId,omitempty"`
	RoleCodes    []string `json:"roleCodes,omitempty"`
	Type         string   `json:"type,omitempty"`
	PageSize     int      `json:"pageSize,omitempty"`
	PageNumber   int      `json:"pageNumber,omitempty"`
}
