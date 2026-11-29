# debug 子领域概览

## 1. 子领域名称

通用调试服务

## 2. 功能说明

提供一个通用的 service + method 分发调试入口，方便在开发环境快速测试某个服务的某个方法。

- **DebugService 接口**：`Do(method string) (interface{}, error)`
- **serviceMap 注册机制**：`map[string]DebugService`，通过 `GetDebugService(service)` 查找
- **预置 SqlService**：对应 service="sql_service"，Do 方法会 Insert 一条 Post 记录到 MySQL post_record 表用于验证链路
- **Handler DebugHandler**：统一入口 /snow/debug
  - 解析请求：`{service, method}`
  - 调用 service.Do(method)
  - 返回 res.Data 字段

## 3. 外部边界

### 3.1 上游依赖

| 依赖项 | 提供方 | 说明 |
|-------|-------|------|
| MySQL | global.GCliResource.SqlDB | sql_service 会真实写入 post_record |

### 3.2 下游调用方

| 调用方 | 调用内容 | 说明 |
|-------|---------|------|
| 运维 / 开发手动调用 | curl /snow/debug | 通用调试入口 |

## 4. 核心流程

1. POST /snow/debug {"service":"sql_service","method":"insert_post"}
2. DebugHandler 用 GetDebugService(service) 找到 DebugService
3. srv.Do(method) → SqlService.Do("insert_post")
   - repo.NewPostRepoSql(db).Insert(&post)
   - 返回 "success"
4. 把返回值赋给 res.Data，包装 CommonResponse 返回

## 5. 数据模型

请求：
```json
{ "service": "sql_service", "method": "insert_post" }
```

响应：
```json
{ "error_code": 0, "error_msg": "success", "data": "success" }
```

## 6. 接口列表

| 接口 | 方法 | 路径 | 说明 |
|------|------|------|------|
| DebugHandler | POST | /snow/debug | 通用调试入口（service+method 分发） |
