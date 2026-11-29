# RD<XXX> <需求名称> - 技术设计文档（Tech Design）

> 文档类型：**技术设计文档 (Tech Design)** —— 本文件回答「**怎么做、用什么做、有哪些技术风险、如何部署上线**」。  
> **本文件必须写清**：系统架构设计、技术方案说明、功能拆解（映射 PRD F）、接口协议说明。  
> 前置阅读：必须先读完对应的 **产品需求文档 (PRD)**（同目录 `requirement.md`）。范围严格不超出 PRD §2.3 IN SCOPE。  
> 同目录四件套配套：`requirement.md` · `progress.md` · `test-cases.md`（测试 Case 模板见 `test-cases-template.md`）。  
> 关键词：**<关键词1> · <关键词2>**（2~4 个，技术类：MySQL / React / SeaweedFS / LLM / PWA …）
> 状态标签：`草稿` / `评审中` / `已确认` / `开发中` / `已上线` / `已归档`

---

## 1. 技术卡片（TL;DR）

| 字段 | 内容 |
|------|------|
| 对应 RD | RD<XXX>（PRD 同目录 `requirement.md`） |
| 设计文档名称 | <需求名称> 技术设计 |
| 技术负责人 | <开发 Lead，对方案与工期负责> |
| 创建日期 | YYYY-MM-DD |
| 版本号 | v1.0 / v1.1 |
| 当前状态 | `草稿` / `评审中` / `已确认` / … |
| **涉及端** | ☑️ 后端 Go / ☑️ 前端 React+TS / ☐ 小程序 / ☐ App / ☐ 纯脚本 |
| **涉及存储** | ☑️ MySQL / ☑️ SeaweedFS / ☐ ES / ☐ Weaviate / ☑️ 本地 IndexedDB / ☐ Redis |
| **新增外部依赖**（按 npm / go mod 计） | <例：echarts、jszip、browser-image-compression、gofpdf；0 就写「无」> |
| **预估工期**（人日） | 后端 N 人日 + 前端 N 人日 + 联调测试 N 人日 = **合计 N 人日** |
| 相关 PR / MR 链接（开发完再补） | `https://github.com/glstr/futty_golang/pull/XXX` |

---

## 2. 需求映射（WHAT → HOW 对照表）

> 先把 PRD 讲的「做什么」和本文档讲的「怎么做」一一对齐，防止漏需求或多做。PRD §4.2 每个 F 编号必须在本表格出现一次，多余的不要加。

| PRD F 编号 | 功能名称 | 对应技术方案章节 | 前后端落点（精确到文件/目录） |
|-----------|---------|----------------|--------------------------|
| F01 | 宝宝档案 CRUD | §5.2 + §5.3 | 前端：`front_end/snow_world/src/pages/BabyHome/`；后端：`service/baby.go` + `handler/baby.go` + `router.go` 注册 `/snow/baby/*`；DB：`baby_profile` 表 |
| F02 | 记录发布 | §5.4 + §6.1（接口）+ §7.1（存储）| 前端：`components/RecordComposer/`；后端：`service/record.go` + `handler/local_picture.go`（复用文件上传能力）；存储：SeaweedFS `records/<baby_id>/` |
| F03 | 标签系统 | §6.3（表 4） | DB：`tag_definition` + `record_tag` 多对多 |
| F04 | 心情 + 天气 + 地点 | §5.2（record 列） + §7.3（天气 API 选型） | 心情/地点本地枚举列；天气调用 wttr.in 降级跳过 |
| F05 | 时间轴浏览 + 筛选 | §6.1（`/snow/record/list`）+ §6.2（索引）| 后端核心查询 `record(baby_id, publish_at DESC)` 复合索引 |
| … | … | … | … |

---

## 3. 整体架构

### 3.1 系统分层图（严格对齐本项目 directory-structure-spec.md）

```
┌──────────────────────────────────────────────────────────┐
│ 前端 React SPA (front_end/snow_world/)                    │
│  Pages: BabyHome  │ Timeline │ Milestone │ Growth         │
│         Family   │ Backup   │ PrintBook                   │
│  存储：IndexedDB（本地模式 MVP1 直连，不经过后端）         │
│  PWA：Service Worker 离线缓存（V2 增强）                  │
└────────────────────────┬─────────────────────────────────┘
                         │ CORS 开放 HTTP JSON（:8882）
                         │   - /snow/baby/*
                         │   - /snow/record/*
                         │   - /snow/milestone/*
                         │   - /snow/growth/*
                         │   - /snow/family/*
                         │   - /snow/backup/*
                         │   - /snow/picture/*（复用现有）
┌────────────────────────▼─────────────────────────────────┐
│ HTTPServer (Gin :8882)                                    │
│   server.go → middleware (common + param)                 │
│   router.go 新增 6 组路由                                  │
│   controller/handler/ 新增 baby.go / record.go / ...      │
└────────────────────────┬─────────────────────────────────┘
                         │
┌────────────────────────▼─────────────────────────────────┐
│ Service 层（business logic）                              │
│   service/baby.go      ← BabyService (CRUD + 校验)        │
│   service/record.go    ← RecordService (发布/筛选/删除)    │
│   service/milestone.go ← MilestoneService (预设库+标记)    │
│   service/growth.go    ← GrowthService (录入+曲线百分位)   │
│   service/family.go    ← FamilyService (邀请/加入/权限)    │
│   service/backup.go    ← BackupService (zip 流式导出导入)  │
│  └─ 所有 Service 复用：context.GetContext() 对象池        │
│                         logger.Notice 聚合日志             │
│                         views.GetErrInfoFromErr 统一错误    │
└───────┬───────────────────┬───────────────────┬────────────┘
        │                   │                   │
┌───────▼───────┐  ┌────────▼───────┐  ┌────────▼──────────┐
│ MySQL 3306    │  │ SeaweedFS      │  │ dal/rpc/llm       │
│ (主存储：     │  │ (对象存储：     │  │ (可选：AI 周记     │
│  8 张核心表)  │  │  图片/视频/zip) │  │  V2 P2 F16)       │
└───────────────┘  └────────────────┘  └───────────────────┘
        │
    ┌───▼──────┐（仅 F07 成长曲线需要静态资源）
    │ front_end│
    │ /assets/ │ WHO 生长曲线 JSON 数据集 (boys_height_for_age.json …)
    └──────────┘
```

