# RD028 个人博客 - 技术设计文档（Tech Design）

> 文档类型：**技术设计文档 (Tech Design)**  
> 前置阅读：[requirement.md](./requirement.md)。范围不超过 PRD §2.3。  
> 状态标签：`草稿`

---

## 1. 技术卡片（TL;DR）

| 字段 | 内容 |
|------|------|
| 对应 RD | RD028 |
| 设计文档名称 | 个人博客技术设计 |
| 技术负责人 | 待定 |
| 创建日期 | 2026-11-18 |
| 版本号 | v0.1 |
| 当前状态 | `草稿` |
| **涉及端** | 后端 Go / 前端 React+TS |
| **涉及存储** | MySQL |
| **新增外部依赖** | 前端 TipTap（`@tiptap/react` + starter-kit） |
| **预估工期** | 后端 3～4 人日 + 前端 4～5 人日 + 联调 1 人日 |

响应格式沿用 `CommonResponse`：`error_code`、`error_msg`、`request_id`。

---

## 2. 需求映射（WHAT → HOW）

| PRD F | 功能名称 | 对应章节 | 落点 |
|-------|---------|---------|------|
| F01 | 作品墙入口 | §6 | `Profile.tsx`；`App.tsx` `/blog*` |
| F02 | 文章列表 | §4 API-01 | `GET /snow/blog/list`；`BlogList` |
| F03 | 编辑 + 自动保存 | §4 API-02 | `POST /snow/blog/save`；TipTap `BlogEditor` |
| F04 | 发布/下架/预览 | §4 API-03/04 | publish/unpublish；前端预览态 |
| F05 | 阅读页 | §4 API-05 + FE | `BlogRead` + TOC/排版 CSS |
| F06 | 修订历史 | §4 API-06/07 | revisions + restore |
| F07 | 阅读记录 | §4 API-08/09 | reading_history |
| F08 | 浏览数据 | §4 API-10/11 | view + stats |
| F09 | 飞书文档对齐编辑 | §6 + FE | TipTap 扩展集 + `/` 菜单 + Markdown input rules；`blogContent.docToHTML` 渲染对齐 |

---

## 3. 整体架构

```
作品墙 Profile (/)
        │ 入口「个人博客」
        ▼
前端 /blog  /blog/:id  /blog/new  /blog/:id/edit  /blog/history
        │
        ▼
Gin :8882  /snow/blog/*
  ├─ open(OptionalLogin): list/detail/view/reading_history
  └─ auth(RequireLogin): save/publish/unpublish/delete/revisions/restore/stats
        │
        ▼
MySQL: blog_post / blog_post_revision / blog_reading_history / blog_view_daily
```

### 3.2 选型

| # | 选型点 | 采用 | 理由 |
|---|--------|------|------|
| 1 | 编辑器 | TipTap + 飞书常用扩展 | `/` 与 Markdown 对齐飞书；JSON 可存 |
| 2 | 正文存储 | `content_json` MEDIUMTEXT | TipTap doc JSON（F09 扩展节点兼容存盘） |
| 3 | 权限 | 作者 == `author_id` | 单作者个人博客 |
| 4 | 修订上限 | 每帖保留 30 | 控存储 |
| 5 | 匿名阅读 | `device_key` | 未登录可继续读 |
| 6 | 飞书块子集 | 自研 SlashMenu + TipTap extensions | 不做多维表/画板；表格/任务/高亮/图 URL 足够 |

### 3.3 F09 前端扩展清单

| 能力 | 包 / 实现 |
|------|-----------|
| 下划线 / 链接 / 高亮 / 图片 | `@tiptap/extension-underline` / `link` / `highlight` / `image` |
| 任务列表 | `@tiptap/extension-task-list` + `task-item` |
| 表格 | `@tiptap/extension-table` + row/cell/header |
| Placeholder | `@tiptap/extension-placeholder`（「输入 / 插入内容…」） |
| `/` 菜单 | `BlogSlashMenu`：监听文档变化，匹配 `/` 查询词并插入块 |
| 阅读渲染 | 扩展 `docToHTML`：taskItem、table、image、highlight、underline、strike、link |

---

## 4. 接口设计（HTTP API）

路径前缀 `/snow/blog/`。

### 4.1 接口总表

