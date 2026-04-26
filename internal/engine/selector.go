package engine

import (
	"fmt"
	"olap-gateway/internal/metadata"
	"olap-gateway/pkg/driver"
)

// EngineSelector 引擎选择器
type EngineSelector struct {
	registry *metadata.TableRegistry
}

func NewEngineSelector(registry *metadata.TableRegistry) *EngineSelector {
	return &EngineSelector{registry: registry}
}

// SelectEngine 根据查询自动选择引擎
func (s *EngineSelector) SelectEngine(req *driver.UniversalQueryRequest) (string, error) {
	// 收集所有涉及的表
	tables := s.collectTables(req)
	if len(tables) == 0 {
		return "", fmt.Errorf("no tables found in query")
	}

	// 确定每个表所在的引擎
	engineMap, err := s.getTableEngines(tables)
	if err != nil {
		return "", err
	}

	// 如果有 join，只能用 Doris，且所有表都必须在 Doris 中
	if len(req.Joins) > 0 {
		for table, engine := range engineMap {
			if engine != "doris" {
				return "", fmt.Errorf("table %s is in %s, but join queries require Doris", table, engine)
			}
		}
		return "doris", nil
	}

	// 单表查询 - 使用该表所在的引擎
	if len(tables) == 1 {
		engine := engineMap[tables[0]]
		return engine, nil
	}

	return "", fmt.Errorf("multi-table queries without joins are not supported")
}

// collectTables 收集查询中涉及的所有表
func (s *EngineSelector) collectTables(req *driver.UniversalQueryRequestV2) []string {
	tables := make([]string, 0)
	tables = append(tables, req.From.Table)
	for _, join := range req.Joins {
		tables = append(tables, join.Table.Table)
	}
	return tables
}

// getTableEngines 获取每个表对应的引擎
func (s *EngineSelector) getTableEngines(tables []string) (map[string]string, error) {
	engineMap := make(map[string]string)
	for _, table := range tables {
		engine, err := s.registry.GetTableEngine(table)
		if err != nil {
			return nil, err
		}
		engineMap[table] = engine
	}
	return engineMap, nil
}
