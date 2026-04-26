package driver

import "time"

// UniversalQueryRequest 通用查询请求
type UniversalQueryRequest struct {
	Engine  string  `json:"engine"`   // 引擎名称: "doris" 或 "elasticsearch"
	Table   string  `json:"table"`    // Doris表名 / ES索引名
	Select  []string `json:"select"`  // 选择字段，空表示所有字段
	Filters []Filter `json:"filters,omitempty"` // 过滤条件
	OrderBy []Order  `json:"order_by,omitempty"` // 排序
	Limit   int      `json:"limit,omitempty"`   // 限制条数，0表示默认
	Offset  int      `json:"offset,omitempty"`  // 偏移量
	Timeout time.Duration `json:"-"`
}

// Filter 过滤条件
type Filter struct {
	Field    string      `json:"field"`    // 字段名
	Operator FilterOp    `json:"operator"` // 操作符
	Value    interface{} `json:"value"`    // 值
}

// FilterOp 过滤操作符
type FilterOp string

const (
	OpEqual        FilterOp = "eq"
	OpNotEqual     FilterOp = "ne"
	OpGreater      FilterOp = "gt"
	OpGreaterEqual FilterOp = "ge"
	OpLess         FilterOp = "lt"
	OpLessEqual    FilterOp = "le"
	OpIn           FilterOp = "in"
	OpNotIn        FilterOp = "not_in"
	OpLike         FilterOp = "like"
	OpIsNull       FilterOp = "is_null"
	OpIsNotNull    FilterOp = "is_not_null"
	OpBetween      FilterOp = "between"
)

// Order 排序
type Order struct {
	Field string `json:"field"`
	Desc  bool   `json:"desc"` // true表示降序，false表示升序
}
