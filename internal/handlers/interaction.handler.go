package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/malailiyati/socialMedia/internal/repositories"
)

type InteractionHandler struct {
	repo *repositories.InteractionRepository
}

func NewInteractionHandler(repo *repositories.InteractionRepository) *InteractionHandler {
	return &InteractionHandler{repo: repo}
}

// @Summary Interaksi dengan post (like/comment)
// @Tags interaction
// @Accept multipart/form-data
// @Produce json
// @Param post_id path int true "Post ID"
// @Param like formData bool false "true/false"
// @Param comment formData string false "Comment"
// @Success 200 {object} models.SuccessResponse
// @Failure 400 {object} models.BadRequestError
// @Failure 500 {object} models.InternalServerError
// @Security JWTtoken
// @Router /posts/{post_id}/interact [post]
func (h *InteractionHandler) Interact(c *gin.Context) {
	userID := c.GetInt("user_id")

	// ambil post_id dari path param
	postID, err := strconv.Atoi(c.Param("postID"))
	if err != nil || postID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "post_id tidak valid"})
		return
	}

	like := c.PostForm("like")
	comment := c.PostForm("comment")

	resp := map[string]interface{}{}

	// LIKE
	if like == "true" {
		if err := h.repo.LikePost(c.Request.Context(), userID, postID); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
			return
		}
		count, _ := h.repo.CountLikes(c.Request.Context(), postID)
		resp["likes"] = count
	}

	// COMMENT
	if comment != "" {
		cmt, err := h.repo.AddComment(c.Request.Context(), userID, postID, comment)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
			return
		}
		resp["comment"] = cmt
	}

	if len(resp) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "tidak ada aksi yang dilakukan"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "data": resp})
}
