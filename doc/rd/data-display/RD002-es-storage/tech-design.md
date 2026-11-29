# RD002 ES 存储页面 - 技术设计文档（Tech Design）

> 前置阅读：[requirement.md](./requirement.md)  
> 配套：[progress.md](./progress.md) · [test-cases.md](./test-cases.md)  
> 状态：`历史补齐`（从 requirement「技术方案」迁出）

---

## 1. 技术卡片

| 字段 | 内容 |
|------|------|
| 对应 RD | RD002 |
| 当前状态 | 已上线 / 文档历史补齐 |

---

## 2. 需求映射

| PRD F | 功能 | 落点 |
|-------|------|------|
| F01 | Kibana 嵌入页面 | ESStorage.tsx iframe |
| F02 | 导航入口 | Navbar → `/tools/es-storage` |
| F03 | ES Client 写入 | `WriteDoc` |
| F04 | ES Client 读取 | `GetDoc` |
| F05 | ES Client 搜索 | `Search` |

---

## 3. 系统架构

```text
Navbar「ES 存储」→ /tools/es-storage → iframe Kibana
Golang ESClient（WriteDoc / GetDoc / Search）→ Elasticsearch
```

---

## 4. 技术方案说明

### 前端
- ESStorage.tsx：iframe，`src = VITE_KIBANA_BASE_URL + /app`
- App.tsx 路由 `/tools/es-storage`；Navbar 下拉入口

### 后端
- ES Client 封装（历史路径曾为 `rpc/es`；现行请对齐 `back_end/infra` 下 ES 客户端）
- 驱动：`elastic/go-elasticsearch`（以仓库实际依赖为准）

---

## 5. 接口协议

本 RD 前端页面对外主要是 Kibana 嵌入；Golang 侧暴露 Client API（非必须 HTTP）：

| API | 签名 | 说明 |
|-----|------|------|
| WriteDoc | `(index, doc) error` | 写入文档 |
| GetDoc | `(index, id, doc) error` | 按 ID 读取 |
| Search | `(index, query, res) error` | 搜索 |

---

## 6. 变更记录

| 日期 | 说明 |
|------|------|
| 2026-11-14 | 历史补齐 tech-design |
