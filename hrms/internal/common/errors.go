package common

// Error codes and messages for HRMS service
const (
	// User errors
	ErrUserExistMobileCode = "ERR_HRMS_USER_EXIST_MOB"
	ErrUserExistMobileMsg  = "User already exists for the entered mobile number. Use a different mobile number to proceed."

	ErrUserExistUsernameCode = "ERR_HRMS_USER_EXIST_USERNAME"
	ErrUserExistUsernameMsg  = "User already exists for the entered user name."

	ErrInvalidMobileCode = "ERR_HRMS_INVALID_MOB_NO"
	ErrInvalidMobileMsg  = "Invalid mobile number entered."

	ErrMissingRolesCode = "ERR_HRMS_MISSING_ROLES"
	ErrMissingRolesMsg  = "Roles are required for the employee."

	ErrInvalidRoleCode = "ERR_HRMS_INVALID_ROLE"
	ErrInvalidRoleMsg  = "Invalid role assigned to the employee."

	// Employee status and type errors
	ErrInvalidEmpStatusCode = "ERR_HRMS_INVALID_EMP_STATUS_ROLE"
	ErrInvalidEmpStatusMsg  = "Invalid employment status entered."

	ErrInvalidEmpTypeCode = "ERR_HRMS_INVALID_EMP_TYPE"
	ErrInvalidEmpTypeMsg  = "Invalid employee type entered."

	// Date validation errors
	ErrInvalidDOACode = "ERR_HRMS_INVALID_DATE_OF_APPOINTMENT"
	ErrInvalidDOAMsg  = "Invalid employee date of appointment entered by the user."

	ErrInvalidDOADOBCode = "ERR_HRMS_INVALID_DATE_OF_APPOINTMENT_DOB"
	ErrInvalidDOADOBMsg  = "Employee date of appointment can not be before date of birth."

	ErrInvalidDOBCode = "ERR_HRMS_INVALID_DOB"
	ErrInvalidDOBMsg  = "Invalid date of birth entered."

	// Assignment errors
	ErrInvalidCurrentAssignmentCode = "ERR_HRMS_INVALID_CURRENT_ASSGN"
	ErrInvalidCurrentAssignmentMsg  = "There should be exactly one current assignment for the employee."

	ErrOverlappingAssignmentCode = "ERR_HRMS_OVERLAPPING_ASSGN"
	ErrOverlappingAssignmentMsg  = "There should not be overlapping period of assignments for the employee."

	ErrOverlappingAssignmentCurrentCode = "ERR_HRMS_OVERLAPPING_ASSGN_CURRENT"
	ErrOverlappingAssignmentCurrentMsg  = "Period of assignments of employee should not be after current assignment."

	ErrInvalidDeptCode = "ERR_HRMS_INVALID_DEPT"
	ErrInvalidDeptMsg  = "Invalid department of employee entered."

	ErrInvalidDesgCode = "ERR_HRMS_INVALID_DESG"
	ErrInvalidDesgMsg  = "Invalid designation of employee."

	ErrInvalidAssignmentPeriodCode = "ERR_HRMS_INVALID_ASSIGNMENT_PERIOD"
	ErrInvalidAssignmentPeriodMsg  = "Invalid period of assignment (From date - To date)."

	ErrInvalidAssignmentCurrentToDateCode = "ERR_HRMS_INVALID_ASSIGNMENT_CURRENT_TO_DATE"
	ErrInvalidAssignmentCurrentToDateMsg  = "To Date field should be blank for current assignment of the employee."

	ErrInvalidAssignmentNonCurrentToDateCode = "ERR_HRMS_INVALID_ASSIGNMENT_NOT_CURRENT_TO_DATE"
	ErrInvalidAssignmentNonCurrentToDateMsg  = "To date field should not be blank for non current assignment of the employee."

	ErrInvalidAssignmentDatesCode = "ERR_HRMS_INVALID_ASSIGNMENT_DATES"
	ErrInvalidAssignmentDatesMsg  = "Employee period of assignment (From Date or To date) can not be before date of birth."

	ErrInvalidAssignmentDatesAppointmentCode = "ERR_HRMS_INVALID_ASSIGNMENT_DATES_APPOINTMENT"
	ErrInvalidAssignmentDatesAppointmentMsg  = "Employee period of assignment (From Date or To date) can not be before date of appointment."

	// Service history errors
	ErrInvalidServiceStatusCode = "ERR_HRMS_INVALID_SERVICE_STATUS"
	ErrInvalidServiceStatusMsg  = "Service status of employee is invalid."

	ErrInvalidServicePeriodCode = "ERR_HRMS_INVALID_SERVICE_PERIOD"
	ErrInvalidServicePeriodMsg  = "Service period (From date or To date) of employee is invalid."

	ErrInvalidServiceDatesCode = "ERR_HRMS_INVALID_SERVICE_DATES"
	ErrInvalidServiceDatesMsg  = "Employee service period (From date or To date) can not be before date of birth."

	ErrInvalidServiceCurrentToDateCode = "ERR_HRMS_INVALID_SERVICE_CURRENT_TO_DATE"
	ErrInvalidServiceCurrentToDateMsg  = "To Date of service period should be blank for currently working employees."

	ErrInvalidServiceNonCurrentToDateCode = "ERR_HRMS_INVALID_SERVICE_NOT_CURRENT_TO_DATE"
	ErrInvalidServiceNonCurrentToDateMsg  = "To Date of service period should not be blank for currently non working employees."

	ErrInvalidCurrentServiceCode = "ERR_HRMS_INVALID_SERVICE_ASSGN"
	ErrInvalidCurrentServiceMsg  = "There should be maximum one currently working service for the employee."

	ErrOverlappingServiceHistoryCurrentCode = "ERR_HRMS_OVERLAPPING_SERVICEHISTORY_CURRENT"
	ErrOverlappingServiceHistoryCurrentMsg  = "Period of service details of employee should not be after current assignment!"

	// Education errors
	ErrInvalidQualificationCode = "ERR_HRMS_INVALID_QUALIFICATION"
	ErrInvalidQualificationMsg  = "Qualification of the employee is invalid."

	ErrInvalidEducationalStreamCode = "ERR_HRMS_INVALID_EDUCATIONAL_STREAM"
	ErrInvalidEducationalStreamMsg  = "Education stream of the employee is invalid."

	ErrInvalidEducationalPassingYearCode = "ERR_HRMS_INVALID_EDUCATIONAL_PASSING_YEAR"
	ErrInvalidEducationalPassingYearMsg  = "Education year of passing of the employee can not be before date of birth."

	// Departmental test errors
	ErrInvalidDepartmentalTestCode = "ERR_HRMS_INVALID_DEPARTMENTAL_TEST"
	ErrInvalidDepartmentalTestMsg  = "Departmental evaluation test of the employee is invalid."

	ErrInvalidDepartmentalTestPassingYearCode = "ERR_HRMS_INVALID_DEPARTMENTAL_TEST_PASSING_YEAR"
	ErrInvalidDepartmentalTestPassingYearMsg  = "Departmental evaluation test passing year of the employee can not be before date of birth."

	// Deactivation errors
	ErrInvalidDeactRequestCode = "ERR_HRMS_INVALID_DEACT_REQUEST"
	ErrInvalidDeactRequestMsg  = "Employee active flag should be set as false during deactivation."

	ErrInvalidDeactReasonCode = "ERR_HRMS_INVALID_DEACT_REASON"
	ErrInvalidDeactReasonMsg  = "Employee deactivation reason is invalid."

	ErrDeactIncorrectEffectiveFromCode = "ERR_HRMS_UPDATE_DEACT_DETAILS_INCORRECT_EFFECTIVEFROM"
	ErrDeactIncorrectEffectiveFromMsg  = "Employee deactivation effective date should be current date only."

	// Reactivation errors
	ErrReactIncorrectEffectiveFromCode = "ERR_HRMS_UPDATE_REACT_DETAILS_INCORRECT_EFFECTIVEFROM"
	ErrReactIncorrectEffectiveFromMsg  = "Employee reactivation effective date should be between deactivation date and current date."

	// Update validation errors
	ErrUpdateJurisdictionInconsistentCode = "ERR_HRMS_UPDATE_JURISDICTION_INCOSISTENT"
	ErrUpdateJurisdictionInconsistentMsg  = "Jurisdiction data in an update request should contain all previously entered data."

	ErrUpdateAssignmentInconsistentCode = "ERR_HRMS_UPDATE_ASSIGNEMENT_INCOSISTENT"
	ErrUpdateAssignmentInconsistentMsg  = "Assignment data in an update request should contain all previously entered data."

	ErrUpdateTestsInconsistentCode = "ERR_HRMS_UPDATE_TESTS_INCOSISTENT"
	ErrUpdateTestsInconsistentMsg  = "Employee evaluation test data in an update request should contain all previously entered data."

	ErrUpdateEducationInconsistentCode = "ERR_HRMS_UPDATE_EDUCATION_INCOSISTENT"
	ErrUpdateEducationInconsistentMsg  = "Education data in an update request should contain all previously entered data."

	ErrUpdateServiceHistoryInconsistentCode = "ERR_HRMS_UPDATE_SERVICE_HISTORY_INCOSISTENT"
	ErrUpdateServiceHistoryInconsistentMsg  = "Service history data in an update request should contain all previously entered data."

	ErrUpdateDocumentInconsistentCode = "ERR_HRMS_UPDATE_DOCUMENT_INCOSISTENT"
	ErrUpdateDocumentInconsistentMsg  = "Employee document data in an update request should contain all previously entered data."

	ErrUpdateDeactDetailsInconsistentCode = "ERR_HRMS_UPDATE_DEACT_DETAILS_INCOSISTENT"
	ErrUpdateDeactDetailsInconsistentMsg  = "Employee deactivation data in an update request should contain all previously entered data."

	ErrUpdateNullIDCode = "ERR_HRMS_UPDATE_NULL_ID"
	ErrUpdateNullIDMsg  = "Employee ID in an update request should not be null."

	ErrUpdateNullCodeCode = "ERR_HRMS_UPDATE_NULL"
	ErrUpdateNullCodeMsg  = "Employee Code in an update request should not be null."

	ErrUpdateNullUUIDCode = "ERR_HRMS_UPDATE_NULL_UUID"
	ErrUpdateNullUUIDMsg  = "Employee UUID in an update request should not be null."

	ErrUpdateEmployeeCodeChangeCode = "ERR_HRMS_UPDATE_EMPLOYEE_CODE_CHANGE"
	ErrUpdateEmployeeCodeChangeMsg  = "Employee code can not be changed in an update request."

	ErrUpdateEmployeeNotExistCode = "ERR_HRMS_UPDATE_EMPLOYEE_NOT_EXIST_CODE"
	ErrUpdateEmployeeNotExistMsg  = "No employee found for given UUID."

	ErrUpdateExistingMobileCode = "ERR_HRMS_UPDATE_EXISTING_MOBNO"
	ErrUpdateExistingMobileMsg  = "User exist for given mobile no"

	// Bulk operation errors
	ErrBulkCreateDuplicateMobileCode = "ERR_HRMS_BULK_CREATE_DUPLICATE_MOBILE"
	ErrBulkCreateDuplicateMobileMsg  = "Bulk request has duplicate mobile number"

	ErrBulkCreateDuplicateEmpCodeCode = "ERR_HRMS_BULK_CREATE_DUPLICATE_EMPCODE"
	ErrBulkCreateDuplicateEmpCodeMsg  = "Bulk request has duplicate employee code"

	// User service errors
	ErrUserCreationFailedCode = "ERR_HRMS_USER_CREATION_FAILED"
	ErrUserCreationFailedMsg  = "User creation failed at the user service."

	ErrUserUpdationFailedCode = "ERR_HRMS_USER_UPDATION_FAILED"
	ErrUserUpdationFailedMsg  = "User updation failed at the user service."

	// Search errors
	ErrInvalidSearchRequestCode = "ERR_HRMS_INVALID_SEARCH_REQ"
	ErrInvalidSearchRequestMsg  = "Open search is disabled for this user."

	ErrInvalidSearchAODCode = "ERR_HRMS_INVALID_SEARCH_AOD"
	ErrInvalidSearchAODMsg  = "Along with as on date, atleast one department and designation need to be passed as search criteria."

	ErrInvalidSearchRolesCode = "ERR_HRMS_INVALID_SEARCH_ROLES"
	ErrInvalidSearchRolesMsg  = "For search based on roles, passing of tenant id is mandatory."

	ErrInvalidSearchUserCode = "ERR_HRMS_INVALID_SEARCH_USER"
	ErrInvalidSearchUserMsg  = "For search based on phone number and name, passing of tenant id is mandatory."

	ErrInvalidSearchCitizenCode = "ERR_HRMS_INVALID_SEARCH_CITIZEN"
	ErrInvalidSearchCitizenMsg  = "Citizens are not allowed to access employee search with Ids."

	// Jurisdiction errors
	ErrInvalidJurisdictionHierarchyCode = "ERR_HRMS_INVALID_JURISDICTION_HEIRARCHY"
	ErrInvalidJurisdictionHierarchyMsg  = "Jurisdiction hierarchy value is invalid."

	ErrInvalidJurisdictionBoundaryTypeCode = "ERR_HRMS_INVALID_BOUNDARY_TYPE_HEIRARCHY"
	ErrInvalidJurisdictionBoundaryTypeMsg  = "Jurisdiction boundary type value is invalid."

	ErrInvalidJurisdictionBoundaryCode = "ERR_HRMS_INVALID_JURISDICTION_BOUNDARY"
	ErrInvalidJurisdictionBoundaryMsg  = "Jurisdiction boundary value is invalid."

	ErrInvalidJurisdictionActiveNullCode = "ERR_HRMS_INVALID_JURISDICTION_ACTIIEV_NULL"
	ErrInvalidJurisdictionActiveNullMsg  = "Jurisdiction should have atleast 1 active data"

	// ID generation errors
	ErrGenerateIDErrorCode = "ERR_HRMS_GENERATE_ID_ERROR"
	ErrGenerateIDErrorMsg  = "Unable to create ids"

	// Count errors
	ErrEmployeeCountErrorCode = "ERR_HRMS_COUNT_EMP"
	ErrEmployeeCountErrorMsg  = "Please provide tenantid to get count of the employee"

	// Password errors
	ErrPasswordRequiredCode = "ERR_HRMS_PASSWORD_REQUIRED"
	ErrPasswordRequiredMsg  = "Password is required"

	// Tenant errors
	ErrTenantIDExceptionCode = "TENANT_ID_EXCEPTION"
	ErrTenantIDExceptionMsg  = "tenant id cannot be null or empty"

	// Citizen type
	CitizenTypeCode = "CITIZEN"
)
