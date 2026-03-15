package api

import (
	"app/internal/api/handlers"
	"app/internal/middleware"
	"app/internal/models"

	"github.com/gin-gonic/gin"
)

func Routes() *gin.Engine {
	r := gin.Default()
	r.Use(middleware.CORS())
	r.Use(middleware.Logger())
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, models.Response{
			Status:  "ok",
			Message: "server is running",
		})
	})
	v1 := r.Group("/api/v1")
	{
		v1.POST("/search", handlers.SearchHandler)
	}
	return r
}
