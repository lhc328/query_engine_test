package api

import (
	"github.com/gin-gonic/gin"
)

// SetupRouter 设置路由
func SetupRouter() *gin.Engine {
	r := gin.Default()

	api := r.Group("/api/v1")
	{
		api.POST("/query", QueryHandler)
		api.POST("/universal-query", UniversalQueryHandler)
		api.GET("/health", HealthHandler)
	}

	return r
}
