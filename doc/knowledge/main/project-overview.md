# 项目总体设计

## 1. 项目概述

Futty Golang 是一个全栈式的个人展示与工具服务平台，包含 Golang 后端服务与 React 前端 Snow World 两部分。提供个人主页、聊天、照片墙、世界地图、路由追踪、收益计算、素材展示、ES 存储等多种功能。

## 2. 整体功能

- 个人主页展示（首页、个人资料、关于）
- 多媒体展示（照片墙、世界地图、素材展示）
- 工具集（路由追踪、收益计算、ES 存储）
- AI 聊天（Gemini 大模型集成）
- 扩展存储（MySQL、Elasticsearch、Weaviate）

## 3. 整体架构

### 3.1 分层架构

```
前端 snow_world / content_hub
        │ HTTP JSON
application/<server>   （独立 Server：路由 / CORS / 中间件 / views）
        │
projects/<业务>/handler   流程编排
        │
projects/<业务>/service   业务逻辑
        │
projects/<业务>/repo      抽象业务对象存储
        │
infra/{db,cache,rpc,...}  基础设施
```

分包约束见 [code-packaging-spec.md](./code-packaging-spec.md)。

### 3.2 模块划分

仓库业务落盘只使用：`front_end`、`ios_app`、`back_end`、`scripts`、`sql`、`doc`、`data`。详见 [directory-structure-spec.md](./directory-structure-spec.md)。

| 模块 | 路径 | 说明 |
|------|------|------|
| Application | `back_end/application/snow_world` 等 | 每独立 Server 一目录 |
| Projects | `back_end/projects/<名>/{handler,service,repo}` | 每独立业务功能一目录；作品墙对齐 |
| Infra | `back_end/infra/` | db/cache/rpc/sqlkit + utils/logger/context/global |
| Data | `data/` | 静态数据文件（与 Go 仓储包区分） |
| 前端 | `front_end/snow_world/`、`content_hub/` | React + Vite |
| iOS | `ios_app/` | 原生 iOS |
| SQL / Scripts | `sql/`、`scripts/` | schema 与脚本 |
| Actions | `back_end/actions/` | CLI 启动 |

## 4. 领域间划分

- **domain/material** - 素材展示领域（素材 CRUD、搜索、列表）
- **domain/llm** - 大模型领域（聊天、模型调用、上下文管理）
- **domain/es** - ES 存储领域（文档写入、读取、搜索、Kibana 集成）

## 5. 核心流程

### 5.1 请求处理流程

1. 客户端请求到 `application/<server>` 路由
2. CORS / 参数校验 / 中间件
3. `projects/*/handler` 做流程编排（绑参、调 service、填响应）
4. `projects/*/service` 执行业务逻辑
5. service 经 `projects/*/repo` 与 `infra/{db,rpc,...}` 访问存储/三方
6. 返回 JSON；`infra/context` 归还，`infra/logger` 打日志

### 5.2 CLI 启动流程

1. 通过 `urfave/cli/v2` 解析命令行参数
2. 默认 Action 或 `httpserver` 子命令触发
3. 依次初始化：配置 -> 日志 -> 客户端资源 -> pprof
4. 启动 Gin HTTP Server (端口 8882)
5. pprof 调试端口 (8764) 后台监听

## 6. 服务部署

| 服务 | 端口 | 说明 |
|------|------|------|
| HTTP Server | 8882 | 业务 API 服务 |
| pprof | 8764 | Go 性能分析 |
| Kibana | 5601 | ES 可视化（外部依赖） |
| MySQL | 3306 | 关系型存储（外部依赖） |
| Elasticsearch | 9200 | 搜索存储（外部依赖） |
| Frontend Dev | 5173 | Vite 开发服务器 |
