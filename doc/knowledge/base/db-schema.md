# 数据库表结构

## 1. 数据库连接配置

配置位置：`conf/snow.conf` → `SqlConf` 结构（global/config.go）

字段：

| 字段 | 类型 | 说明 |
|------|------|------|
| Host | string | MySQL 主机 |
| Port | string | 端口，默认 3306 |
| DBName | string | 数据库名 |
| User | string | 用户名 |
| Password | string | 密码 |

连接 DSN 格式：
```
user:password@tcp(host:port)/dbname
```

## 2. 支持的数据库类型

| 类型常量 | 驱动 | 说明 |
|---------|------|------|
| MysqlDBType = "mysql" | github.com/go-sql-driver/mysql | MySQL 5.x/8.x |
| CockroachDBType = "cockroach" | pgx | CockroachDB (PostgreSQL 协议) |

连接池默认参数：

| 参数 | 默认值 | 代码位置 |
|------|-------|---------|
| ConnMaxLifetime | 3 分钟 | sqldb.InitMysql |
| MaxOpenConns | 10 | sqldb.InitMysql |
| MaxIdleConns | 10 | sqldb.InitMysql |

## 3. 表结构清单

### 3.1 post_record（帖子/资源记录）

来源代码：back_end/repo/video.go 注释 + Post 结构

**建表 SQL（MySQL）**：

```sql
CREATE TABLE post_record(
    id            VARCHAR(1024)  NOT NULL COMMENT '主键ID',
    name          VARCHAR(255)   DEFAULT NULL COMMENT '名称',
    author        VARCHAR(255)   DEFAULT NULL COMMENT '作者',
    post_time_ms  BIGINT         DEFAULT NULL COMMENT '发布时间（毫秒时间戳）',
    description   VARCHAR(2048)  DEFAULT NULL COMMENT '描述',
    resource_path VARCHAR(4096)  DEFAULT NULL COMMENT '资源文件路径',
    PRIMARY KEY (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb3;
```

**Go 结构体映射（struct tag: `sql_tag:"..."`）**：

```go
type Post struct {
    ID           string `sql_tag:"id"`
    Name         string `sql_tag:"name"`
    Author       string `sql_tag:"author"`
    PostTimeMs   int64  `sql_tag:"post_time_ms"`
    Description  string `sql_tag:"description"`
    ResourcePath string `sql_tag:"resource_path"`
}
```

**CRUD 操作封装**：PostRepo 接口

| 方法 | 说明 |
|------|------|
| Insert(p *Post) error | 插入一条 post 记录 |
| Get(condition map[string]interface{}) ([]*Post, error) | 按条件查询（AND 等值） |
| Update(update map[string]interface{}, condition map[string]interface{}) error | 按条件更新 |
| Del(condition map[string]interface{}) error | 按条件删除 |

## 4. ORM/SQL 机制（轻量自行实现）

项目没有使用 GORM，而是使用了自研的轻量映射 + RawSQL 构建。

### 4.1 Struct ↔ DB 列映射工具

- **StructToMapVal(input) → map[string]interface{}**：提取结构体每个带 `sql_tag` 的字段值（值类型），用于 Insert/Update 的 set 参数。
- **StructToMapPoint(input_ptr) → map[string]interface{}**：提取结构体每个带 `sql_tag` 的字段指针（指针类型），用于 Scan 到结构体。
- 映射规则：tag = `sql_tag:"列名"`，只处理可导出字段。

### 4.2 SQL Builder（SqlBuilder）

| 方法 | 生成 SQL | 占位符 |
|------|---------|-------|
| MakeInsertSql | `INSERT INTO tbl (k1,k2) VALUES (?,?)` | `?` |
| MakeQuerySql | `SELECT k1,k2 FROM tbl WHERE k1=? AND k2=?` | **注意：当前生成 `key?`，缺少 `=`，需留意** |
| MakeUpdateSql | `UPDATE tbl SET k1=?,k2=? WHERE k1=? AND k2=?` | WHERE 子句同样 `key?` 形式 |
| MakeDelSql | `DELETE FROM tbl WHERE k1=? AND k2=?` | WHERE 子句 `key?` 形式 |

⚠️ **已知风险**：MakeQuerySql/MakeUpdateSql/MakeDelSql 中 WHERE 条件拼接为 `key + "?"`，缺少 `=` 运算符，实际 WHERE 可能不生效。在正式使用前需要修复为 `key + " = ?"`。

## 5. 其他存储相关结构

### TraceData（路由追踪数据）

位于 repo/models/trace_data.go，用于内存/序列化存储：

```go
type TraceData struct {
    IP   string
    Data []byte
}
```

### 本地缓存 (rpc/localcache)

```go
type CacheService interface {
    Set(key string, value []byte) error
    Get(key string) ([]byte, error)
}
```

默认实现基于内存 map + RWMutex，默认大小 1024。  
错误码：`ErrCacheNotFound`。

## 6. 数据库配置初始化链路

```
main.go
  └─ tool.initModule()
       ├─ global.GConfig.Load(conf/snow.conf)   # 加载配置
       ├─ logger.InitLogger(LogOption{LogPath}) # 初始化日志
       └─ global.GCliResource.Init(&GConfig)
            └─ sqldb.GetDB(&DBOption{
                   Type: MysqlDBType,
                   Host/Port/DBName/User/Password
               })
                 └─ InitMysql → sql.Open("mysql", dsn)
                      └─ global.GCliResource.SqlDB = db
```

业务层通过 `global.GCliResource.SqlDB` 获取 *sql.DB 句柄。
