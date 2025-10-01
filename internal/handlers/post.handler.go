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

type PostHandler struct {
	repo *repositories.PostRepository
}

func NewPostHandler(repo *repositories.PostRepository) *PostHandler {
	return &PostHandler{repo: repo}
}

// @Summary Create post
// @Description Buat postingan text doang, gambar doang, atau keduanya
// @Tags posts
// @Accept multipart/form-data
// @Produce json
// @Param text formData string false "Post text"
// @Param image formData file false "Post image"
// @success 200 {object} models.SuccessResponse
// @failure 400 {object} models.BadRequestError
// @failure 500 {object} models.InternalServerError
// @Security JWTtoken
// @Router /posts [post]
func (h *PostHandler) CreatePost(c *gin.Context) {
	userIDVal, _ := c.Get("user_id")
	userID := userIDVal.(int)

	text := c.PostForm("text")
	var imageURL string

	// cek apakah ada file
	file, err := c.FormFile("image")
	if err == nil {
		ext := strings.ToLower(filepath.Ext(file.Filename))
		allowed := map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".jfif": true}
		if !allowed[ext] {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid file type"})
			return
		}
		if file.Size > 1000*1024 {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "File to large"})
			return
		}

		newName := fmt.Sprintf("post_%d_%d%s", userID, time.Now().UnixNano(), ext)
		savePath := filepath.Join("public/posts", newName)

		if err := c.SaveUploadedFile(file, savePath); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save file"})
			return
		}
		imageURL = "/posts/" + newName
	}

	// simpan post ke DB
	post, err := h.repo.Create(c.Request.Context(), userID, text, imageURL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"success": true, "data": post})
}