### 3.2 技术选型说明

> 只列「本 RD 有新增 / 有争议」的选型。沿用本项目既有技术栈（Go+Gin+React+Vite+TS+MySQL+SeaweedFS+Gemini）不必重复写。

| # | 选型点 | 选 A | 选 B | 最终选择 | 理由 |
|---|-------|-----|-----|---------|-----|
| 1 | 图表库 | ECharts | Recharts | **ECharts** | 成长曲线要叠加 WHO 百分位多条线，ECharts markLine/markArea 原生好画；按需加载体积可控（~300KB gzip） |
| 2 | 前端图片压缩 | browser-image-compression | 自写 Canvas | **browser-image-compression** | 支持 Web Worker，不阻塞主线程；已有成熟方案，轮子别自己造 |
| 3 | PDF 打印（V1.1 F15）| 前端 jsPDF + html2canvas | 后端 chromedp 渲染 | **前端优先 + 后端兜底** | MVP 先前端直接调 `window.print()` 出 A4；P1 排版精致再上 chromedp |
| 4 | 富文本编辑 | Tiptap（ProseMirror）| Markdown 极简 | **Markdown 极简** | 移动端 Markdown 更稳、迁移成本为零；复杂富文本 P2 再上 Tiptap |
| 5 | 家人验证码发送 | 阿里云短信 / 腾讯云短信 | **前端纯本地验证码（无需短信）** | MVP 家庭场景：6 位数字验证码，链接走微信，24h 一次性，无需真发短信。省钱+合规 |
| 6 | 协程 / 并发（后端 zip 导出）| 顺序写 | 4 路并发 | **4 路并发** | 参考 `dal/db/seaweedfs` ImportLocalDir 既有的 4 路并发模式，统一工程风格 |

---

## 4. 接口设计（HTTP API）

> **强制约定**：所有接口路径前缀 `/snow/<领域>/<动作>`；统一响应格式：
> ```json
> { "code": 0, "msg": "OK", "request_id": "<ctx.Logid>", "data": {...} }
> ```
> `code != 0` 为失败，`msg` 人类可读（中文，给前端 toast 直接显示）。
> 所有 Handler 严格按 §7.1 middleware 规范：`ctx := context.GetContext()` → `defer logger.Notice + PutContext`。

### 4.1 接口总表

| 编号 | 接口名 | 方法 | 路径 | 对应 F | 需要鉴权 | 幂等 | 说明 |
|------|-------|------|------|-------|---------|-----|-----|
| API-01 | 创建宝宝档案 | POST | `/snow/baby/create` | F01 | ✅（主账号）| ✅（name+birth_date 唯一约束）| 成功返回 baby_id |
| API-02 | 更新宝宝档案 | POST | `/snow/baby/update` | F01 | ✅（主账号）| ✅ | 部分字段 patch，传什么改什么 |
| API-03 | 宝宝列表（多宝宝切换） | GET | `/snow/baby/list` | F01 | ✅（登录用户）| ✅ | 无分页，通常 ≤ 3 个宝宝 |
| API-04 | 发布记录 | POST | `/snow/record/create`（multipart/form-data）| F02/F03/F04 | ✅（协同成员/主账号）| ❌（新建=新 id）| 图片 base64/分片上传 复用 `/snow/picture/upload` 先上传拿 URL，再 record/create 只传 URL 数组（避免一个接口同时做两件事，失败拆分） |
| API-05 | 编辑记录 | POST | `/snow/record/update` | F02 | ✅（仅本人/主账号）| ✅ | patch 语义 |
| API-06 | 删除记录 | POST | `/snow/record/delete` | F02 | ✅（仅本人/主账号）| ✅ | 软删除：`deleted_at = NOW()` |
| API-07 | 时间轴列表 | GET | `/snow/record/list` | F05 | ✅ | ✅ | 带完整筛选参数（见下） |
| API-08 | 记录详情 | GET | `/snow/record/detail` | | ✅ | ✅ | |
| API-09 | 标记里程碑 | POST | `/snow/milestone/mark` | F06 | ✅（仅本人/主账号）| ✅ | 重复标记=覆盖（同一 milestone_code 一宝宝一条） |
| API-10 | 里程碑库（预设+自定义+达成） | GET | `/snow/milestone/list` | F06 | ✅ | ✅ | |
| API-11 | 录入成长数据 | POST | `/snow/growth/add` | F07 | ✅ | ✅（baby_id+record_date 唯一）| |
| API-12 | 成长曲线数据（含 WHO 百分位） | GET | `/snow/growth/curve` | F07 | ✅ | ✅ | metric=height/weight/head；age_range=24m/36m/120m |
| API-13 | 邀请家人（生成链接+验证码） | POST | `/snow/family/invite` | F08 | ✅（仅主账号）| ❌（每次生成新 token）| 24h 有效，一次性 |
| API-14 | 接受邀请 | POST | `/snow/family/join` | F08 | ⚠️（验证码通过即可，无需登录）| ✅ | |
| API-15 | 家人成员列表 | GET | `/snow/family/members` | F08 | ✅ | ✅ | |
| API-16 | 移除家人 / 改角色 | POST | `/snow/family/update_member` | F08 | ✅（仅主账号）| ✅ | |
| API-17 | 全量导出任务（发起） | POST | `/snow/backup/export` | F09 | ✅（仅主账号）| ❌ | 异步：提交任务 → 轮询 → 完成返回 download_url |
| API-18 | 导出进度查询 | GET | `/snow/backup/export_status` | F09 | ✅ | ✅ | status=pending/progress/done；progress 百分比 |
| API-19 | 导入恢复（zip 文件上传） | POST | `/snow/backup/import`（multipart）| F09 | ✅（仅主账号）| ✅（按 record_id 幂等 UPSERT，重复不覆盖）| 返回报告：{added, skipped, conflicts:[…]} |

### 4.2 关键接口详情

#### API-07 GET `/snow/record/list` 时间轴列表

