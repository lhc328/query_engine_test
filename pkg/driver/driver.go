package driver

import (
	"context"
	"time"
)

// EngineDriver 引擎驱动接口
type EngineDriver interface {
	Name() string
	Connect(config EngineConfig) (EngineConn, error)
}

// EngineConn 连接接口
type EngineConn interface {
	Query(ctx context.Context, request QueryRequest) (*QueryResult, error)
	Ping(ctx context.Context) error
	Close() error
}

// EngineConfig 引擎配置
type EngineConfig struct {
	Name        string
	Host        string
	Port        int
	User        string
	Password    string
	Database    string
	Addresses   []string
	MaxOpenConns int
	MaxIdleConns int
	Sniff       bool
}

// QueryRequest 统一查询请求
type QueryRequest struct {
	Engine  string                 `json:"engine"`
	SQL     string                 `json:"sql,omitempty"`
	DSL     map[string]interface{} `json:"dsl,omitempty"`
	Index   string                 `json:"index,omitempty"`
	Timeout time.Duration          `json:"-"`
}

// QueryResult 统一查询结果
type QueryResult struct {
	Columns []string        `json:"columns"`
	Rows    [][]interface{} `json:"rows"`
	Count   int64           `json:"count"`
	Took    time.Duration   `json:"took"`
	Raw     interface{}     `json:"-"` // 原始结果
}