| 编号 | 方法 | 路径 | 登录 | F | 说明 |
|------|------|------|------|---|------|
| API-01 | GET | `/snow/blog/list` | 可选 | F02 | 访客仅 published；作者含草稿 |
| API-02 | POST | `/snow/blog/save` | ✅ | F03/F06 | 创建或更新 + 写修订 |
| API-03 | POST | `/snow/blog/publish` | ✅ | F04 | id |
| API-04 | POST | `/snow/blog/unpublish` | ✅ | F04 | id |
| API-05 | GET | `/snow/blog/detail` | 可选 | F05 | query id；草稿仅作者 |
| API-06 | GET | `/snow/blog/revisions` | ✅ | F06 | query id |
| API-07 | POST | `/snow/blog/restore` | ✅ | F06 | id + revision_id |
| API-08 | GET | `/snow/blog/reading_history` | 可选 | F07 | user 或 device_key |
| API-09 | POST | `/snow/blog/reading_history` | 可选 | F07 | 上报进度 |
| API-10 | POST | `/snow/blog/view` | 可选 | F08 | 上报浏览 |
| API-11 | GET | `/snow/blog/stats` | ✅ | F08 | 作者看 PV/UV |
| API-12 | POST | `/snow/blog/delete` | ✅ | F06 外 | 软删 |

### 4.2 关键结构（摘要）

**Post 对象：** `id, slug, title, subtitle, cover_url, content_json, status, published_at, word_count, read_minutes, pv, is_author, updated_at, created_at`

**Save 请求：** `id?, title, subtitle, cover_url, content_json`

**Reading history 上报：** `post_id, progress_pct, device_key?`

**View 上报：** `post_id, device_key?`

---

## 5. 数据模型

### 5.1 `blog_post`

| 列 | 类型 | 说明 |
|----|------|------|
| id | BIGINT PK AI | |
| author_id | BIGINT | 作者账号 |
| slug | VARCHAR(128) | 可选，默认同 id 字符串 |
| title | VARCHAR(120) | |
| subtitle | VARCHAR(200) | |
| cover_url | VARCHAR(512) | |
| content_json | MEDIUMTEXT | TipTap JSON |
| status | TINYINT | 0 draft / 1 published |
| published_at | BIGINT | ms，0 表示未发布 |
| word_count | INT | |
| pv | BIGINT | 累计 |
| content_hash | CHAR(64) | 修订去重 |
| created_at / updated_at / deleted_at | BIGINT | |

### 5.2 `blog_post_revision`

`id, post_id, revision_no, title, subtitle, cover_url, content_json, content_hash, created_at`

### 5.3 `blog_reading_history`

`id, user_id, device_key, post_id, progress_pct, last_read_at`；唯一键按 (user_id, post_id) 或 (device_key, post_id) 策略 UPSERT。

### 5.4 `blog_view_daily`

`post_id, day(YYYYMMDD), pv, uv` PK `(post_id, day)`。

另可用辅助表或同请求内对「今日已计 UV」用内存/表去重；MVP 用 `blog_view_fingerprint`：`post_id, day, fingerprint`（user:id 或 device:key）唯一。

---

## 6. 前端落点

| 路径 | 组件 |
|------|------|
| `/blog` | `BlogList.tsx` |
| `/blog/history` | `BlogReadingHistory.tsx` |
| `/blog/new` `/blog/:id/edit` | `BlogEditor.tsx` |
| `/blog/:id` | `BlogRead.tsx` |

样式：`Blog.css` — Medium 单栏阅读；编辑页状态条。

---

## 7～10. 安全 / 风险 / 测试要点

- 非作者 save/publish/unpublish/delete/revisions/restore/stats → 参数或权限错误。
- 草稿 detail：非作者 → 不可见。
- 修订截断 30；content_hash 相同跳过新修订。

---

## 11. 任务拆解

| 任务 | 交付物 |
|------|--------|
| T1 | RD 四件套 |
| T2 | 四表 DDL + InitSchema + sql dump |
| T3 | repo/service/handler + router |
| T4 | api.ts + Blog 页面 + TipTap |
| T5 | Profile 入口 + 路由 |
| T6 | 自测勾 progress / test-cases |
| T7 | F09 TipTap 扩展 + SlashMenu + 阅读渲染 | BlogEditor / blogContent / Blog.css |

---

## 12. 参考链接

- Ghost Admin 发布态机；Medium 阅读页；少数派 TOC/封面
- 飞书文档：`/` 快速插入、Markdown、列表/代码块/任务
- 本仓库 RD010 公式墙（作品墙入口模式）

---

## 变更记录

| 日期 | 版本 | 修改人 | 变更说明 |
|------|------|--------|----------|
| 2026-11-18 | v0.1 | 待定 | 初始创建 |
| 2026-11-18 | v0.2 | 待定 | F09 飞书对齐：扩展清单与 SlashMenu |
