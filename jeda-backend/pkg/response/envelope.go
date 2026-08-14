// Package response handles standardized API responses.
package response

import (
	"github.com/gin-gonic/gin"
	"jeda-backend/pkg/apperror"
)

type Meta struct {
	RequestID string `json:"request_id,omitempty"`
}

type SuccessResponse struct {
	Data interface{} `json:"data"`
	Meta Meta        `json:"meta"`
}

type ErrorDetail struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	RequestID string `json:"request_id,omitempty"`
}

type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}

func Success(c *gin.Context, status int, data interface{}) {
	reqID := c.GetString("request_id")
	if reqID == "" {
		reqID = c.GetHeader("X-Request-ID")
	}

	c.JSON(status, SuccessResponse{
		Data: data,
		Meta: Meta{RequestID: reqID},
	})
}

func Error(c *gin.Context, err error) {
	reqID := c.GetString("request_id")
	if reqID == "" {
		reqID = c.GetHeader("X-Request-ID")
	}

	var appErr *apperror.AppError
	if e, ok := err.(*apperror.AppError); ok {
		appErr = e
	} else {
		appErr = apperror.Internal("Internal server error")
	}

	c.JSON(appErr.Status, ErrorResponse{
		Error: ErrorDetail{
			Code:      appErr.Code,
			Message:   appErr.Message,
			RequestID: reqID,
		},
	})
}
