# OLAP Gateway

支持多种 OLAP 查询引擎的接入服务，提供统一的查询接口，屏蔽底层引擎差异。

**核心特性：**
- 🤖 **引擎自动选择** - 无需指定引擎，系统根据表映射自动选择
- 🔗 **Join 查询支持** - 支持多表 Join 查询（Doris 引擎）
- 🎯 **通用查询接口** - 使用统一的查询语法，无需学习多种查询语言
- 🔄 **可扩展架构** - 易于接入新的查询引擎

## 支持的引擎

- **Doris** - 通过 MySQL 协议连接（支持 Join 查询）
- **Elasticsearch** - 通过 REST API 连接（仅支持单表查询）

## 快速开始

### 方式一：使用 Docker 启动引擎

```bash
# 启动 Elasticsearch 和 Doris（推荐）
docker-compose -f docker-compose-simple.yml up -d

# 或启动完整版本（FE + BE 分离）
docker-compose up -d

# 查看服务状态
docker-compose -f docker-compose-simple.yml ps

# 查看日志
docker-compose -f docker-compose-simple.yml logs -f
```

### 方式二：本地部署引擎

请参考官方文档安装 Doris 和 Elasticsearch。

### 1. 配置引擎和表映射

编辑 `configs/config.yaml` 文件：

```yaml
server:
  port: 8080
  mode: debug

engines:
  doris:
    host: localhost
    port: 9030
    user: root
    password: ""
    database: default
    max_open_conns: 10
    max_idle_conns: 5

  elasticsearch:
    addresses:
      - "http://localhost:9200"
    username: ""
    password: ""
    sniff: false

# 表与引擎的映射配置 - 用于自动选择引擎
metadata:
  tables:
    # Doris 中的表
    user: "doris"
    order: "doris"
    order_item: "doris"
    # Elasticsearch 中的索引
    product: "elasticsearch"
    access_log: "elasticsearch"
```

### 2. 启动服务

```bash
go mod tidy
go run cmd/server/main.go
```

## 验证引擎

### 验证 Elasticsearch

```bash
curl http://localhost:9200
```

### 验证 Doris

Doris Web UI: http://localhost:8030
- 默认账号: root
- 默认密码: (空)

MySQL 客户端连接:
```bash
mysql -h 127.0.0.1 -P 9030 -u root
```

## API 接口

### 通用查询接口

**POST /api/query**

#### 单表查询示例

```json
{
  "from": {
    "table": "user"
  },
  "select": [
    {"field": "id"},
    {"field": "name"},
    {"field": "age"}
  ],
  "filters": [
    {"field": "age", "operator": "gt", "value": 18},
    {"field": "status", "operator": "eq", "value": "active"}
  ],
  "order_by": [
    {"field": "created_at", "desc": true}
  ],
  "limit": 10,
  "offset": 0
}
```

#### Join 查询示例

```json
{
  "from": {
    "table": "user",
    "alias": "u"
  },
  "joins": [
    {
      "type": "inner",
      "table": {
        "table": "order",
        "alias": "o"
      },
      "on": [
        {"left": "u.id", "right": "o.user_id"}
      ]
    }
  ],
  "select": [
    {"field": "u.id", "alias": "user_id"},
    {"field": "u.name", "alias": "user_name"},
    {"field": "o.id", "alias": "order_id"},
    {"field": "o.amount", "alias": "order_amount"}
  ],
  "filters": [
    {"field": "u.age", "operator": "gt", "value": 18}
  ],
  "order_by": [
    {"field": "o.created_at", "desc": true}
  ],
  "limit": 10
}
```

**注意：** Join 查询仅支持 Doris 引擎，所有参与 Join 的表必须配置在 Doris 中。

