package http

import (
	"github.com/gin-gonic/gin"
	"jeda-backend/internal/dto/request"
	"jeda-backend/internal/service"
	"jeda-backend/pkg/apperror"
	"jeda-backend/pkg/response"
)

type RadarHandler struct {
	svc *service.RadarService
}

func NewRadarHandler(svc *service.RadarService) *RadarHandler {
	return &RadarHandler{svc: svc}
}

func (h *RadarHandler) UpdateLocation(c *gin.Context) {
	userID := c.GetString("user_id")
	var req request.UpdateLocationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(apperror.Validation(err.Error()))
		return
	}

	isVisible := false
	if req.IsVisible != nil {
		isVisible = *req.IsVisible
	}

	err := h.svc.UpdateLocation(c.Request.Context(), userID, req.Lat, req.Lng, isVisible)
	if err != nil {
		c.Error(err)
		return
	}

	response.Success(c, 200, map[string]string{"message": "location updated"})
}

func (h *RadarHandler) GetNearby(c *gin.Context) {
	userID := c.GetString("user_id")
	var req request.NearbyUsersRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.Error(apperror.Validation(err.Error()))
		return
	}

	res, err := h.svc.GetNearby(c.Request.Context(), userID, req.Lat, req.Lng, req.Radius, req.Scope)
	if err != nil {
		c.Error(err)
		return
	}

	response.Success(c, 200, res)
}