**Query Params：**

| 参数 | 类型 | 必填 | 说明 |
|-----|------|------|-----|
| baby_id | bigint | ✅ | |
| page | int | 默认 1 | 从 1 开始 |
| size | int | 默认 20，最大 100 | 防止一次拉太多 |
| time_start / time_end | string(YYYY-MM-DD) | ❌ | publish_at 范围筛选 |
| publisher_user_id | bigint[] | ❌ | 发布人（OR）|
| types | int[] | ❌ | 1=图文 2=视频 3=纯文 4=成长数据 5=里程碑（OR）|
| tags | string[] | ❌ | |
| tag_logic | enum AND/OR | 默认 AND | |
| keyword | string | ❌ | 全文搜 content + tag_name（MySQL LIKE + 全文索引，V2 再切 ES） |

**Response `data`：**
```json
{
  "total": 1234,
  "records": [
    {
      "id": 1001,
      "type": 1,
      "publisher": {"user_id": 1, "nickname": "妈妈", "avatar_url": "..."},
      "content": "今天终于会翻身啦！😆",
      "media": [{"type":1, "url":"...", "sha256":"...", "width":2000, "height":1500}],
      "tags": ["#第一次", "#会翻身"],
      "mood": "😆",
      "weather": "☀️",
      "location": "家里",
      "publish_at": "2026-09-08T21:35:00+08:00",
      "milestone_code": null
    }
  ]
}
```

#### API-17/18/19 导出导入（异步任务模型）

> **为什么设计异步**：1000 条记录+3000 图的 zip 生成要 1~3 分钟，同步会超时。

- 任务队列：本项目无独立 MQ（`dal/rpc/mq` 占位未落地），MVP 使用 **MySQL 任务表 `backup_task` + 后端 1 个后台 goroutine 轮询**（本项目 `service/task/task.go` 已有框架），不引入新中间件。
- 幂等：同一 `baby_id + export_token` 重复提交=同一个任务，返回同一个 task_id。

---

## 5. 数据模型设计

### 5.1 数据库表（MySQL 8.0，InnoDB，utf8mb4）

#### 表 1：`baby_profile`（宝宝档案）— F01

| 列名 | 类型 | 约束 | 说明 |
|------|------|-----|-----|
| id | BIGINT UNSIGNED | PRIMARY KEY AUTO_INCREMENT | |
| owner_user_id | BIGINT UNSIGNED | NOT NULL, INDEX | 主账号用户 id（后续接入登录系统）|
| name | VARCHAR(64) | NOT NULL | 大名 |
| nickname | VARCHAR(64) | NULL | 小名 |
| gender | TINYINT | NOT NULL DEFAULT 3 | 1=男 2=女 3=保密 |
| birth_date | DATE | NOT NULL | 公历 |
| birth_time | TIME | NULL | 精确到分 |
| avatar_media_id | BIGINT UNSIGNED | NULL | → record_media.id（不做 FK，代码层关联，可空） |
| zodiac_sign | VARCHAR(16) | NULL | 生肖（冗余，代码按 birth_date 计算，写入时预填） |
| constellation | VARCHAR(16) | NULL | 星座（同上冗余） |
| birth_weight_g | INT UNSIGNED | NULL | 出生体重克 |
| birth_height_cm | DECIMAL(4,1) | NULL | 出生身长 |
| birth_place | VARCHAR(128) | NULL | |
| created_at | DATETIME | NOT NULL DEFAULT CURRENT_TIMESTAMP | |
| updated_at | DATETIME | NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP | |
| deleted_at | DATETIME | NULL | 软删除；所有业务查询 WHERE deleted_at IS NULL |

**唯一性**：UNIQUE KEY `uk_owner_name_birth` (`owner_user_id`, `name`, `birth_date`, `deleted_at`) — 同一主账号下同名+同生日=重复宝宝（允许软删除后重建同名）。

#### 表 2：`record`（成长记录）— F02/F03/F04

| 列名 | 类型 | 约束 | 说明 |
|------|------|-----|-----|
| id | BIGINT UNSIGNED | PK AUTO_INC | |
| baby_id | BIGINT UNSIGNED | NOT NULL, INDEX | |
| publisher_user_id | BIGINT UNSIGNED | NOT NULL, INDEX | 发布者（用于权限校验：仅本人+主账号可编辑删除） |
| type | TINYINT | NOT NULL | 1=图文 2=视频 3=纯文 4=成长数据 5=里程碑 |
| content | MEDIUMTEXT | NULL | 正文 Markdown，最长 5000 字（代码层校验，DB 冗余放宽） |
| mood | VARCHAR(16) | NULL | emoji 字面量，如 😆 |
| weather | VARCHAR(16) | NULL | ☀️/🌧️… |
| location | VARCHAR(256) | NULL | 展示文案，如「家里」「朝阳公园」 |
| location_lat | DECIMAL(10,7) | NULL | 纬度 |
| location_lng | DECIMAL(10,7) | NULL | 经度 |
| publish_at | DATETIME | NOT NULL, INDEX | 用户可填过去时间，**默认 NOW()，代码层校验不可 > NOW()** |
| created_at / updated_at / deleted_at | DATETIME | | 同上软删除模式 |

#### 表 3：`record_media`（记录 ↔ 图片/视频 多对一）— F02

| 列名 | 类型 | 说明 |
|------|------|-----|
| id | BIGINT UNSIGNED PK | |
| record_id | BIGINT UNSIGNED, INDEX | |
| baby_id | BIGINT UNSIGNED, INDEX（方便按宝宝批量清理）| |
| media_type | TINYINT NOT NULL | 1=图 2=视频 |
| storage_key | VARCHAR(512) NOT NULL | SeaweedFS path，如 `records/<baby_id>/202609/<sha256>.jpg`（禁止硬编码 Filer URL，URL 由 dal/db/seaweedfs/client.go PublicURL() 拼） |
| sha256 | CHAR(64) NOT NULL, INDEX | **去重键 + 完整性校验** |
| size_bytes | BIGINT UNSIGNED NOT NULL | |
| width_px / height_px | INT UNSIGNED NULL | 图片才有 |
| duration_seconds | INT UNSIGNED NULL | 视频才有 |
| mime | VARCHAR(64) NOT NULL | 入库前必须嗅探（参考 `dal/db/seaweedfs` 既有的 512 字节 MIME sniff 硬约束），禁止信任扩展名 |
| exif_json | JSON NULL | 拍摄时间、GPS、相机型号等提取结果 |
| sort_index | TINYINT UNSIGNED NOT NULL DEFAULT 0 | 同一 record_id 内排序，0 为第一张 |