#### 请求字段说明

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `from` | Object | 是 | 主表信息 |
| `from.table` | String | 是 | 表名或索引名 |
| `from.alias` | String | 否 | 表别名（用于 Join） |
| `joins` | Array | 否 | Join 表列表 |
| `joins[].type` | String | 否 | Join 类型：inner/left/right |
| `joins[].table` | Object | 是 | 被 Join 的表 |
| `joins[].on` | Array | 是 | Join 条件 |
| `select` | Array | 是 | 选择字段列表 |
| `select[].field` | String | 是 | 字段名（可含表别名前缀） |
| `select[].alias` | String | 否 | 结果别名 |
| `filters` | Array | 否 | 过滤条件列表 |
| `filters[].field` | String | 是 | 字段名 |
| `filters[].operator` | String | 是 | 操作符（见下方列表） |
| `filters[].value` | Any | 是 | 过滤值 |
| `order_by` | Array | 否 | 排序条件列表 |
| `order_by[].field` | String | 是 | 排序字段 |
| `order_by[].desc` | Boolean | 否 | 是否降序（默认 false） |
| `limit` | Integer | 否 | 返回行数限制 |
| `offset` | Integer | 否 | 偏移量 |

#### 支持的过滤操作符

| 操作符 | 说明 | 示例 |
|--------|------|------|
| `eq` | 等于 | `{"field": "age", "operator": "eq", "value": 18}` |
| `ne` | 不等于 | `{"field": "status", "operator": "ne", "value": "deleted"}` |
| `gt` | 大于 | `{"field": "age", "operator": "gt", "value": 18}` |
| `ge` | 大于等于 | `{"field": "age", "operator": "ge", "value": 18}` |
| `lt` | 小于 | `{"field": "age", "operator": "lt", "value": 60}` |
| `le` | 小于等于 | `{"field": "age", "operator": "le", "value": 60}` |
| `in` | 包含在列表中 | `{"field": "id", "operator": "in", "value": [1, 2, 3]}` |
| `not_in` | 不包含在列表中 | `{"field": "id", "operator": "not_in", "value": [1, 2, 3]}` |
| `like` | 模糊匹配 | `{"field": "name", "operator": "like", "value": "张%"}` |
| `is_null` | 为空 | `{"field": "deleted_at", "operator": "is_null", "value": null}` |
| `is_not_null` | 不为空 | `{"field": "deleted_at", "operator": "is_not_null", "value": null}` |
| `between` | 范围 | `{"field": "age", "operator": "between", "value": [18, 60]}` |

#### 响应格式

```json
{
  "success": true,
  "data": {
    "columns": ["user_id", "user_name", "order_id", "order_amount"],
    "rows": [
      [1, "张三", 1001, 99.50],
      [2, "李四", 1002, 150.00]
    ],
    "count": 2,
    "took": "500ms"
  },
  "engine": "doris",
  "took_ms": 500
}
```

### 健康检查接口

**GET /api/health**

返回各引擎的健康状态。

```json
{
  "status": "healthy",
  "engines": {
    "doris": "healthy",
    "elasticsearch": "healthy"
  },
  "uptime": "0s"
}
```

## 查询流程

1. **接收查询请求** - API 层接收通用查询请求
2. **自动选择引擎** - EngineSelector 根据表映射选择合适的引擎
3. **翻译查询** - QueryTranslator 将通用查询翻译为引擎特定的查询（SQL 或 DSL）
4. **执行查询** - 调用对应引擎执行查询
5. **返回结果** - 统一格式返回查询结果

## 引擎选择规则

- **有 Join 查询** → 必须使用 Doris，且所有表必须在 Doris 中
- **单表查询** → 使用该表配置的引擎

## 项目结构

```
olap-gateway/
├── cmd/
│   └── server/         # 服务入口
├── configs/             # 配置文件
├── internal/
│   ├── api/            # HTTP API 层
│   ├── config/         # 配置管理
│   ├── engine/         # 引擎适配器
│   │   ├── doris/
│   │   └── elasticsearch/
│   ├── metadata/       # 表注册表
│   ├── model/          # 数据模型
│   └── translator/     # 查询翻译器
│       ├── doris/
│       └── elasticsearch/
└── pkg/
    └── driver/         # 引擎驱动接口
```
