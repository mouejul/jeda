package http

import (
	"github.com/gin-gonic/gin"
	"jeda-backend/internal/dto/request"
	"jeda-backend/internal/service"
	"jeda-backend/pkg/apperror"
	"jeda-backend/pkg/response"
)

type JourneyHandler struct {
	svc *service.JourneyService
}

func NewJourneyHandler(svc *service.JourneyService) *JourneyHandler {
	return &JourneyHandler{svc: svc}
}

func (h *JourneyHandler) Create(c *gin.Context) {
	userID := c.GetString("user_id")
	var req request.CreateJourneyRequest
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

func (h *JourneyHandler) List(c *gin.Context) {
	userID := c.GetString("user_id")
	res, err := h.svc.GetMyJourneys(c.Request.Context(), userID)
	if err != nil {
		c.Error(err)
		return
	}

	response.Success(c, 200, res)
}

func (h *JourneyHandler) GetByID(c *gin.Context) {
	userID := c.GetString("user_id")
	id := c.Param("id")

	res, err := h.svc.GetByID(c.Request.Context(), id, userID)
	if err != nil {
		c.Error(err)
		return
	}

	response.Success(c, 200, res)
}

func (h *JourneyHandler) Update(c *gin.Context) {
	c.Error(apperror.Internal("Not implemented"))
}

func (h *JourneyHandler) Delete(c *gin.Context) {
	userID := c.GetString("user_id")
	id := c.Param("id")

	err := h.svc.Delete(c.Request.Context(), id, userID)
	if err != nil {
		c.Error(err)
		return
	}

	response.Success(c, 200, map[string]string{"message": "deleted"})
}
