package http

import (
	"github.com/gin-gonic/gin"
	"jeda-backend/internal/service"
	"jeda-backend/pkg/apperror"
	"jeda-backend/pkg/response"
)

type FollowHandler struct {
	svc *service.FollowService
}

func NewFollowHandler(svc *service.FollowService) *FollowHandler {
	return &FollowHandler{svc: svc}
}

func (h *FollowHandler) Follow(c *gin.Context) {
	followerID := c.GetString("user_id")
	followingID := c.Param("id")
	if followingID == "" {
		c.Error(apperror.Validation("missing user id to follow"))
		return
	}

	err := h.svc.Follow(c.Request.Context(), followerID, followingID)
	if err != nil {
		c.Error(err)
		return
	}

	response.Success(c, 200, map[string]string{"message": "followed successfully"})
}

func (h *FollowHandler) Unfollow(c *gin.Context) {
	followerID := c.GetString("user_id")
	followingID := c.Param("id")
	if followingID == "" {
		c.Error(apperror.Validation("missing user id to unfollow"))
		return
	}

	err := h.svc.Unfollow(c.Request.Context(), followerID, followingID)
	if err != nil {
		c.Error(err)
		return
	}

	response.Success(c, 200, map[string]string{"message": "unfollowed successfully"})
}
