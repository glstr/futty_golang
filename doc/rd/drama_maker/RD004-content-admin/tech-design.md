# RD024 内容后台 - 技术设计文档（Tech Design）

> 文档类型：**技术设计文档**。范围不超过 [requirement.md](./requirement.md) §2.3。  
> 关键词：**gldrama · catalog_live.json · 上传目录 · 运营登录**  
> 状态标签：`草稿`

---

## 1. 技术卡片（TL;DR）

| 字段 | 内容 |
|------|------|
| 对应 RD | RD024 |
| 设计文档名称 | 内容后台技术设计 |
| 技术负责人 | 待定 |
| 创建日期 | 2026-10-18 |
| 版本号 | v0.1 |
| 当前状态 | `草稿` |
| **涉及端** | 后端 Go（`snow drama_walker`，`:8883`）/ 前端 `front_end/drama_walker` |
| **涉及存储** | `data/gldrama/catalog_live.json` + `data/gldrama/uploads/`。本版不新建 MySQL 表 |
| **预估工期** | 后端 3 人日 + 前端 2 人日 + 联调 1 人日 |

一句话方案：运营接口写入同一份可写目录；用户端 `GET /gldrama/catalog/list` 只返回上架作品，并继续走 RD011 的短剧归一。

演示运营账号：用户名 `operator`，密码 `operator1`。仅本地演示，登录成功后签发与用户端不同的运营 token。

---

## 2. 需求映射（WHAT → HOW）

| PRD F | 功能名称 | 技术方案章节 | 前后端落点 |
|-------|----------|--------------|------------|
| F01 | 运营登录 | §4.1 §7.1 | `service/contentadmin/auth.go`；`POST /gldrama/admin/login`、`POST /gldrama/admin/logout`；`front_end/drama_walker/src/pages/Admin/Login.tsx` |
| F02 | 内容展示 | §4.2 | `service/contentadmin/works.go`；`GET /gldrama/admin/works`、`GET /gldrama/admin/works/:id`；`pages/Admin/WorkList.tsx`、`WorkDetail.tsx` |
| F03 | 内容上传 | §4.3 §5 | `POST /gldrama/admin/works`、`POST /gldrama/admin/works/:id/units`；文件进 `data/gldrama/uploads/`；`pages/Admin/WorkEdit.tsx` |
| F04 | 内容编辑 | §4.4 | `PUT /gldrama/admin/works/:id`、`PUT /gldrama/admin/units/:id`、`DELETE /gldrama/admin/units/:id`；同一编辑页 |
| F05 | 上下架 | §4.5 §7.2 | `POST /gldrama/admin/works/:id/publish`、`POST /gldrama/admin/works/:id/unpublish`；`service/gldrama/catalog.go` 改为读 `catalog_live.json`，列表过滤 `status=online` |

---

## 3. 整体架构

```text
运营浏览器  /admin
    │  Authorization: Bearer <operator token>
    ▼
gldrama :8883
    handler/contentadmin     只绑参、调 service/contentadmin
    service/contentadmin     校验、写 uploads、改 catalog_live.json
    service/gldrama       读 catalog_live.json，短剧仍 normalizeShortDrama
    service/gldrama            用户票据与解锁不改
```

选型：本版用一份 JSON 加本地文件，是因为用户端目录已经是 JSON，后台要立刻被同进程读到。不上 MySQL，避免和 RD011「账号仍在内存、目录在 JSON」分成两套库。进程内用互斥锁包住整文件读写。重启后目录还在。

---

## 4. 接口设计

统一响应保持 gldrama 现有形态：HTTP 200，业务错误放 `error_code` / `error_msg`。未登录 `error_code=401`。参数不合法 `400`。上架条件不足 `409`。

### 4.1 F01

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/gldrama/admin/login` | body：`username` `password`。成功返回 `token` |
| POST | `/gldrama/admin/logout` | 作废当前运营 token |
| GET | `/gldrama/admin/me` | 返回用户名。用户端 token 调用返回 401 |

### 4.2 F02

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/gldrama/admin/works` | query：`type`（video/novel/comic，空为全部）、`status`（online/offline，空为全部）、`q`（标题子串） |
| GET | `/gldrama/admin/works/:id` | 作品字段 + `units` 数组 |

列表项：`id` `type` `title` `status` `unit_count` `updated_at`。

### 4.3 F03

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/gldrama/admin/works` | multipart：`meta` JSON（type、title、summary、tags、released_at、heat、free_count）+ 可选 `cover` 文件。新建 `status=offline` |
| POST | `/gldrama/admin/works/:id/units` | 短剧字段 `file`（mp4）+ `title`；小说字段 `text` 或 txt 文件；漫画字段 `file`（图片）+ `title` |

封面与媒资落盘文件名用作品 id + 随机后缀，响应里的 `cover_url` / `play_url` / `image_url` 指向 `GET /gldrama/media/{filename}`。该读取接口对已上架作品公开，供用户端播放；下架作品的文件只允许运营 token 读取。

### 4.4 F04

| 方法 | 路径 | 说明 |
|------|------|------|
| PUT | `/gldrama/admin/works/:id` | 更新 §5.4 的作品字段。未出现的字段保持原值 |
| PUT | `/gldrama/admin/units/:id` | 更新标题、正文，或替换文件。`ordinal` 从 1 起，保存时重排 |
| DELETE | `/gldrama/admin/units/:id` | 去掉一集。上架中的作品删到 0 集时返回 409 |

### 4.5 F05

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/gldrama/admin/works/:id/publish` | 校验标题、封面、至少一个完整单元，然后 `status=online` |
| POST | `/gldrama/admin/works/:id/unpublish` | `status=offline`，不删文件 |

