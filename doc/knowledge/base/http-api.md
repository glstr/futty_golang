# HTTP API 接口文档

所有接口均挂在 Gin HTTP Server 下，统一前缀无（直接以 `/snow/...` 暴露）。  
CORS 已默认允许所有来源、常用方法和请求头。

## 1. 通用响应格式

所有 JSON 响应均包含以下公共字段（CommonResponse）：

| 字段 | 类型 | 说明 |
|------|------|------|
| error_code | int32 | 错误码，0 表示成功 |
| error_msg | string | 错误消息，success 表示成功 |
| request_id | int64 | 请求追踪 ID（Logid） |

完整响应体示例：

```json
{
  "error_code": 0,
  "error_msg": "success",
  "request_id": 1234567890,
  "...其他业务字段..."
}
```

**错误码映射（来自 errcode.go）**：

| error | error_code | 含义 |
|------|-----------|------|
| nil | 0 | success |
| ErrParamInvalid | 400 | 参数错误 |
| service.ErrNotFound | 404 | 资源未找到 |
| 其他未映射 | 500 | internal error |

## 2. 接口列表

### 2.1 命令服务

| 接口 | 方法 | 路径 | 说明 |
|------|------|------|------|
| Cmd | POST | /snow/cmdservice/cmd | 执行命令服务（CmdService） |

### 2.2 文件服务

| 接口 | 方法 | 路径 | 说明 |
|------|------|------|------|
| Upload | POST | /snow/file/upload | 文件上传 |
| Download | POST | /snow/file/download | 文件下载 |

### 2.3 媒体/素材服务

| 接口 | 方法 | 路径 | 说明 |
|------|------|------|------|
| GetVideo | GET | /snow/get_video | 获取单个视频资源 |
| GetVideoList | GET | /snow/get_video_list | 获取视频列表 |
| GetMaterialList | GET | /snow/get_material_list | 获取素材（卡片）列表 |

GetMaterialList 响应示例：

```json
{
  "error_code": 0,
  "error_msg": "success",
  "request_id": 123,
  "material_list": [
    {
      "id": 1,
      "imageUrl": "https://...",
      "title": "抽象流体背景",
      "description": "充满动感的蓝色流体渐变背景",
      "author": "DesignMaster",
      "date": "2025-01-01"
    }
  ]
}
```

### 2.4 调试服务

| 接口 | 方法 | 路径 | 说明 |
|------|------|------|------|
| Debug | POST | /snow/debug | 通用调试入口（service/method 分发） |

请求体：
```json
{
  "service": "sql_service",
  "method": "insert_post"
}
```

### 2.5 聊天服务（LLM）

| 接口 | 方法 | 路径 | 说明 |
|------|------|------|------|
| Chat | POST | /snow/chat | 与大模型对话（当前默认 gemini_service） |

请求体：
```json
{
  "service": "gemini_service",
  "message": "你好"
}
```

响应体：
```json
{
  "error_code": 0,
  "error_msg": "success",
  "request_id": 123,
  "response": "你好！我是 Gemini。"
}
```

### 2.6 网络路由工具

| 接口 | 方法 | 路径 | 说明 |
|------|------|------|------|
| TraceRouter | POST | /snow/router/trace | 执行路由追踪（traceroute） |
| GetRouterInfo | POST | /snow/router/get | 获取路由信息/IP 归属地 |

## 3. 中间件

### 3.1 CORS（httpserver/server.go）

- AllowAllOrigins: true
- Methods: GET/POST/PUT/DELETE/OPTIONS/PATCH
- AllowHeaders: Origin/Content-Type/Content-Length/Accept-Encoding/X-CSRF-Token/Authorization/accept/origin/Cache-Control/X-Requested-With
- ExposeHeaders: Content-Length
- AllowCredentials: true

## 4. 请求上下文与日志

每个 Handler 的标准写法（以 ChatHandler 为例）：

1. `ctx := context.GetContext()` 从对象池获取上下文（含 Logid + LogBuffer）
2. 设置 `res.CommonResponse.RequestId = ctx.Logid`
3. 所有过程日志写入 `ctx.LogBuffer`
4. defer 中通过 `views.GetErrInfoFromErr(err)` 生成 error_code/error_msg
5. defer 中 `logger.Notice(ctx.LogBuffer.String())` 打聚合日志
6. defer 中 `context.PutContext(ctx)` 归还上下文到对象池
