package routers

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/malailiyati/socialMedia/internal/handlers"
	"github.com/malailiyati/socialMedia/internal/middlewares"
	"github.com/malailiyati/socialMedia/internal/repositories"
	"github.com/redis/go-redis/v9"
)

func InitFeedRouter(r *gin.Engine, db *pgxpool.Pool, rdb *redis.Client) {
	repo := repositories.NewFeedRepository(db)
	handler := handlers.NewFeedHandler(repo, rdb)

	f := r.Group("/feed")
	f.Use(middlewares.AuthMiddleware(rdb))
	{
		f.GET("", handler.GetFeed)
	}
}
