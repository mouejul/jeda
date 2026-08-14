package http

import (
	"github.com/gin-gonic/gin"
	"jeda-backend/internal/dto/request"
	"jeda-backend/internal/service"
	"jeda-backend/pkg/apperror"
	"jeda-backend/pkg/response"
)

type PlaceHandler struct {
	svc *service.PlaceService
}

func NewPlaceHandler(svc *service.PlaceService) *PlaceHandler {
	return &PlaceHandler{svc: svc}
}

func (h *PlaceHandler) GetNearby(c *gin.Context) {
	var req request.NearbyPlacesRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.Error(apperror.Validation(err.Error()))
		return
	}

	res, err := h.svc.GetNearby(c.Request.Context(), req)
	if err != nil {
		c.Error(err)
		return
	}

	response.Success(c, 200, res)
}

func (h *PlaceHandler) GetByID(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.Error(apperror.Validation("missing id"))
		return
	}

	res, err := h.svc.GetByID(c.Request.Context(), id)
	if err != nil {
		c.Error(err)
		return
	}

	response.Success(c, 200, res)
}