**去重策略**：入库前先查 sha256 → 存在=复用 storage_key，不重复存文件。符合项目 SeaweedFS 导入流程硬约束。

#### 表 4：`tag_definition` + `record_tag`（标签系统 F03）

**tag_definition：**

| 列名 | 类型 | 说明 |
|------|------|-----|
| id | BIGINT PK | |
| baby_id | BIGINT, INDEX | **标签按宝宝隔离，不跨宝宝复用**（家人的 tag 习惯可能不同）|
| tag_name | VARCHAR(32) NOT NULL | 不含 `#`，写入时自动去头 |
| preset_code | VARCHAR(32) NULL | 预设标签识别码（如 `first_time`、`full_moon`），NULL=用户自定义 |
| created_at | DATETIME | |

UNIQUE KEY `uk_baby_tag` (`baby_id`, `tag_name`)。

**record_tag：** 多对多复合主键 `(record_id, tag_id)`。

#### 表 5：`milestone_definition` + `milestone_achievement`（里程碑 F06）

**milestone_definition：**
- id / scope ENUM('preset','custom') / stage VARCHAR(16)（例 `0-1m` `2-4m`）/ code VARCHAR(32) UNIQUE / title VARCHAR(64) / description VARCHAR(512) / icon VARCHAR(32)
- **预置数据**：代码 `service/data/sqldb/db.go InitMysql` 启动时 INSERT IGNORE 40+ 条预设（0~24 月标准里程碑），见 PRD §3.4.3 表。

**milestone_achievement：**
- id / baby_id / milestone_id / achieved_at DATETIME / linked_record_id BIGINT / created_by BIGINT
- UNIQUE KEY `uk_baby_milestone` (`baby_id`, `milestone_id`)

#### 表 6：`growth_record`（身高体重头围 F07）

| 列名 | 说明 |
|------|-----|
| id, baby_id, record_date DATE | **UNIQUE(baby_id, record_date)**：同一天多条=覆盖更新 |
| height_cm DECIMAL(4,1), weight_kg DECIMAL(5,2), head_circumference_cm DECIMAL(4,1) | |
| bmi_auto DECIMAL(4,1) | 写入时由代码 `weight_kg / (height_m^2)` 自动算，DB 仅缓存 |
| source TINYINT | 1=家测 2=社区儿保 3=医院体检 |
| note VARCHAR(512) | |

#### 表 7：`family_member`（F08 家人）

- id / baby_id / user_id / role TINYINT(1=owner 2=member 3=readonly) / nickname / avatar_media_id
- joined_at DATETIME / removed_at DATETIME NULL（软删除式移除，保留历史记录）
- UNIQUE `uk_baby_user` (`baby_id`, `user_id`, `removed_at`)

#### 表 8：`invite_token`（F08 邀请凭证）

- id / baby_id / role / token CHAR(32) UNIQUE / verify_code CHAR(6) / expire_at DATETIME / used_by_user_id BIGINT NULL / created_at
- 一次性：`used_by_user_id IS NOT NULL` 立即失效

#### 表 9：`backup_task`（F09 导出异步任务，API-17~19）

- id / baby_id / type ENUM('export','import') / status ENUM('pending','progress','done','failed') / progress_pct TINYINT
- params_json JSON（with_media 等）/ result_json JSON（download_url / sha256 / added 等报告）
- owner_user_id / started_at / finished_at / error_msg VARCHAR(1024)

### 5.2 索引设计总结（必须覆盖核心查询）

| 表 | 索引 | 用途 |
|----|-----|-----|
| record | `idx_baby_publish` (baby_id, publish_at DESC) | **时间轴核心查询（API-07）** 90% 请求走它 |
| record | `idx_baby_publisher` (baby_id, publisher_user_id) | 按发布人筛选 |
| record_media | `idx_sha256` (sha256) | 去重查找 |
| record_tag | 复合 PK (record_id, tag_id) + idx_tag (tag_id) | 标签筛选 JOIN |
| growth_record | UNIQUE (baby_id, record_date) | 同一天幂等 |
| family_member | UNIQUE (baby_id, user_id, removed_at) | 家人成员唯一 |

### 5.3 数据迁移方案

#### 首次部署（dev → staging → prod）

- 迁移 SQL：`supabase/migrations/<timestamp>_up_baby_record.sql`（若有 supabase；无则放 `service/data/sqldb/migrations/`，由 `InitMysql()` 启动时按版本号顺序执行）。
- 每版 `up.sql` 必有配套 `down.sql`，可回滚。

#### 存量迁移（本项目目前无用户数据，MVP1 不用做；占位）

- 从旧版纯 IndexedDB 上云时：前端导出 JSON → 后端 `POST /snow/backup/import` 批量 UPSERT（按 record_id 幂等）。
- 冲突策略：**本地优先**。冲突列表让用户逐条挑。

---

## 6. 前后端模块落点（精确到文件）

> 严格对照 [directory-structure-spec.md](../knowledge/main/directory-structure-spec.md)，禁止乱放。

### 6.1 后端（Go）新增/修改清单

