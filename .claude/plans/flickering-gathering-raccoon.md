# 通用查询 V2 方案 - 支持 Join 和引擎自动选择

## Context

基于已实现的 V1 版本，有两个新需求：
1. 支持复杂的 Join 表查询场景
2. 查询引擎由项目内部自动决策，无需调用方传递 engine 参数

## 设计概览

```
┌─────────────────────────────────────────────────────────────┐
│              Universal Query API V2                         │
│         (POST /api/v2/universal-query)                      │
│          (无需传递 engine 参数)                              │
└────────────────────────┬────────────────────────────────────┘
                         │
                         ▼
┌─────────────────────────────────────────────────────────────┐
│                    Engine Selector                          │
│              (根据表元数据决定使用哪个引擎)                   │
│  - 有 Join -> 必须用 Doris                                   │
│  - 单表 -> 查询表所在引擎                                     │
└────────────────────────┬────────────────────────────────────┘
                         │
         ┌───────────────┴───────────────┐
         │                               │
         ▼                               ▼
┌──────────────────┐        ┌───────────────────┐
│  Doris Translator│        │  ES Translator    │
│  (V2: 支持 JOIN) │        │  (V2: 单表查询)   │
└────────┬─────────┘        └─────────┬─────────┘
         │                            │
         ▼                            ▼
┌──────────────────┐        ┌───────────────────┐
│  Doris Engine    │        │  ES Engine        │
└──────────────────┘        └───────────────────┘
```

## 实现计划

### 1. 定义 V2 通用查询结构（支持 Join）
**文件**: `pkg/driver/universal_v2.go`

数据结构：
- `UniversalQueryRequestV2`: 主请求（不含 engine）
- `TableSource`: 表源（支持 alias）
- `Join`: Join 定义（类型、表、连接条件）
- `SelectItem`: 选择字段（支持别名）
- `FilterV2`: 过滤条件（支持表别名前缀）
- `OrderV2`: 排序（支持表别名前缀）

### 2. 表元数据管理
**文件**: `internal/metadata/registry.go`

功能：
- 注册表名 -> 引擎的映射
- 从配置加载表映射
- 运行时查询表所在引擎

### 3. 引擎自动选择器
**文件**: `internal/engine/selector.go`

选择策略：
- 查询涉及 Join -> 必须用 Doris（且所有表都在 Doris 中）
- 单表查询 -> 使用该表所在的引擎

### 4. 扩展翻译器接口
**修改**: `pkg/driver/translator.go`

添加方法：
```go
TranslateV2(universal *UniversalQueryRequestV2) (*QueryRequest, error)
```

### 5. Doris 翻译器 V2（支持 Join）
**修改**: `internal/translator/doris/doris_translator.go`

新增 `TranslateV2` 方法，支持构建带 JOIN 的 SQL。

### 6. Elasticsearch 翻译器 V2
**修改**: `internal/translator/elasticsearch/es_translator.go`

新增 `TranslateV2` 方法（不支持 Join）。

### 7. 配置扩展
**修改**: `internal/config/config.go`

添加 metadata 配置段：
```go
type Config struct {
    // ... 现有
    Metadata MetadataConfig `mapstructure:"metadata"`
}

type MetadataConfig struct {
    Tables map[string]string `mapstructure:"tables"`
}
```

**修改**: `configs/config.yaml`

添加表映射配置。

### 8. 服务初始化
**修改**: `cmd/server/main.go`

初始化：
- TableRegistry
- EngineSelector

### 9. V2 API 处理器
**文件**: `internal/api/universal_handler_v2.go`

功能：
- 接收 V2 请求（无 engine）
- 选择引擎
- 获取翻译器并翻译
- 执行查询

### 10. 注册 V2 路由
**修改**: `internal/api/router.go`

添加: `POST /api/v2/universal-query`

## 文件清单

| 文件路径 | 操作 | 说明 |
|---------|------|------|
| pkg/driver/universal_v2.go | 新增 | V2 查询结构 |
| internal/metadata/registry.go | 新增 | 表元数据管理 |
| internal/engine/selector.go | 新增 | 引擎选择器 |
| internal/api/universal_handler_v2.go | 新增 | V2 API 处理器 |
| pkg/driver/translator.go | 修改 | 扩展接口 |
| internal/translator/doris/doris_translator.go | 修改 | 添加 V2 支持 |
| internal/translator/elasticsearch/es_translator.go | 修改 | 添加 V2 支持 |
| internal/translator/translator.go | 修改 | V2 翻译器获取 |
| internal/config/config.go | 修改 | 添加 metadata 配置 |
| configs/config.yaml | 修改 | 添加表映射配置 |
| cmd/server/main.go | 修改 | 初始化组件 |
| internal/api/router.go | 修改 | 添加 V2 路由 |

## V2 API 使用示例

**单表查询（自动选引擎）**：
```json
{
  "from": {"table": "users"},
  "select": [{"field": "id"}, {"field": "name"}],
  "filters": [{"field": "age", "operator": "gt", "value": 18}],
  "limit": 10
}
```

**Join 查询（自动用 Doris）**：
```json
{
  "from": {"table": "users", "alias": "u"},
  "joins": [
    {
      "type": "inner",
      "table": {"table": "orders", "alias": "o"},
      "on": [{"left": "u.id", "right": "o.user_id"}]
    }
  ],
  "select": [
    {"field": "u.id", "alias": "user_id"},
    {"field": "u.name", "alias": "user_name"},
    {"field": "o.id", "alias": "order_id"}
  ],
  "filters": [{"field": "u.age", "operator": "gt", "value": 18}],
  "limit": 10
}
```
