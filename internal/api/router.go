package api

import (
	"github.com/gin-gonic/gin"
)

// SetupRouter 设置路由
func SetupRouter() *gin.Engine {
	r := gin.Default()

	api := r.Group("/api")
	{
		api.POST("/query", UniversalQueryHandlerV2)
		api.GET("/health", HealthHandler)
	}

	return r
}