| 文件路径 | 动作（新增/修改） | 职责 | 对应接口 |
|---------|-----------------|-----|---------|
| `conf/snow.conf`（+ `global/config.go`）| 修改 | 新增 `baby_growth_conf { who_dataset_assets_path, backup_zip_tmp_dir, backup_concurrency=4, task_poll_interval_seconds=10 }` | 全局 |
| `global/config.go` GCliResource 结构体 | 修改 | 新增 `WHOData WHODataLoader` 句柄（初始化时把 front_end 下 6 个 WHO JSON 反序列化到内存，只读）| API-12 |
| `service/data/sqldb/db.go` InitMysql | 修改 | 新增 §5.1 9 张表建表 SQL + 里程碑预置 40 条 INSERT IGNORE | 全局 |
| `service/baby.go` | **新增** | BabyService：Create/Update/List（生肖星座计算在 Create/Update 钩子内做） | API-01~03 |
| `service/record.go` | **新增** | RecordService：Create/Update/Delete + List（复杂筛选 WHERE 组装用 service/data/rawsql.go 现有 Builder，别硬拼 fmt.Sprintf）| API-04~08 |
| `service/milestone.go` | **新增** | MilestoneService：Mark/List + 预置库读取 | API-09~10 |
| `service/growth.go` | **新增** | GrowthService：Add/List + **WHO 百分位计算**（P3/P15/P50/P85/P97 按月龄线性插值，单测覆盖边界 0/12/24/36 月） | API-11~12 |
| `service/family.go` | **新增** | FamilyService：Invite（token=rand 32 字节 hex，verify_code=rand 6 位数字）/ Join / Members / UpdateMember（24h 过期用 TTL 轮询清理） | API-13~16 |
| `service/backup.go` | **新增** | BackupService：ExportTask（4 路并发打包 zip，zip 流式写 HTTP Response + 落盘临时 dir）/ ImportTask（zip 流式解压 → sha256 校验 → UPSERT） | API-17~19 |
| `service/task/task.go` | 修改 | 注册 BackupTask 后台 goroutine（轮询 backup_task pending → 取一条 → 调 BackupService 执行 → 写进度 → 完成/失败）| API-17~19 |
| `httpserver/controller/handler/baby.go` | **新增** | BabyHandler：GetJsonParam → 调 BabyService → 组装响应（严格走 Handler 模板 §7.1）| API-01~03 |
| `httpserver/controller/handler/record.go` | **新增**（复用 `local_picture.go` 上传能力）| RecordHandler + 上传先落 SeaweedFS 返回 key | API-04~08 |
| `httpserver/controller/handler/milestone.go` `growth.go` `family.go` `backup.go` | **新增**（各一文件）| 同上模式 | API-09~19 |
| `httpserver/router.go` | 修改 | LoadRouter 新增 6 组路由分组：`baby := e.Group("/snow/baby")` + 对应 middle 注册 | 全局 |

### 6.2 前端（React + TS）新增/修改清单

| 文件路径 | 动作 | 职责 | 对应 F |
|---------|-----|-----|-------|
| `front_end/snow_world/src/config/api.ts` | 修改 | 新增 19 个 API 路径常量 + TypeScript 类型定义（Request/Response interface）| 全局 |
| `front_end/snow_world/src/types/baby-growth.d.ts` | **新增** | 全局类型：BabyProfile / RecordItem / MediaItem / TagItem / MilestoneDef / GrowthPoint / FamilyMember / BackupTask —— 接口层全局共享 | 全局 |
| `front_end/snow_world/src/pages/BabyHome/`（index.tsx + style.css）| **新增** | 宝宝档案仪表盘：头像 + 精确月龄/年龄 + 倒计时 + 速记大按钮 + 最近 5 条预览 + 成长曲线迷你卡片 | F01 |
| `front_end/snow_world/src/pages/Timeline/`（Timeline.tsx + Timeline.css + `components/RecordCard/` + `components/RecordComposer/`）| **新增** | 时间轴瀑布流（双列/单列响应式）+ 筛选栏（5 类筛选项）+ 搜索框 + 悬浮 `+` → RecordComposer（上传区/Markdown 编辑器/元信息行） | F02/F03/F04/F05 |
| `front_end/snow_world/src/pages/Milestone/`（Milestone.tsx + Milestone.css）| **新增** | 勋章墙：阶段 Tab（0-1m/2-4m/…）+ 卡片网格（已点亮/占位引导）+ 点击跳记录 | F06 |
| `front_end/snow_world/src/pages/Growth/`（Growth.tsx + Growth.css + `components/GrowthChart.tsx` + `components/GrowthForm.tsx`）| **新增** | ECharts 曲线（实际点 + WHO 百分位线）+ 录入弹窗 + 历史列表；**曲线数据优先前端本地算**（避免把 WHO JSON 发给后端浪费带宽） | F07 |
| `front_end/snow_world/src/pages/Family/`（Family.tsx + Family.css）| **新增** | 成员列表 + 邀请弹窗（生成链接+二维码+6 位码）+ 角色管理 | F08 |
| `front_end/snow_world/src/pages/Backup/`（Backup.tsx + Backup.css）| **新增** | 导出（大按钮「立即导出完整 zip」）+ 进度条 + 下载成功 sha256 展示 + 导入（选 zip → 预览冲突报告 → 确认 → 合并） | F09 |
| `front_end/snow_world/src/assets/who/` | **新增**（静态资源）| WHO 标准 6 份 JSON：`boys_height_for_age.json`、`boys_weight_for_age.json`、`boys_head_for_age.json`、girls_xxx × 3（必须从 WHO 官网原封不动下载，禁止手改，放 doc/raw 留存快照+hash 校验）| F07 |
| `front_end/snow_world/src/App.tsx` | 修改 | 新增 6 个 Route：`/baby/*`（嵌套路由）/`/baby/:id/timeline` …… | 全局 |
| `front_end/snow_world/src/components/Navbar.tsx` | 修改 | Navbar 新增一级 Tab「👶 宝宝手账」（用环境变量 `VITE_ENABLE_BABY=true` 控制灰度，线上默认 false） | 全局 |
| `front_end/snow_world/package.json` | 修改 | 新增 `echarts`、`browser-image-compression`、`jszip`、`file-saver`（类型 `@types/file-saver`、`@types/jszip`）；打包体积单测 gzip ≤ 650KB，超限必须拆按需 import | 全局 |

---

## 7. 关键技术细节与风险

### 7.1 Handler 模式一致性（防止造轮子）

所有新增 Handler 严格按本项目模板，**禁止出现以下错误模式**（对照 RD005 评审后统一规范）：

