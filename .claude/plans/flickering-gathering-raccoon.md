# 通用查询条件实现方案

## Context

该项目是一个 OLAP Gateway，当前支持 Doris 和 Elasticsearch 两种查询引擎。但目前的查询接口是引擎定制化的：
- Doris 需要传入 SQL
- Elasticsearch 需要传入 Index + DSL

这需要调用方了解底层引擎细节。我们需要设计一套通用查询条件，对外屏蔽底层查询引擎细节，内部解析通用入参，按策略转换适配不同引擎的查询。

## 架构设计

```
┌─────────────────────────────────────────────────────────────┐
│                 Universal Query API                         │
│            (POST /api/v1/universal-query)                   │
└────────────────────────┬────────────────────────────────────┘
                         │
         ┌───────────────┴───────────────┐
         │                               │
         ▼                               ▼
┌──────────────────┐        ┌───────────────────┐
│  Doris Translator│        │  ES Translator    │
│  (SQL Builder)   │        │  (DSL Builder)    │
└────────┬─────────┘        └─────────┬─────────┘
         │                            │
         ▼                            ▼
┌──────────────────┐        ┌───────────────────┐
│  Doris Engine    │        │  ES Engine        │
└──────────────────┘        └───────────────────┘
```

## 实现计划

### 1. 定义通用查询数据结构
**文件**: `pkg/driver/universal.go`

定义：
- `UniversalQueryRequest`: 通用查询请求
- `Filter`: 过滤条件
- `FilterOp`: 过滤操作符 (eq, ne, gt, ge, lt, le, in, not_in, like, is_null, is_not_null, between)
- `Order`: 排序条件

### 2. 定义翻译器接口
**文件**: `pkg/driver/translator.go`

```go
type QueryTranslator interface {
    Translate(universal *UniversalQueryRequest) (*QueryRequest, error)
}
```

### 3. 实现 Doris 翻译器
**文件**: `internal/translator/doris/doris_translator.go`

功能：
- 将通用查询转换为 Doris SQL
- 支持 SELECT, WHERE, ORDER BY, LIMIT 子句构建

### 4. 实现 Elasticsearch 翻译器
**文件**: `internal/translator/elasticsearch/es_translator.go`

功能：
- 将通用查询转换为 Elasticsearch DSL
- 支持 _source, query(bool), sort, size/from 构建

### 5. 实现翻译器工厂
**文件**: `internal/translator/translator.go`

根据引擎名称返回对应翻译器。

### 6. 新增通用查询 API 处理器
**文件**: `internal/api/universal_handler.go`

- 接收通用查询请求
- 获取翻译器并翻译
- 调用引擎执行查询

### 7. 注册新路由
**修改**: `internal/api/router.go`

添加: `POST /api/v1/universal-query`

## 关键文件

| 文件路径 | 操作 | 说明 |
|---------|------|------|
| pkg/driver/universal.go | 新增 | 通用查询数据结构 |
| pkg/driver/translator.go | 新增 | 翻译器接口 |
| internal/translator/translator.go | 新增 | 翻译器工厂 |
| internal/translator/doris/doris_translator.go | 新增 | Doris 翻译器 |
| internal/translator/elasticsearch/es_translator.go | 新增 | ES 翻译器 |
| internal/api/universal_handler.go | 新增 | 新 API 处理器 |
| internal/api/router.go | 修改 | 添加新路由 |

## 验证

- 使用 Doris 引擎测试通用查询
- 使用 Elasticsearch 引擎测试通用查询
- 验证原有的 `/api/v1/query` 接口仍然正常工作
