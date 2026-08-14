package http

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"jeda-backend/internal/dto/request"
	"jeda-backend/internal/service"
	"jeda-backend/pkg/apperror"
	"jeda-backend/pkg/response"
)

type LostReportHandler struct {
	svc *service.LostReportService
}

func NewLostReportHandler(svc *service.LostReportService) *LostReportHandler {
	return &LostReportHandler{svc: svc}
}

func (h *LostReportHandler) Create(c *gin.Context) {
	userID := c.GetString("user_id")
	var req request.CreateLostReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(apperror.Validation(err.Error()))
		return
	}

	res, err := h.svc.Create(c.Request.Context(), userID, req)
	if err != nil {
		c.Error(err)
		return
	}

	response.Success(c, 201, res)
}

func (h *LostReportHandler) List(c *gin.Context) {
	placeID := c.Query("place_id")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	res, err := h.svc.List(c.Request.Context(), placeID, limit, offset)
	if err != nil {
		c.Error(err)
		return
	}

	response.Success(c, 200, res)
}

func (h *LostReportHandler) UpdateStatus(c *gin.Context) {
	userID := c.GetString("user_id")
	id := c.Param("id")
	var req request.UpdateLostReportStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(apperror.Validation(err.Error()))
		return
	}

	err := h.svc.UpdateStatus(c.Request.Context(), id, userID, req.Status)
	if err != nil {
		c.Error(err)
		return
	}

	response.Success(c, 200, map[string]string{"message": "status updated"})
}
