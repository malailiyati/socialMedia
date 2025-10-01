package routers

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/malailiyati/socialMedia/internal/handlers"
	"github.com/malailiyati/socialMedia/internal/middlewares"
	"github.com/malailiyati/socialMedia/internal/repositories"
	"github.com/redis/go-redis/v9"
)

func InitInteractionRouter(r *gin.Engine, db *pgxpool.Pool, rdb *redis.Client) {
	repo := repositories.NewInteractionRepository(db)
	handler := handlers.NewInteractionHandler(repo)

	auth := r.Group("/posts")
	auth.Use(middlewares.AuthMiddleware(rdb))
	{
		auth.POST("/:postID/interact", handler.Interact)
	}
}
