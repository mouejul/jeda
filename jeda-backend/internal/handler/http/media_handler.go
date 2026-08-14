package http

import (
	"time"

	"github.com/gin-gonic/gin"
	"jeda-backend/pkg/apperror"
	"jeda-backend/pkg/response"
	"jeda-backend/pkg/storage"
)

type MediaHandler struct {
	storage *storage.Client
}

func NewMediaHandler(storage *storage.Client) *MediaHandler {
	return &MediaHandler{storage: storage}
}

type PresignRequest struct {
	Filename    string `json:"filename" binding:"required"`
	ContentType string `json:"content_type" binding:"required"`
}

func (h *MediaHandler) Presign(c *gin.Context) {
	var req PresignRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(apperror.Validation(err.Error()))
		return
	}

	ttl := 5 * time.Minute
	url, err := h.storage.GeneratePresignedURL(c.Request.Context(), req.Filename, req.ContentType, ttl)
	if err != nil {
		c.Error(apperror.Internal(err.Error()))
		return
	}

	response.Success(c, 200, map[string]interface{}{
		"url":        url,
		"expires_at": time.Now().Add(ttl).Unix(),
	})
}
