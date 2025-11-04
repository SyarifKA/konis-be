package dto

import (
	"fmt"
	"net/http"
)

type ApiResponse struct {
	ApiStatus
	Data any `json:"data,omitempty"`
}

type ApiStatus struct {
	Code          int    `json:"-"`
	Status        string `json:"status"`
	StatusMessage string `json:"statusMessage"`
}

func (as ApiStatus) WithReason(reason string) *ApiStatus {
	as.StatusMessage = fmt.Sprintf("%s (%s)", as.StatusMessage, reason)
	return &as
}

func (as ApiStatus) WithMessage(message string) *ApiStatus {
	as.StatusMessage = message
	return &as
}

func (as ApiStatus) Response(data any) ApiResponse {
	return ApiResponse{
		ApiStatus: as,
		Data:      data,
	}
}

var (
	StatusOK = &ApiStatus{
		Code:          http.StatusOK,
		Status:        "OK001",
		StatusMessage: "Data retrieved",
	}

	// Unauthorized parameters / illegal usage
	StatusUnauthorized = &ApiStatus{
		Code:          http.StatusUnauthorized,
		Status:        "ERR02",
		StatusMessage: "Unauthorized parameters",
	}

	// Invalid Parameters / validation not met
	StatusBadRequest = &ApiStatus{
		Code:          http.StatusBadRequest,
		Status:        "ERR03",
		StatusMessage: "Invalid parameters",
	}

	// Profile / Data / Record not found
	StatusNotFound = &ApiStatus{
		Code:          http.StatusNotFound,
		Status:        "ERR04",
		StatusMessage: "Record not found",
	}

	// System error / database error / network error
	StatusSystemError = &ApiStatus{
		Code:          http.StatusInternalServerError,
		Status:        "ERR05",
		StatusMessage: "System error",
	}

	// Error conflict / duplicate
	StatusDataDuplicated = &ApiStatus{
		Code:          http.StatusConflict,
		Status:        "ERR07",
		StatusMessage: "Data Duplicated",
	}

	// Unprocessable Entity
	StatusUnprocessableEntity = &ApiStatus{
		Code:          http.StatusUnprocessableEntity,
		Status:        "ERR08",
		StatusMessage: "Unprocessable Entity",
	}

	// General error
	StatusGeneralError = &ApiStatus{
		Code:          http.StatusInternalServerError,
		Status:        "ERR09",
		StatusMessage: "General error",
	}
)
