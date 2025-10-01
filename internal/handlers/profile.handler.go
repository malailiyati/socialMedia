package handlers

import (
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/malailiyati/socialMedia/internal/repositories"
)

type ProfileHandler struct {
	repo *repositories.ProfileRepository
}

func NewProfileHandler(repo *repositories.ProfileRepository) *ProfileHandler {
	return &ProfileHandler{repo: repo}
}

// @Summary Get profile (user login)
// @Tags profile
// @Security JWTtoken
// @Produce json
// @Success 200 {object} models.Profile
// @Failure 401 {object} models.Response
// @Router /profile [get]
func (h *ProfileHandler) GetProfile(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	profile, err := h.repo.GetByUserID(c.Request.Context(), userID.(int))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "data": profile})
}

// @Summary Update user profile
// @Description Update name, bio, avatar
// @Tags profile
// @Accept multipart/form-data
// @Produce json
// @Param name formData string false "Name"
// @Param bio formData string false "Bio"
// @Param avatar formData file false "Profile Picture"
// @success 200 {object} models.SuccessResponse
// @failure 400 {object} models.BadRequestError
// @failure 500 {object} models.InternalServerError
// @Security JWTtoken
// @Router /profile [patch]
func (h *ProfileHandler) UpdateProfile(c *gin.Context) {
	userIDVal, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "error": "Unauthorized"})
		return
	}
	userID := userIDVal.(int)

	updates := make(map[string]interface{})

	// text fields
	if name := c.PostForm("name"); name != "" {
		updates["name"] = name
	}
	if bio := c.PostForm("bio"); bio != "" {
		updates["bio"] = bio
	}

	// file
	file, err := c.FormFile("avatar")
	if err == nil {
		ext := strings.ToLower(filepath.Ext(file.Filename))
		allowed := map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".jfif": true}
		if !allowed[ext] {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "Invalid file type"})
			return
		}
		if file.Size > 1000*1024 {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "File to large"})
			return
		}

		newName := fmt.Sprintf("user_%d_%d%s", userID, time.Now().UnixNano(), ext)
		savePath := filepath.Join("public/profile_pictures", newName)

		if err := c.SaveUploadedFile(file, savePath); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "Failed to save file"})
			return
		}
		updates["avatar_url"] = "/profile_pictures/" + newName
	}

	updated, err := h.repo.UpdateProfile(c.Request.Context(), userID, updates)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "data": updated})
}
