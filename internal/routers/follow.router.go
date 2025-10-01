package routers

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/malailiyati/socialMedia/internal/handlers"
	"github.com/malailiyati/socialMedia/internal/middlewares"
	"github.com/malailiyati/socialMedia/internal/repositories"
	"github.com/redis/go-redis/v9"
)

func InitFollowRouter(r *gin.Engine, db *pgxpool.Pool, rdb *redis.Client) {
	repo := repositories.NewFollowRepository(db)
	handler := handlers.NewFollowHandler(repo)

	auth := r.Group("/")
	auth.Use(middlewares.AuthMiddleware(rdb))
	{
		auth.POST("/follow", handler.Follow)
	}
}
