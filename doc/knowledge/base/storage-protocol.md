# 存储协议与外部依赖

## 1. 外部依赖清单

| 依赖类型 | 组件 | 端口/地址 | Go 驱动/包 | 说明 |
|---------|------|-----------|------------|------|
| 关系型数据库 | MySQL | 127.0.0.1:3306 | github.com/go-sql-driver/mysql | 主数据库（snow） |
| 关系型数据库 | CockroachDB | 可配置 | pgx | 备用 PG 协议 |
| 搜索引擎 | Elasticsearch | 配置 URL (repo/db/es) | github.com/elastic/go-elasticsearch/v8 | 文档写入/读取/搜索 |
| 向量数据库 | Weaviate | 配置 URL/Schema (repo/db/weaviate) | — | 客户端接口已预留（空实现） |
| 消息队列 | MQ | repo/rpc/mq | — | 包已预留（空实现） |
| 大模型 | Google Gemini | 云端 API | google.golang.org/genai | 聊天接口 |
| 本地文件 | 上传/下载 | 由 file_server.go 处理 | os/io | 文件操作 |
| IP 属地库 | ip2region v4 | service/nettool/data/ip2region_v4.xdb | 本地加载 | IP → 地理位置 |
| 调试分析 | pprof | :8764 | net/http/pprof | 默认 goroutine 启动 |

## 2. 配置文件与协议

### 2.1 配置文件路径

`conf/snow.conf`（JSON 格式）

对应结构：`global.Config`（global/config.go）

```json
{
    "http_server_conf": {
        "server_addr": "",
        "debug_addr": ""
    },
    "sql_conf": {
        "host": "127.0.0.1",
        "Port": "3306",
        "db_name": "snow",
        "user": "snow",
        "password": "301025"
    },
    "log_conf": {
        "log_path": "log/rdguard_go.log"
    }
}
```

### 2.2 各客户端初始化位置

| 客户端 | 初始化函数 | 说明 |
|-------|-----------|------|
| 日志 | logger.InitLogger(*LogOption) | 基于 logrus，sync.Once 单例 |
| MySQL | global.GCliResource.Init → mysql.GetDB(DBOption) | 创建 *sql.DB 句柄 |
| ES | repo/db/es.InitESClient(*ESConfig) | 创建 go-elasticsearch/v8 客户端 |
| 上下文池 | context.init()（init） | sync.Pool 装载 Context（Logid + LogBuffer） |

## 3. Elasticsearch 协议（repo/db/es）

### 3.1 接口定义

```go
type ESClient interface {
    WriteDoc(index string, doc interface{}) error
    GetDoc(index string, id string, doc interface{}) error
    Search(index string, query interface{}, res interface{}) error
}
```

### 3.2 WriteDoc 协议

- HTTP 方法：ES Index API（由 go-elasticsearch 封装）
- 行为：写入后自动 `refresh=true`，立即可见
- 请求体：`doc` JSON 序列化
- 错误：ES 返回 IsError()，读取 body 并包装为 error

### 3.3 GetDoc 协议

- ES Get API：`GET /{index}/_doc/{id}`
- 返回解析：读取响应的 `_source` 字段，反序列化到 `doc`（指针）
- 空 _source 返回 error：`empty _source`

### 3.4 Search 协议

- ES Search API：`POST /{index}/_search`
- `query` 参数：DSL 结构（通常为 map[string]interface{}，或 struct）
- 返回解析：从 `hits.hits[]._source` 中拼接 JSON 数组，直接反序列化到切片类型 `res`。  
  ⚠️ 当前实现丢弃 `_id`、`_score`、`total` 等元信息。

## 4. 上下文与日志协议

### 4.1 Context 结构

```go
type Context struct {
    Logid     int64      // 全局随机请求 ID
    LogBuffer *LogBuffer // 聚合本次请求的所有日志
}
```

对象池：`sync.Pool`，`GetContext()` / `PutContext(ctx)`。

### 4.2 LogBuffer

- 聚合一条请求中的所有 WriteLog，最终在 Handler defer 中一次性 `logger.Notice` 打印。
- 请求 ID 也被赋值到 CommonResponse.RequestId，返回给前端用于问题追踪。

### 4.3 Logger 接口

```go
type Logger interface {
    Debug(format string, v ...interface{})
    Notice(format string, v ...interface{})
    Warn(format string, v ...interface{})
}
```

- 默认实现：NewLogrusLogger（logger/logruslogger.go）
- log_path 配置：log_conf.log_path（默认 log/rdguard_go.log）
- 未初始化时回退到标准库 `log.Printf`

## 5. 构建与部署协议

### 5.1 构建脚本

| 脚本 | 用途 |
|------|------|
| build_snow.sh | 构建 snow 二进制 |
| build.sh | 通用构建脚本 |
| start.sh | 启动脚本（nohup） |
| load.sh | 加载相关 |
| install_package.sh | 安装依赖包 |
| Dockerfile | 容器化部署 |

### 5.2 CLI 启动协议（main.go）

使用 github.com/urfave/cli/v2：

- `./snow` —— 默认启动 HTTP Server
- `./snow httpserver` —— 子命令启动 HTTP Server

完整命令结构：

```
snow
├── Action: actions.ActionHttpServer
└── Command "httpserver": actions.ActionHttpServer
```

actions.ActionHttpServer 内部流程：
1. initModule()：initConf → initLog → initClientResource → initPprof
2. httpserver.StartHttpServer()：Gin Default + CORS + LoadRouter，e.Run(":8882")

### 5.3 对外端口

| 端口 | 协议 | 说明 |
|------|------|------|
| 8882 | HTTP (Gin) | 业务 API 服务 |
| 8764 | HTTP (pprof) | Go 性能分析，goroutine 后台监听 |
| 5601 | HTTP (Kibana) | 前端 ES 存储页嵌入外部服务，可通过 VITE_KIBANA_BASE_URL 覆盖 |

## 6. 其他存储/缓存

### 6.1 本地内存缓存 (repo/cache/localcache)

```go
type CacheService interface {
    Set(key string, value []byte) error
    Get(key string) ([]byte, error)
}
```

- 默认实现：defaultCacheService（map + RWMutex，默认初始容量 1024）
- 错误：`ErrCacheNotFound`

### 6.2 LRU 缓存 (repo/cache)

包 `repo/cache` 包含 cache.go / lru.go（lru.go 当前内容为空，待后续补充实现）。

### 6.3 Weaviate (repo/db/weaviate)

接口与配置已预留，当前为无操作实现。

```go
type Config struct {
    URL    string
    Schema string
}
```

### 6.4 MQ (repo/rpc/mq)

包已创建，当前为空文件，等待后续实现。
