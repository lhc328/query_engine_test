package config

import (
	"fmt"
	"olap-gateway/internal/metadata"
	"olap-gateway/pkg/driver"

	"github.com/spf13/viper"
)

// Config 全局配置
type Config struct {
	Server   ServerConfig         `mapstructure:"server"`
	Engines  map[string]EngineCfg `mapstructure:"engines"`
	Metadata MetadataConfig       `mapstructure:"metadata"`
}

// ServerConfig 服务配置
type ServerConfig struct {
	Port int    `mapstructure:"port"`
	Mode string `mapstructure:"mode"`
}

// EngineCfg 引擎配置
type EngineCfg struct {
	Host         string   `mapstructure:"host"`
	Port         int      `mapstructure:"port"`
	User         string   `mapstructure:"user"`
	Password     string   `mapstructure:"password"`
	Database     string   `mapstructure:"database"`
	Addresses    []string `mapstructure:"addresses"`
	MaxOpenConns int      `mapstructure:"max_open_conns"`
	MaxIdleConns int      `mapstructure:"max_idle_conns"`
	Sniff        bool     `mapstructure:"sniff"`
}

// MetadataConfig 元数据配置 - 表与引擎的映射
type MetadataConfig struct {
	Tables map[string]string `mapstructure:"tables"`
}

// ToTableRegistryConfig 转换为注册表配置
func (m *MetadataConfig) ToTableRegistryConfig() metadata.TableRegistryConfig {
	return metadata.TableRegistryConfig{
		Tables: m.Tables,
	}
}

var globalConfig *Config

// Load 加载配置
func Load(configPath string) (*Config, error) {
	v := viper.New()
	v.SetConfigFile(configPath)
	v.SetConfigType("yaml")

	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("read config failed: %w", err)
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("parse config failed: %w", err)
	}

	globalConfig = &cfg
	return &cfg, nil
}

// Get 获取全局配置
func Get() *Config {
	return globalConfig
}

// ToEngineConfig 转换为驱动引擎配置
func (e *EngineCfg) ToEngineConfig(name string) driver.EngineConfig {
	return driver.EngineConfig{
		Name:         name,
		Host:         e.Host,
		Port:         e.Port,
		User:         e.User,
		Password:     e.Password,
		Database:     e.Database,
		Addresses:    e.Addresses,
		MaxOpenConns: e.MaxOpenConns,
		MaxIdleConns: e.MaxIdleConns,
		Sniff:        e.Sniff,
	}
}
