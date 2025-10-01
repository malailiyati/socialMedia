package routers

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/malailiyati/socialMedia/internal/handlers"
	"github.com/malailiyati/socialMedia/internal/middlewares"
	"github.com/malailiyati/socialMedia/internal/repositories"
	"github.com/redis/go-redis/v9"
)

func InitPostRouter(r *gin.Engine, db *pgxpool.Pool, rdb *redis.Client) {
	repo := repositories.NewPostRepository(db)
	handler := handlers.NewPostHandler(repo)

	p := r.Group("/posts")
	p.Use(middlewares.AuthMiddleware(rdb)) // hanya user login yang bisa create
	{
		p.POST("", handler.CreatePost) // create post
	}
}
