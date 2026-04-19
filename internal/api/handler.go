package api

import (
	"context"
	"net/http"
	"olap-gateway/internal/engine"
	"olap-gateway/internal/model"
	"olap-gateway/pkg/driver"
	"time"

	"github.com/gin-gonic/gin"
)

// QueryHandler 查询处理
func QueryHandler(c *gin.Context) {
	var req driver.QueryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.NewAPIError("INVALID_REQUEST", err.Error()))
		return
	}

	if req.Engine == "" {
		c.JSON(http.StatusBadRequest, model.NewAPIError("INVALID_REQUEST", "engine is required"))
		return
	}

	mgr := engine.GetManager()
	conn, err := mgr.Get(req.Engine)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.NewAPIError("ENGINE_NOT_FOUND", err.Error()))
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
	defer cancel()

	result, err := conn.Query(ctx, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.NewAPIError("QUERY_FAILED", err.Error()))
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    result,
		"took_ms": result.Took.Milliseconds(),
	})
}

// HealthHandler 健康检查
func HealthHandler(c *gin.Context) {
	mgr := engine.GetManager()
	status := make(map[string]string)
	healthy := true

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	for name, conn := range mgr.GetEngines() {
		if err := conn.Ping(ctx); err != nil {
			status[name] = "unhealthy: " + err.Error()
			healthy = false
		} else {
			status[name] = "healthy"
		}
	}

	overallStatus := "healthy"
	if !healthy {
		overallStatus = "unhealthy"
	}

	c.JSON(http.StatusOK, gin.H{
		"status":   overallStatus,
		"engines":  status,
		"uptime":   "0s",
	})
}
