package delivery

import (
	"net/http"

	_ "subscription-service/docs"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.uber.org/zap"
)

func SetupRouter(handler *SubscriptionHandler, logger *zap.Logger) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()

	router.Use(gin.Recovery())
	router.Use(gin.LoggerWithConfig(gin.LoggerConfig{
		SkipPaths: []string{"/health", "/swagger/*any"},
	}))

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy"})
	})

	v1 := router.Group("/api/v1")
	{
		subscriptions := v1.Group("/subscriptions")
		{
			subscriptions.POST("", handler.Create)
			subscriptions.GET("", handler.List)
			subscriptions.GET("/total-cost", handler.TotalCost)
			subscriptions.GET("/:id", handler.GetByID)
			subscriptions.PUT("/:id", handler.Update)
			subscriptions.DELETE("/:id", handler.Delete)
		}
	}

	return router
}
