package http

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"jeda-backend/internal/dto/request"
	"jeda-backend/internal/service"
	"jeda-backend/pkg/apperror"
	"jeda-backend/pkg/response"
)

type ContributionHandler struct {
	svc *service.ContributionService
}

func NewContributionHandler(svc *service.ContributionService) *ContributionHandler {
	return &ContributionHandler{svc: svc}
}

func (h *ContributionHandler) Submit(c *gin.Context) {
	userID := c.GetString("user_id")
	var req request.CreateContributionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(apperror.Validation(err.Error()))
		return
	}

	res, err := h.svc.Submit(c.Request.Context(), userID, req)
	if err != nil {
		c.Error(err)
		return
	}

	response.Success(c, 201, res)
}

func (h *ContributionHandler) GetFeed(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	res, err := h.svc.GetFeed(c.Request.Context(), limit, offset)
	if err != nil {
		c.Error(err)
		return
	}

	response.Success(c, 200, res)
}

func (h *ContributionHandler) Verify(c *gin.Context) {
	adminID := c.GetString("user_id")
	id := c.Param("id")
	
	var req struct {
		Action string `json:"action" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(apperror.Validation(err.Error()))
		return
	}

	err := h.svc.VerifyContribution(c.Request.Context(), adminID, id, req.Action)
	if err != nil {
		c.Error(err)
		return
	}

	response.Success(c, 200, map[string]string{"message": "contribution verified"})
}
