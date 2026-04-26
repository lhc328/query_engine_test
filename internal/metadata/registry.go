package metadata

import (
	"fmt"
	"sync"
)

// TableRegistry 表注册表 - 管理表与引擎的映射关系
type TableRegistry struct {
	tableEngineMap map[string]string
	mu             sync.RWMutex
}

func NewTableRegistry() *TableRegistry {
	return &TableRegistry{
		tableEngineMap: make(map[string]string),
	}
}

// RegisterTable 注册表对应的引擎
func (r *TableRegistry) RegisterTable(table, engine string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if engine != "doris" && engine != "elasticsearch" {
		return fmt.Errorf("unsupported engine: %s", engine)
	}
	r.tableEngineMap[table] = engine
	return nil
}

// GetTableEngine 获取表所在的引擎
func (r *TableRegistry) GetTableEngine(table string) (string, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	engine, ok := r.tableEngineMap[table]
	if !ok {
		return "", fmt.Errorf("table %s not found in registry", table)
	}
	return engine, nil
}

// LoadFromConfig 从配置加载表映射
func (r *TableRegistry) LoadFromConfig(cfg TableRegistryConfig) error {
	for table, engine := range cfg.Tables {
		if err := r.RegisterTable(table, engine); err != nil {
			return err
		}
	}
	return nil
}

// TableRegistryConfig 表注册表配置
type TableRegistryConfig struct {
	Tables map[string]string `mapstructure:"tables"`
}
