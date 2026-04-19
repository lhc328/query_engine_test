package engine

import (
	"fmt"
	"olap-gateway/internal/config"
	"olap-gateway/internal/engine/doris"
	"olap-gateway/internal/engine/elasticsearch"
	"olap-gateway/pkg/driver"
	"sync"
)

// Manager 引擎管理器
type Manager struct {
	engines map[string]driver.EngineConn
	mu      sync.RWMutex
}

var globalManager *Manager

// NewManager 创建引擎管理器
func NewManager(cfg *config.Config) (*Manager, error) {
	m := &Manager{
		engines: make(map[string]driver.EngineConn),
	}

	drivers := map[string]driver.EngineDriver{
		"doris":         doris.NewDriver(),
		"elasticsearch": elasticsearch.NewDriver(),
	}

	for name, engineCfg := range cfg.Engines {
		d, ok := drivers[name]
		if !ok {
			return nil, fmt.Errorf("unsupported engine: %s", name)
		}

		conn, err := d.Connect(engineCfg.ToEngineConfig(name))
		if err != nil {
			return nil, fmt.Errorf("connect to %s failed: %w", name, err)
		}

		m.engines[name] = conn
	}

	globalManager = m
	return m, nil
}

// Get 获取引擎连接
func (m *Manager) Get(name string) (driver.EngineConn, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	conn, ok := m.engines[name]
	if !ok {
		return nil, fmt.Errorf("engine %s not found", name)
	}
	return conn, nil
}

// GetManager 获取全局管理器
func GetManager() *Manager {
	return globalManager
}

// GetEngines 获取所有引擎
func (m *Manager) GetEngines() map[string]driver.EngineConn {
	m.mu.RLock()
	defer m.mu.RUnlock()

	engines := make(map[string]driver.EngineConn)
	for k, v := range m.engines {
		engines[k] = v
	}
	return engines
}

// Close 关闭所有连接
func (m *Manager) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	for name, conn := range m.engines {
		if err := conn.Close(); err != nil {
			return fmt.Errorf("close %s failed: %w", name, err)
		}
	}
	return nil
}