```go
func BabyCreateHandler(c *gin.Context) {
    ctx := context.GetContext()
    var res views.CommonResponse
    res.RequestId = ctx.Logid
    var err error
    ctx.LogBuffer.WriteLog("method[BabyCreate] ")
    defer func() {
        res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
        logger.Notice(ctx.LogBuffer.String())
        c.JSON(http.StatusOK, res)
        context.PutContext(ctx)
    }()

    var req BabyCreateRequest
    if err = middleware.GetJsonParam(c, &req, ctx.LogBuffer); err != nil {
        return
    }
    // 权限校验：baby 主账号
    // → service.BabyService.Create
}
```

> 统一错误码视图：`views/errcode.go` 已有 ErrParamInvalid=400 / ErrNotFound=404 / 其他=500；Baby 领域权限不足时新增 `ErrPermissionDenied = 403`（先更新 errcode.go 再用）。

### 7.2 图片/视频存储安全（Hard Rule）

沿用 `dal/db/seaweedfs` 已有的硬约束，禁止绕过：

1. **扩展名白名单**：`jpg/jpeg/png/webp/gif/mp4/mov/webm`，扩展名在上传时校验；扩展名和实际 MIME 不一致=拒绝。
2. **MIME Sniff 必做**：读文件前 512 字节 → `http.DetectContentType()`；图片必须是 image/*，视频必须是 video/*。和扩展名对不上直接拒。
3. **路径归一化**：SeaweedFS 的 `storage_key` 传入 SeaweedFSClient 前必须经 `SeaweedFSClient.cleanPath()`：绝对化 + 禁止 `..`，命中 `ErrInvalidPath` 直接拒。
4. **sha256 去重**：上传前先算 hash（前端算了传过来，后端再校验一次），命中 record_media 已有的 sha256 → 直接复用 storage_key，不重复写 SeaweedFS（省空间+省带宽）。

### 7.3 权限校验矩阵（代码层强制）

| 接口组 | 主账号 owner | 协同成员 member | 只读 readonly | 未登录/陌生人 |
|-------|------------|---------------|-------------|------------|
| baby/create update list delete | ✅全部 | ❌ | ❌ | ❌ |
| record create | ✅ | ✅（自己发自己的） | ❌ | ❌ |
| record update/delete | ✅（全部） | ✅（仅本人发布的） | ❌ | ❌ |
| milestone mark | ✅ | ✅（仅本人的记录） | ❌ | ❌ |
| growth add / curve view | ✅ | ✅（协同成员可录入，家人体检回来代录场景） | ⚠️（只读看曲线，不能写） | ❌ |
| family invite / remove_member | ✅ | ❌ | ❌ | ❌ |
| family join（接受邀请） | — | — | — | ✅（只凭 token+验证码，无需注册）|
| backup export / import | ✅（只能主账号）| ❌（不可导出全部，仅可导出自己发的图片子集）| ❌ | ❌ |

> 实现方式：统一写一个 `middleware.RequireBabyRole(c *gin.Context, minRole roleEnum)` 中间件，挂在每个路由分组 baby.GET("/list", ...) 上。避免散落 if 判断。

### 7.4 技术风险清单 & 应对

| # | 风险项 | 概率 | 影响 | 应对方案 |
|---|-------|-----|-----|---------|
| T-1 | ECharts 打包后体积超 700KB，首屏变慢 | 高 | 中 | ① 按子模块按需 import（只引 LineChart + Tooltip + Legend + Grid + MarkLine 组件，其他不引）；② WHO JSON 用 vite build 拆 chunk；③ `VITE_ENABLE_BABY=false` 时整个 Baby 下路由用 `React.lazy + Suspense` 动态 import，首页首屏不加载 |
| T-2 | zip 导出 3000 张图，内存爆 | 中 | 高 | ① **流式写**：`archive/zip.NewWriter(os.File)` 逐张 copy 进，不用 bytes.Buffer 全量堆内存；② 4 路并发读 SeaweedFS（复用项目既有的并发模式），写 zip 用 1 个串行 writer（zip 格式不能并发写）；③ 临时目录 `conf.backup_zip_tmp_dir` 必须落盘 SSD，超过 24h 自动 `find -mtime +1 -delete` 清理 |
| T-3 | 家人邀请验证码被撞库暴力猜 | 中 | 中 | ① 6 位码 24h 一次性；② 接口 `/snow/family/join` 按 IP + token **限流 5 次/分钟**（本项目无 Redis，MVP 用 sync.Map + 滑动窗口计数实现）；③ 错 5 次立即废 token，重新生成 |
| T-4 | WHO JSON 数据被手改错，百分位线离谱 | 低 | 高 | ① 下载的 6 份原始 JSON 算 sha256 写入 doc/raw + README 锁死；② 代码加载时校验 hash，不对=启动 panic 拒绝上线；③ `service/growth.go` 写 12 组单测：0 月/12 月/24 月男女各一个点，P3/P50/P97 百分位精确到 0.1cm 和 WHO 官网值完全相等（小数点后一位不等=单测挂） |
| T-5 | 并发上传同一张图 sha256 去重竞争 | 中 | 低（仅多余存一份）| record_media 表 sha256 加 UNIQUE 约束 → 并发写入第二个=唯一键冲突 → 捕获 Duplicate 错误 → 改成 SELECT 复用 → 全程幂等；性能稍差但正确性优先 |

### 7.5 性能目标（对应 PRD §6 NFR，落地成工程指标）

| 指标 | 目标 | 压测方案 |
|-----|-----|---------|
| API-07 时间轴列表（baby_id=有 1 万条记录，默认 page=1 size=20）| P95 ≤ 100ms | `wrk -t2 -c100 -d30s` 压 endpoint |
| API-04 记录创建（含 1 图 2MB）| P95 ≤ 300ms（其中 SeaweedFS 写入 ≤ 200ms）| 脚本批量造 100 条请求 |
| 导出 1000 条+3000 图=~1GB zip | 总耗时 ≤ 120s（4 并发）；内存峰值 ≤ 256MB | 造测试数据集跑 API-17 |
| 前端首屏 BabyHome 空数据 | FCP ≤ 800ms（M1 MacBook Chrome）| Lighthouse 连跑 3 次取均值 |

---

## 8. 测试方案（技术视角）

### 8.1 Go 单元测试（必须 ≥ 70% 核心逻辑覆盖率）

新增测试文件按本项目既有 `_test.go` 同目录模式：

| 测试文件 | 覆盖重点 | 断言级别 |
|---------|---------|---------|
| `service/baby_test.go` | 生肖星座计算（春节边界、星座边界）；UNIQUE 冲突重复创建返回正确错误码 | 生肖=马/羊跨春节那一天；双子/巨蟹 6.21/6.22 边界 |
| `service/growth_test.go` | BMI 自动算；WHO 百分位插值（12 组边界=精确到 0.1 全相等）| 严格 Equal 不得有误差容忍 |
| `service/family_test.go` | 邀请→加入→错 5 次验证码→再试失败；24h 过期；重复 invite 返回不同 token | mock 时间 |
| `service/backup_test.go` | 导入幂等：同一个 zip 连导 3 次，DB count 不变；篡改 1 字节导入被检测报错 | sha256 mismatch 必须报错 |
| `httpserver/controller/handler/record_test.go` | Handler 走完整链路：权限=协同成员→删别人的记录→返回 403 | 走真实 test server，mock service |
| `dal/db/seaweedfs/client_test.go`（若现有没覆盖）| cleanPath：`../../etc/passwd` → ErrInvalidPath；MIME sniff：`.jpg` 实际是 text → 拒绝 | 100% 覆盖所有错误路径 |

> 跑法：`go test ./... -race -count=1`（必须加 `-race` 防止并发导出 goroutine 竞态）。

### 8.2 前端测试

| 类型 | 工具 | 覆盖 |
|-----|-----|-----|
| 逻辑单元 | Vitest（与 Vite 原生集成）| utils：sha256 计算、WHO 插值函数、日期格式「X 岁 Y 月 Z 天」算法 100% 覆盖；RecordComposer 表单：超限/空值提交拦截 |
| 组件 UI | Playwright（E2E）（可选，P1 再上）| 发布记录→时间轴出现→筛选过滤→导出 zip 完整链路；移动端 375px 宽度无横向滚动条 |
| 类型检查 | `npx tsc --noEmit`（CI 必跑） | 0 error 红线 |
| Lint | `npm run lint`（eslint.config.js 已有） | 0 error |

### 8.3 集成回归（全局，PR 必过）

- 后端：`go test ./...` 全绿
- 前端：`npm run build` 成功，构建产物 zip gzipped 总体 ≤ 650KB（超了拆 lazy）
- 既有页面不挂：首页/聊天/棉花糖/素材/ES 各点 1 个按钮，无 404
- 既有接口不挂：用 `scripts/regression_api_curl.sh`（写一个临时脚本放 scripts/validation/）批量跑既有 `/snow/*` 10 个接口，返回 code=0

---

## 9. 部署 & 发布方案

### 9.1 环境与配置

| 环境 | 地址 | 备注 |
|-----|-----|-----|
| 本地开发 | Go:8882 + Vite:5173 | `VITE_ENABLE_BABY=true` 开启 Tab |
| Dev 联调 | `<公司内网 dev>` | |
| Staging 灰度 | `<staging>` | 与生产配置一致，灰度前先在 staging 全量回归 |
| Production | `<公网>` | 上线前 24h staging 压测 + 监控 |

**新增配置项（必须先配，再发）：**
- `conf/snow.conf`：新增 `baby_growth_conf.*` 段落（§6.1）
- 前端 `.env.staging` `.env.production`：新增 `VITE_ENABLE_BABY=false`（默认关，灰度再开 true）
- WHO JSON 6 份：构建前先放 `assets/who/`，CI 构建如果 hash 不对直接 fail build（防手改）

### 9.2 发布步骤（按顺序来，一步不能跳）

1. **数据库迁移**
   - staging 先跑 `up.sql`，备份 staging DB → run migration → smoke test
   - prod 跑迁移前：**整库物理备份一份**（xtrabackup 或 mysqldump），保存 ≥ 30 天
   - 迁移脚本**禁止有 DROP TABLE / ALTER TABLE DROP COLUMN**；变更字段只允许 ADD COLUMN / ADD INDEX / MODIFY COLUMN 扩长度（不能缩）
2. **后端发布**
   - `scripts/build_snow.sh` → 新二进制 `bin/snow.v1.2.0`
   - `systemctl restart snow`（或 `nohup ./snow http-server &`），观察日志 5 分钟：无 panic、P95 API-07 < 200ms
3. **前端发布**
   - `npm run build` → dist/ → nginx 指过去
   - `VITE_ENABLE_BABY` 先 false：生产上看不到入口，但 URL `/baby/xxx` 直接能打开（给内部人员先测）
4. **灰度观察 24h**
   - 指标：错误率 < 0.1%；导出任务成功率 100%；DB 慢查询日志无新出现 >500ms 的 SQL
   - 监控面板（如有 Kibana/Grafana）固定 3 张图：接口 5xx 率、API-07 P95、backup_task 成功率
5. **全量**
   - `VITE_ENABLE_BABY=true` 重发前端；Navbar Tab 全部用户可见
   - 发 Changelog：`doc/rd/<分类>/RD<XXX>-<名称>/changelog.md` + 社群/邮件

### 9.3 回滚方案（每步失败随时可退，不用进机房）

- **前端**：Vite 产物 hash，上一版 dist 保留在服务器；`nginx.conf` 改 root 路径 → `nginx -s reload`，秒级切回
- **后端**：上一版二进制 `bin/snow.v1.1.9` 仍在；`systemctl stop snow && systemctl start snow-old`（systemd 两个 service），5 分钟恢复
- **数据库**：up.sql 配套 down.sql 先 staging 演练一遍通过；真出问题 → 停服务 → 恢复备份 → 跑 down.sql → 起服务
- **灰度开关**：最速救急，不用动代码动构建——`VITE_ENABLE_BABY=false` 前端重发 1 分钟，Tab 消失，用户无感

---

## 10. 监控 & 报警（运维视角）

> 本项目已有 Kibana 接入（`front_end/pages/ESStorage` iframe 5601），以下埋点直接进 ES 可查。

| 报警项 | 触发阈值 | 处理人 |
|-------|---------|-------|
| 接口 5xx 率 | 连续 5 分钟 ≥ 1% | 后端负责人 |
| API-07 时间轴 P95 | 连续 5 分钟 ≥ 500ms | 后端负责人 |
| backup_task 失败率 | 连续 3 个任务失败 → 报警 | 后端负责人 |
| 前端 JS error 率（Sentry，若接） | 10 分钟 ≥ 50 次/h | 前端负责人 |
| DB 连接数耗尽 | `Threads_connected > 80% max_connections` | 后端负责人 |
| SeaweedFS 上传失败率 | 1 分钟失败 ≥ 5% | 后端负责人 |

---

## 11. 任务拆解 & 工期估算（给到项目管理）

> 可直接复制进 Jira/Trello。拆到每个子任务 ≤ 1 人日。

| 编号 | 任务 | 负责人 | 工期（人日）| 依赖 | 交付物 |
|-----|-----|-------|-----------|-----|-------|
| T-BE-01 | DB schema 设计 + up/down SQL + InitMysql 预置里程碑 | 后端 | 1 | 无 | 迁移脚本 + service/data/sqldb/ 改动 |
| T-BE-02 | BabyService + Handler + 路由（API-01~03）| 后端 | 1 | T-BE-01 | baby.go / baby_test.go |
| T-BE-03 | RecordService + Handler + 路由（API-04~08）+ 上传接入 SeaweedFS | 后端 | 2 | T-BE-01 / SeaweedFS 现有 client | record.go / record_test.go |
| T-BE-04 | MilestoneService + GrowthService（含 WHO 插值 12 组单测） | 后端 | 2 | T-BE-01 / WHO JSON 到位 | milestone.go / growth.go / growth_test.go |
| T-BE-05 | FamilyService（邀请+限流）| 后端 | 1.5 | T-BE-01 | family.go / family_test.go |
| T-BE-06 | BackupService（导出 4 并发流式 zip + 导入）+ task 轮询 | 后端 | 2.5 | T-BE-03（media） | backup.go / backup_test.go（-race 必过） |
| T-BE-07 | RequireBabyRole 中间件 + 串所有 Handler 权限 | 后端 | 0.5 | T-BE-02~06 | middleware/common.go |
| T-FE-01 | 类型定义 + api.ts 扩展 + WHO JSON 入库 | 前端 | 0.5 | T-BE-01 | baby-growth.d.ts / api.ts |
| T-FE-02 | BabyHome 仪表盘页 | 前端 | 1.5 | T-FE-01 | pages/BabyHome/ |
| T-FE-03 | Timeline + RecordComposer（含浏览器端压缩+EXIF）| 前端 | 3 | T-FE-01 + T-BE-03 联调接口就绪 | pages/Timeline/** |
| T-FE-04 | Milestone 勋章墙 | 前端 | 1 | T-FE-01 + T-BE-04 | pages/Milestone/ |
| T-FE-05 | Growth 成长曲线（ECharts + WHO 叠加）| 前端 | 2 | T-FE-01 + T-BE-04 + WHO JSON | pages/Growth/** |
| T-FE-06 | Family 协同页 | 前端 | 1.5 | T-BE-05 | pages/Family/ |
| T-FE-07 | Backup 导入导出页（含进度条） | 前端 | 2 | T-BE-06 | pages/Backup/ |
| T-FE-08 | App.tsx 路由 + Navbar Tab（灰度 Flag）+ 构建拆包（体积不超标）| 前端 | 1 | T-FE-02~07 全部完成 | App.tsx / Navbar.tsx / vite.config.ts |
| T-INT-01 | 前后端联调 + Bug 修 | 前后端 | 3 | T-BE-07 + T-FE-08 | 联调环境 19 个接口全跑通 |
| T-QA-01 | 测试用例设计 + 执行（§7 + §8）| 测试 | 3 | T-INT-01 | 测试报告；Bug 清单 P0/P1 清零 |
| T-REL-01 | Staging 压测 + 监控报警配置 + 上线 | 后端+运维 | 1.5 | T-QA-01 | 发布；Changelog |
| | | **合计** | **31 人日 ≈ 6 周（1 前端+1 后端）** | | |

---

## 12. 参考 & 链接

### 12.1 本项目内链（必须填）

- 对应 PRD：`./requirement.md`
- 架构目录规范：[architecture-modules.md](../knowledge/main/architecture-modules.md) + [directory-structure-spec.md](../knowledge/main/directory-structure-spec.md)
- 接口规范：[http-api.md](../knowledge/base/http-api.md)（统一响应/错误码）
- 存储协议：[storage-protocol.md](../knowledge/base/storage-protocol.md)（SeaweedFS/MySQL/conf 规范）
- DB 规范：[db-schema.md](../knowledge/base/db-schema.md)
- SeaweedFS 客户端（硬约束必读）：`dal/db/seaweedfs/rpc.go` + `client.go`（MIME sniff / cleanPath / 4 并发模式）
- 已有 Handler 模板参考：`httpserver/controller/handler/chat.go` / `material.go`

### 12.2 外部链接 / 原始资料快照（放 doc/raw）

- WHO 儿童生长标准数据源（原始数据下载页，原文快照存 doc/raw）：<https://www.who.int/tools/child-growth-standards/standards>
- 参考：[browser-image-compression 文档](https://github.com/Donaldcwl/browser-image-compression) + [ECharts 按需引入指南](https://echarts.apache.org/handbook/zh/basics/import/)

---

## 变更记录

| 日期 | 版本 | 修改人 | 变更内容 |
|------|------|-------|---------|
| YYYY-MM-DD | v1.0 | <技术负责人> | 初稿：9 表 + 19 接口 + 前后端落点 + 部署回滚 |
| YYYY-MM-DD | v1.1 | <技术负责人> | ① 表 2 record 的 publish_at 默认值改为 NOW()；② 权限矩阵 backup 仅 owner 可导全量，member 仅导自己的；③ T-BE-06 工期 2→2.5（加 -race 竞态调试）|
