package routers

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/malailiyati/socialMedia/internal/handlers"
	"github.com/malailiyati/socialMedia/internal/middlewares"
	"github.com/malailiyati/socialMedia/internal/repositories"
	"github.com/redis/go-redis/v9"
)

func InitProfileRouter(r *gin.Engine, db *pgxpool.Pool, rdb *redis.Client) {
	profileRepo := repositories.NewProfileRepository(db)
	profileHandler := handlers.NewProfileHandler(profileRepo)

	p := r.Group("/profile")
	p.Use(middlewares.AuthMiddleware(rdb))
	{
		p.GET("", profileHandler.GetProfile)      // GET /profile
		p.PATCH("", profileHandler.UpdateProfile) // PATCH /profile
	}
}
