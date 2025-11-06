package models

// RequestInfo contains user and request metadata
type RequestInfo struct {
	APIId     string   `json:"apiId,omitempty"`
	Ver       string   `json:"ver,omitempty"`
	Ts        *int64   `json:"ts,omitempty"`
	Action    string   `json:"action,omitempty"`
	Did       string   `json:"did,omitempty"`
	Key       string   `json:"key,omitempty"`
	MsgId     string   `json:"msgId,omitempty"`
	AuthToken string   `json:"authToken,omitempty"`
	UserInfo  UserInfo `json:"userInfo"`
}

// ResponseInfo contains response metadata
type ResponseInfo struct {
	APIId      string `json:"apiId"`
	Ver        string `json:"ver"`
	Ts         *int64 `json:"ts,omitempty"`
	ResMsgId   string `json:"resMsgId,omitempty"`
	MsgId      string `json:"msgId,omitempty"`
	Status     string `json:"status"`
}

// UserInfo contains authenticated user information
type UserInfo struct {
	ID           int64    `json:"id,omitempty"`
	UUID         string   `json:"uuid,omitempty"`
	UserName     string   `json:"userName,omitempty"`
	Name         string   `json:"name,omitempty"`
	MobileNumber string   `json:"mobileNumber,omitempty"`
	EmailId      string   `json:"emailId,omitempty"`
	Type         string   `json:"type,omitempty"`
	Roles        []Role   `json:"roles,omitempty"`
	TenantId     string   `json:"tenantId,omitempty"`
}

// AuditDetails holds audit information
type AuditDetails struct {
	CreatedBy      string `json:"createdBy" gorm:"column:createdby"`
	CreatedTime    int64  `json:"createdTime" gorm:"column:createddate"`
	LastModifiedBy string `json:"lastModifiedBy" gorm:"column:lastmodifiedby"`
	LastModifiedTime int64 `json:"lastModifiedTime" gorm:"column:lastmodifieddate"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	ResponseInfo ResponseInfo `json:"ResponseInfo"`
	Errors       []Error      `json:"Errors"`
}

// Error represents a single error
type Error struct {
	Code        string `json:"code"`
	Message     string `json:"message"`
	Description string `json:"description"`
	Params      interface{} `json:"params,omitempty"`
}
