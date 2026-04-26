package driver

import "time"

// UniversalQueryRequest 通用查询请求
type UniversalQueryRequest struct {
	From    TableSource  `json:"from"`              // 主表/源
	Joins   []Join       `json:"joins,omitempty"`   // Join 表
	Select  []SelectItem `json:"select"`            // 选择字段
	Filters []Filter     `json:"filters,omitempty"` // 过滤条件
	OrderBy []Order      `json:"order_by,omitempty"`// 排序
	Limit   int          `json:"limit,omitempty"`
	Offset  int          `json:"offset,omitempty"`
	Timeout time.Duration `json:"-"`
}

// TableSource 表源
type TableSource struct {
	Table string `json:"table"`           // 表名/索引名
	Alias string `json:"alias,omitempty"` // 别名，用于 join
}

// Join 表连接定义
type Join struct {
	Type  JoinType    `json:"type"`  // INNER, LEFT, RIGHT
	Table TableSource `json:"table"` // 被连接的表
	On    []JoinOn    `json:"on"`    // 连接条件
}

// JoinType Join 类型
type JoinType string

const (
	JoinInner JoinType = "inner"
	JoinLeft  JoinType = "left"
	JoinRight JoinType = "right"
)

// JoinOn Join 条件
type JoinOn struct {
	Left  string `json:"left"`  // 左侧字段（如 "t1.id"）
	Right string `json:"right"` // 右侧字段（如 "t2.t1_id"）
}

// SelectItem 选择字段
type SelectItem struct {
	Field string `json:"field"`           // 字段名（可含表别名前缀）
	Alias string `json:"alias,omitempty"` // 结果别名
}

// Filter 过滤条件
type Filter struct {
	Field    string      `json:"field"`    // 字段名（可含表别名前缀）
	Operator FilterOp    `json:"operator"`
	Value    interface{} `json:"value"`
}

// Order 排序
type Order struct {
	Field string `json:"field"`
	Desc  bool   `json:"desc"`
}
