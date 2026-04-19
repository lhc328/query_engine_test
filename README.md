# OLAP Gateway

支持多种 OLAP 查询引擎的接入服务，提供统一的查询接口，屏蔽底层引擎差异。

## 支持的引擎

- **Doris** - 通过 MySQL 协议连接
- **Elasticsearch** - 通过 REST API 连接

## 快速开始

### 方式一：使用 Docker 启动引擎

```bash
# 启动 Elasticsearch 和 Doris（推荐）
docker-compose -f docker-compose-simple.yml up -d

# 或启动完整版本（FE + BE 分离）
docker-compose -f docker-compose.yml up -d

# 查看服务状态
docker-compose -f docker-compose-simple.yml ps

# 查看日志
docker-compose -f docker-compose-simple.yml logs -f
```

### 方式二：本地部署引擎

请参考官方文档安装 Doris 和 Elasticsearch。

### 1. 配置引擎

编辑 `configs/config.yaml` 文件，配置 Doris 和 Elasticsearch 的连接参数：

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

### 查询接口

**POST** `/api/v1/query`

#### Doris 查询示例

```json
{
  "engine": "doris",
  "sql": "SELECT * FROM table_name LIMIT 10"
}
```

#### Elasticsearch 查询示例

```json
{
  "engine": "elasticsearch",
  "index": "my_index",
  "dsl": {
    "query": {
      "match_all": {}
    },
    "size": 10
  }
}
```

### 健康检查接口

**GET** `/api/v1/health`

返回各引擎的健康状态。

## 项目结构

```
olap-gateway/
├── cmd/
│   └── server/           # 服务入口
├── configs/              # 配置文件
├── internal/
│   ├── api/              # HTTP API 层
│   ├── config/           # 配置管理
│   ├── engine/           # 引擎适配器
│   │   ├── doris/
│   │   └── elasticsearch/
│   └── model/            # 数据模型
└── pkg/
    └── driver/           # 引擎驱动接口
```
