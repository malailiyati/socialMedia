package routers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/malailiyati/socialMedia/internal/middlewares"
	"github.com/malailiyati/socialMedia/internal/models"

	docs "github.com/malailiyati/socialMedia/docs"
	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func InitRouter(db *pgxpool.Pool, rdb *redis.Client) *gin.Engine {
	router := gin.Default()
	router.Use(middlewares.MyLogger)
	router.Use(middlewares.CORSMiddleware())

	docs.SwaggerInfo.BasePath = "/"
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerfiles.Handler))

	router.Static("/img", "public")

	// setup routing
	// InitPingRouter(router)
	InitAuthRouter(router, db, rdb)
	InitProfileRouter(router, db, rdb)
	InitPostRouter(router, db, rdb)
	InitFollowRouter(router, db, rdb)
	InitFeedRouter(router, db, rdb)
	InitInteractionRouter(router, db, rdb)
	// InitScheduleRouter(router, db)
	// InitSeatRouter(router, db)
	// InitUserRouter(router, db, rdb)
	// InitMovieAdminRouter(router, db, rdb)

	// catch all route
	router.NoRoute(func(ctx *gin.Context) {
		ctx.JSON(http.StatusNotFound, models.Response{
			Message: "Rute Salah",
			Status:  "Rute Tidak Ditemukan",
		})
	})

	return router
}
