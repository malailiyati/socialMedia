package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/malailiyati/socialMedia/internal/models"
	"github.com/malailiyati/socialMedia/internal/repositories"
)

type FollowHandler struct {
	repo *repositories.FollowRepository
}

func NewFollowHandler(repo *repositories.FollowRepository) *FollowHandler {
	return &FollowHandler{repo: repo}
}

// @Summary Follow user
// @Description Ikuti user lain yang ada di database
// @Tags follow
// @Accept json
// @Produce json
// @Param body body models.FollowRequest true "User yang mau diikuti"
// @success 200 {object} models.SuccessResponse
// @failure 400 {object} models.BadRequestError
// @failure 500 {object} models.InternalServerError
// @Router /follow [post]
// @Security JWTtoken
func (h *FollowHandler) Follow(c *gin.Context) {
	userID := c.GetInt("user_id") // dapet dari token

	var req models.FollowRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "request invalid"})
		return
	}

	if err := h.repo.Follow(c.Request.Context(), userID, req.FollowingID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "message": "berhasil mengikuti user"})
}
