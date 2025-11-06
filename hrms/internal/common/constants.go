package common

// Constants for HRMS service
const (
	// MDMS Module Names
	MDMSCommonMasters     = "common-masters"
	MDMSHRMasters         = "egov-hrms"
	MDMSACRolesMasters    = "ACCESSCONTROL-ROLES"
	MDMSEgovLocationMasters = "egov-location"

	// MDMS Master Names
	MDMSDepartment       = "Department"
	MDMSDesignation      = "Designation"
	MDMSEmployeeStatus   = "EmployeeStatus"
	MDMSEmployeeType     = "EmployeeType"
	MDMSServiceStatus    = "ServiceStatus"
	MDMSRoles            = "roles"
	MDMSQualification    = "Degree"
	MDMSStreams          = "Specalization"
	MDMSYear             = "Year"
	MDMSDeptTest         = "EmploymentTest"
	MDMSDeactReason      = "DeactivationReason"
	MDMSTenantBoundary   = "TenantBoundary"

	// User Search Criteria
	UserSearchUUID            = "uuid"
	UserSearchUserServiceUUIDs = "userServiceUuids"
	UserSearchRoleCodes       = "roleCodes"
	UserSearchTenantID        = "tenantId"
	UserSearchMobileNo        = "mobileNumber"
	UserSearchName            = "name"
	UserSearchUserName        = "UserName"
	UserSearchUserType        = "EMPLOYEE"
	UserSearchUserTypeCode    = "userType"

	// System User Constants
	InternalMicroServiceRoleName = "Internal Microservice Role"
	InternalMicroServiceRoleCode = "INTERNAL_MICROSERVICE_ROLE"
	InternalMicroServiceUserName = "Internal Microservice User"
	InternalMicroServiceUserUsername = "INTERNAL_USER"
	InternalMicroServiceUserMobileNo = "9999999999"
	InternalMicroServiceUserType = "SYSTEM"
	SystemGenerated = "SYSTEM_GENERATED"
)
