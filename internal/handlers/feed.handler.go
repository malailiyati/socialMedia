package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/malailiyati/socialMedia/internal/repositories"
	"github.com/redis/go-redis/v9"
)

type FeedHandler struct {
	repo *repositories.FeedRepository
	rdb  *redis.Client
}

func NewFeedHandler(repo *repositories.FeedRepository, rdb *redis.Client) *FeedHandler {
	return &FeedHandler{repo: repo, rdb: rdb}
}

// @Summary Get feed
// @Description Get posts from followed users (cached)
// @Tags feed
// @Produce json
// @success 200 {object} models.SuccessResponse
// @failure 400 {object} models.BadRequestError
// @failure 500 {object} models.InternalServerError
// @Security JWTtoken
// @Router /feed [get]
func (h *FeedHandler) GetFeed(c *gin.Context) {
	uidVal, _ := c.Get("user_id")
	userID := uidVal.(int)

	cacheKey := "feed:user:" + strconv.Itoa(userID)
	ctx := context.Background()

	// cek di cache Redis
	cached, err := h.rdb.Get(ctx, cacheKey).Result()
	if err == nil && cached != "" {
		var posts []map[string]interface{}
		if json.Unmarshal([]byte(cached), &posts) == nil {
			c.JSON(http.StatusOK, gin.H{"success": true, "data": posts})
			return
		}
	}

	// kalau cache kosong → ambil dari DB
	posts, err := h.repo.GetFeed(ctx, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}

	// simpan ke Redis (30 detik)
	data, _ := json.Marshal(posts)
	h.rdb.Set(ctx, cacheKey, data, 30*time.Second)

	c.JSON(http.StatusOK, gin.H{"success": true, "data": posts})
}
