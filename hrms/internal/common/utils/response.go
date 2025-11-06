package utils

import (
	"time"

	"hrms/internal/models"
)

// CreateResponseInfo creates ResponseInfo from RequestInfo
func CreateResponseInfo(reqInfo models.RequestInfo, success bool) models.ResponseInfo {
	now := time.Now().UnixMilli()
	status := "successful"
	if !success {
		status = "failed"
	}

	return models.ResponseInfo{
		APIId:  reqInfo.APIId,
		Ver:    reqInfo.Ver,
		Ts:     &now,
		MsgId:  reqInfo.MsgId,
		Status: status,
	}
}
