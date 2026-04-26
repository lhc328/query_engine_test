package api

import (
	"context"
	"net/http"
	"olap-gateway/internal/engine"
	"olap-gateway/internal/model"
	"olap-gateway/internal/translator"
	"olap-gateway/pkg/driver"
	"time"

	"github.com/gin-gonic/gin"
)

var (
	globalEngineSelector *engine.EngineSelector
)

func SetEngineSelector(selector *engine.EngineSelector) {
	globalEngineSelector = selector
}

func QueryHandler(c *gin.Context) {
	var req driver.UniversalQueryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.NewAPIError("INVALID_REQUEST", err.Error()))
		return
	}

	if req.From.Table == "" {
		c.JSON(http.StatusBadRequest, model.NewAPIError("INVALID_REQUEST", "from table is required"))
		return
	}

	if globalEngineSelector == nil {
		c.JSON(http.StatusInternalServerError, model.NewAPIError("INTERNAL_ERROR", "engine selector not initialized"))
		return
	}

	engineName, err := globalEngineSelector.SelectEngine(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.NewAPIError("ENGINE_SELECT_ERROR", err.Error()))
		return
	}

	trans, err := translator.GetTranslator(engineName)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.NewAPIError("ENGINE_NOT_SUPPORTED", err.Error()))
		return
	}

	engineReq, err := trans.Translate(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.NewAPIError("TRANSLATE_FAILED", err.Error()))
		return
	}

	mgr := engine.GetManager()
	conn, err := mgr.Get(engineName)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.NewAPIError("ENGINE_NOT_FOUND", err.Error()))
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
	defer cancel()

	result, err := conn.Query(ctx, *engineReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.NewAPIError("QUERY_FAILED", err.Error()))
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success":  true,
		"data":     result,
		"engine":   engineName,
		"took_ms":  result.Took.Milliseconds(),
	})
}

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
		"status":  overallStatus,
		"engines": status,
		"uptime":  "0s",
	})
}
