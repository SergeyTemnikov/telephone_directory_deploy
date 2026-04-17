package response

import (
	"fmt"
	"time"

	"github.com/go-playground/validator/v10"
)

type BaseResponse struct {
	Success   bool        `json:"success"`
	Timestamp time.Time   `json:"timestamp"`
	Data      interface{} `json:"data,omitempty"`
	Error     *ErrorInfo  `json:"error,omitempty"`
	Meta      *Meta       `json:"meta,omitempty"`
}

type ErrorInfo struct {
	Code    string      `json:"code"`
	Message string      `json:"message"`
	Details interface{} `json:"details,omitempty"`
}

type Meta struct {
	Page       int `json:"page,omitempty"`
	Limit      int `json:"limit,omitempty"`
	Total      int `json:"total,omitempty"`
	TotalPages int `json:"total_pages,omitempty"`
}

func Success(data interface{}) BaseResponse {
	return BaseResponse{
		Success:   true,
		Timestamp: time.Now(),
		Data:      data,
	}
}

func SuccessWithMeta(data interface{}, meta *Meta) BaseResponse {
	return BaseResponse{
		Success:   true,
		Timestamp: time.Now(),
		Data:      data,
		Meta:      meta,
	}
}

func Error(code, message string) BaseResponse {
	return BaseResponse{
		Success:   false,
		Timestamp: time.Now(),
		Error: &ErrorInfo{
			Code:    code,
			Message: message,
		},
	}
}

func ErrorWithDetails(code, message string, details interface{}) BaseResponse {
	return BaseResponse{
		Success:   false,
		Timestamp: time.Now(),
		Error: &ErrorInfo{
			Code:    code,
			Message: message,
			Details: details,
		},
	}
}

func ValidationError(errs validator.ValidationErrors) BaseResponse {
	details := make(map[string]string, len(errs))

	for _, err := range errs {
		field := err.Field()
		var msg string

		switch err.Tag() {
		case "required":
			msg = "field is required"
		case "email":
			msg = "must be a valid email address"
		case "min":
			msg = fmt.Sprintf("must be at least %s characters", err.Param())
		case "max":
			msg = fmt.Sprintf("must not exceed %s characters", err.Param())
		case "date_format":
			msg = "must be in format YYYY-MM-DD"
		default:
			msg = "invalid value"
		}
		details[field] = msg
	}

	return ErrorWithDetails(
		"validation_failed",
		"Request validation failed",
		details,
	)
}
