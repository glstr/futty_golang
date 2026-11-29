# RD004 本地图片元信息管理 - 技术设计文档（Tech Design）

> 前置阅读：[requirement.md](./requirement.md)（含完整 DDL 与请求/响应表）  
> 配套：[progress.md](./progress.md) · [test-cases.md](./test-cases.md)  
> 状态：`历史补齐`（从 requirement §5～§7 迁出摘要；细节以 PRD 为准）

---

## 1. 技术卡片

| 字段 | 内容 |
|------|------|
| 对应 RD | RD004 |
| 范围 | 建表 `local_picture_metadata` + 导入/列表两接口 |
| 当前状态 | 文档历史补齐 |

---

## 2. 需求映射

| PRD F | 功能 | 落点 |
|-------|------|------|
| F01 | 建表 | MySQL `local_picture_metadata`（DDL 见 requirement §6.1） |
| F02 | 导入目录元信息 | `POST /snow/import_picture_metadata` |
| F03 | 拉取列表 | `GET /snow/get_picture_list` |
| F04 | 导入幂等与统计 | UPSERT + `{inserted,updated,skipped,errors}` |
| F05 | `access_url` 构造 | 扫描时按相对路径拼静态访问地址 |
| F06 | `address_info` 预留 | 字段先建，内容后续迭代 |

---

## 3. 系统架构

```text
HTTP
  GET  /snow/get_picture_list         → handler → LocalPictureService.List → Repo → MySQL
  POST /snow/import_picture_metadata  → handler → LocalPictureService.Import
                                            → Walk data/picture → 解析属性 → UPSERT
```

分层对齐本仓库 handler / service / repo；启动时可 `CREATE TABLE IF NOT EXISTS` 兜底。

---

## 4. 技术方案说明

- 默扫路径：`data/picture/`（可配 `scan_path` / `recursive` / `force_rescan`）
- 解析：size / mtime / MIME / MD5 / 宽高；坏图记入 `errors[]` 不中断整批
- 幂等：以 `file_path`（或 md5）唯一键 UPSERT
- 详细字段与 DDL：**以 requirement.md §6 为准**，本文件不重复粘贴整表

---

## 5. 接口协议说明

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/snow/get_picture_list` | 分页 + keyword/ext/order_by；CommonResponse + list |
| POST | `/snow/import_picture_metadata` | 扫描导入；返回 total/inserted/updated/skipped/errors |

请求/响应字段表见 requirement §5.1 / §5.2。

---

## 6. 变更记录

| 日期 | 说明 |
|------|------|
| 2026-11-14 | 历史补齐 tech-design（摘要；细节链回 PRD） |
