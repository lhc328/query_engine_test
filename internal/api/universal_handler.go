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

// UniversalQueryHandler 通用查询处理
func UniversalQueryHandler(c *gin.Context) {
	var req driver.UniversalQueryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.NewAPIError("INVALID_REQUEST", err.Error()))
		return
	}

	if req.Engine == "" {
		c.JSON(http.StatusBadRequest, model.NewAPIError("INVALID_REQUEST", "engine is required"))
		return
	}

	if req.Table == "" {
		c.JSON(http.StatusBadRequest, model.NewAPIError("INVALID_REQUEST", "table/index is required"))
		return
	}

	// 获取翻译器
	trans, err := translator.GetTranslator(req.Engine)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.NewAPIError("ENGINE_NOT_SUPPORTED", err.Error()))
		return
	}

	// 翻译为引擎特定请求
	engineReq, err := trans.Translate(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.NewAPIError("TRANSLATE_FAILED", err.Error()))
		return
	}

	// 获取引擎连接
	mgr := engine.GetManager()
	conn, err := mgr.Get(req.Engine)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.NewAPIError("ENGINE_NOT_FOUND", err.Error()))
		return
	}

	// 执行查询
	ctx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
	defer cancel()

	result, err := conn.Query(ctx, *engineReq)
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