用户端 `GET /gldrama/catalog/list` 与 `GET /gldrama/catalog/detail`：只读 `status=online`。短剧在读出时仍执行现有 `normalizeShortDrama`（`free_count` 缺省 3，其后金币、缺省价 10）。

---

## 5. 数据模型

`data/gldrama/catalog_live.json`：

```text
{
  "items": [
    {
      "id": "w_...",
      "type": "video|novel|comic",
      "genre": "short_drama|short|long|series",
      "title": "",
      "summary": "",
      "cover_url": "/gldrama/media/...",
      "tags": [],
      "heat": 0,
      "released_at": "YYYY-MM-DD",
      "free_count": 3,
      "status": "offline|online",
      "updated_at": 0,
      "episodes": [],
      "chapters": []
    }
  ]
}
```

- 短剧、漫画的集和页放在 `episodes`。漫画页仍放在集内 `pages`，与现有种子一致。
- 小说章节放在 `chapters`，正文字段 `content`。
- 首次启动：若 `catalog_live.json` 不存在，把 `catalog.json` 拷贝进来，每条补 `status=online`。之后只读写 live 文件，不再改种子文件。

上传目录：`data/gldrama/uploads/`。不提交进 git。

---

## 6. 模块落点

| 路径 | 动作 |
|------|------|
| `back_end/application/drama_walker/router.go` | 注册 `/gldrama/admin/*` 与 `/gldrama/media/*` |
| `back_end/application/drama_walker/controller/handler/contentadmin/handler.go` | 绑参与错误码，不写文件、不拼业务规则 |
| `back_end/service/contentadmin/` | 登录、作品、单元、上下架 |
| `back_end/service/gldrama/catalog.go` | 读取 live 文件；列表跳过 offline |
| `front_end/drama_walker/src/pages/Admin/` | 登录、列表、详情、编辑上传 |
| `front_end/drama_walker/src/config/api.ts` | 后台 API 方法 |
| `data/gldrama/uploads/` | 运行时文件，加入 `.gitignore` |

handler 只调用 `service/contentadmin`。不在 handler 里读写 JSON。

---

## 7. 关键细节

### 7.1 登录

运营账号写在 `service/contentadmin` 的内存表，进程启动时放入 `operator` / `operator1` 的口令哈希。token 存在内存，与 `service/gldrama` 的用户 token 分表。重启后运营要重新登录，目录文件仍在。

### 7.2 和用户端的衔接

`gldrama` 现有 `sync.Once` 只适合种子。改为每次列表在锁内读 live 文件的解析结果，或在写入成功后替换内存快照。下架后的下一次 list 不得再返回该 id。

### 7.3 风险

| 风险 | 应对 |
|------|------|
| 写一半 JSON | 先写临时文件，再替换 `catalog_live.json` |
| 用户 token 调用后台 | admin 中间件只认运营 token |
| 下架文件被猜路径 | `/gldrama/media` 对 offline 文件要求运营 token |
| 免费集数被后台绕过 | 不接收按集 `access`；读出时一律 `normalizeShortDrama` |

---

## 8. 测试方案

| 项 | 做法 |
|----|------|
| 服务 | `service/contentadmin` 表驱动：登录失败、非法 mp4、上架缺封面、下架后 list 过滤、编辑正文 |
| 目录 | `service/gldrama` 用临时 live 文件断言 offline 不出现，online 短剧第 2 集在 `free_count=1` 时为金币 |
| 回归 | 现有 `catalog_drama_test.go`、`drama_test.go` 仍通过 |
| 页面 | 登录、上传、编辑、上下架各走一遍。本环境若无浏览器，用接口脚本覆盖 AC-01～AC-07，并说明页面未点 |

---

## 9. 部署与回滚

1. 发布新的 `bin/snow`，重启 `snow drama_walker`。
2. 首次启动生成 `catalog_live.json`。
3. 前端打开 `/admin`。
4. 回滚二进制后，把 gldrama 读路径退回 `catalog.json`。`uploads/` 与 live 文件保留，不自动删。

---

## 10. 监控

本版无新报警项。上传失败在接口 `error_msg` 返回原因。磁盘写失败记 gldrama 日志。

---

## 11. 任务拆解

| 编号 | 任务 | 交付物 | 对应进度 |
|------|------|--------|----------|
| T1 | 运营登录、退出、me | `auth.go` + 三个接口 | A1 A2 |
| T2 | 登录页，未登录进不了列表 | `pages/Admin/Login.tsx` | A3 |
| T3 | 作品列表与详情 | works 查询接口 + 列表页、详情页 | B1 B2 B3 |
| T4 | 新建作品与封面 | `POST /works` + 上传目录 | C1 |
| T5 | 追加视频、章节、页图 | `POST /units` + 类型校验 | C2 C3 |
| T6 | 编辑作品与单元、删除单元、重排 | PUT/DELETE | D1 D2 D3 |
| T7 | 上下架，用户端只读 online | publish/unpublish + `catalog.go` | E1 E2 |
| T8 | 短剧免费集数回归 | `free_count=1` 的票据用例 | E3 |

---

## 12. 链接索引

| 文档 | 路径 |
|------|------|
| PRD | [requirement.md](./requirement.md) |
| 进度 | [progress.md](./progress.md) |
| 用户端技术设计 | [RD011 tech-design.md](../../drama_walker/RD002-drama-walker/tech-design.md) |
| 分层 | `back_end` handler → service，handler 不写存储 |

## 变更记录

| 日期 | 版本 | 说明 |
|------|------|------|
| 2026-10-18 | v0.1 | 初稿：运营接口、可写目录、上传目录、用户端只读上架作品 |
