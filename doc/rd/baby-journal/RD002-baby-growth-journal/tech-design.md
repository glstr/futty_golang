# RD005 宝宝成长手账 Baby Growth Journal - 技术设计文档（Tech Design）

> 文档类型：**技术设计文档 (Tech Design)** —— 本文件回答「**怎么做、用什么做、有哪些技术风险、如何部署上线**」。  
> 前置阅读：必须先读完对应的 **产品需求文档 (PRD)**（同目录 `requirement.md`，由 `requirement-template.md` 产出）。本设计文档所有范围必须严格不超出 PRD §2.3 IN SCOPE。  
> 关键词：**MySQL · React · SeaweedFS · ECharts · IndexedDB**  
> 状态标签：`草稿`

---

## 1. 技术卡片（TL;DR）

| 字段 | 内容 |
|------|------|
| 对应 RD | RD005（PRD 同目录 `requirement.md`） |
| 设计文档名称 | 宝宝成长手账 技术设计 |
| 技术负责人 | 自用（开发与产品同一人） |
| 创建日期 | 2026-09-12 |
| 版本号 | v1.7 |
| 当前状态 | `草稿` |
| **涉及端** | ☑️ 后端 Go / ☑️ 前端 React+TS / ☐ 小程序 / ☐ App / ☐ 纯脚本 |
| **涉及存储** | ☑️ MySQL / ☑️ SeaweedFS / ☐ ES / ☐ Weaviate / ☑️ 本地 IndexedDB / ☐ Redis |
| **新增外部依赖**（按 npm / go mod 计） | 前端 npm：echarts、browser-image-compression、jszip、file-saver、leaflet（及 @types/leaflet，F23 水彩底图）；后端 Go：archive/zip（标准库）；逆地理走 OpenStreetMap Nominatim HTTP（`repo/rpc/geocode`，无 SDK） |
| **预估工期**（人日） | 后端 10.5 人日 + 前端 12 人日 + 联调 3 人日 + 测试 3 人日 + 发布 1.5 人日 = **合计 31 人日 ≈ 6 周（1 后端+1 前端）** |
| 相关 PR / MR 链接（开发完再补） | `https://github.com/glstr/futty_golang/pull/XXX` |

---

## 2. 需求映射（WHAT → HOW 对照表）

> 先把 PRD 讲的「做什么」和本文档讲的「怎么做」一一对齐，防止漏需求或多做。PRD §4.2 每个 F 编号必须在本表格出现一次，多余的不要加。

| PRD F 编号 | 功能名称 | 对应技术方案章节 | 前后端落点（精确到文件/目录） |
|-----------|---------|----------------|--------------------------|
| F01 | 宝宝档案 CRUD | §5.1 表 1；必须已有 journal；未删除宝宝数 ≥ `max_baby_count` 则 409 | 前端：`pages/BabyHome/`；后端：`service/baby.go` |
| F02 | 记录发布（图文/视频/纯文）| §4.5 发布者；§5.1 表 2。`publisher_user_id` 只取 session，响应带回身份和用户名 | 前端：`RecordComposer` 只读展示「将以 身份 · 用户名 发布」；后端：`service/record.go` Create 忽略客户端传入的发布者 |
| F03 | 标签系统 #hashtag | §5.1 表 4（tag_definition + record_tag）+ §5.2 索引 | 前端：`pages/Timeline/components/TagPicker/`；后端：`service/record.go` 内的 tag 子逻辑；DB：`tag_definition` + `record_tag` 多对多 |
| F04 | 心情 + 天气 + 地点 + 发布时间 | §5.1 表 2 record 的 mood/weather/location* 列 + §7.4 T-3 天气降级 | 前端：`RecordComposer` 元信息 pills 行；心情/地点枚举列；天气调用 wttr.in 1 次/天缓存，失败降级跳过 |
| F05 | 时间轴浏览 + 筛选 + 全文搜索 | §4.2 API-07 每条带 `publisher`；§4.5 删除按钮 | 前端：`Timeline.tsx` 展示「身份 · 用户名」，仅 `publisher.user_id === 当前 user_id` 时渲染删除按钮 |
| F06 | 里程碑库（40+ 预设）+ 标记 + 勋章墙 | §5.1 表 5（milestone_definition + milestone_achievement）+ §6.1 InitMysql INSERT IGNORE 40 条 | 前端：`pages/Milestone/`；后端：`service/milestone.go` + `handler/milestone.go`；DB：预置 40+ 条 0~24 月标准里程碑 |
| F07 | 成长曲线（身高/体重/头围/BMI + WHO 百分位对照）| §5.1 表 6 growth_record + §7.4 T-4 WHO JSON hash 锁死 + §8.1 growth_test 12 组边界 | 前端：`pages/Growth/` + `components/GrowthChart.tsx`（ECharts 按需引入）+ `assets/who/6 份 JSON`；后端：`service/growth.go` 百分位插值（P3/P15/P50/P85/P97） |
| F08 | 家人协同 | §5.1 表 7/8；API-14 必须带登录态 | 前端：`pages/Family/`；后端：`service/family.go`。Join 把当前 `user_account.id` 写入 `family_member`，看到的是邀请里的同一个 `journal_id` |
| F09 | 本地备份（完整 zip 一键导出 / 一键导入）| §5.1 表 9 backup_task + §4.1 API-17/18/19 异步任务模型 + §7.4 T-2 流式写 zip | 前端：`pages/Backup/`（进度条+sha256 展示+冲突报告预览）；后端：`service/backup.go`（4 并发读+1 串行 zip writer 流式落盘 SSD）+ `service/task/task.go` 注册 BackupTask goroutine；导出 manifest.json sha256，篡改 1 字节必报错 |
| F10 | 生日/纪念日倒计时 + 模板化内容 | §6.2 BabyHome 页内置；F10 属 P1 V1.0 礼物版，V0.2 占位 | 前端：`pages/BabyHome/components/CountdownCard.tsx`（7 天/3 天/当天 Toast 提醒）；后端：DB `baby_profile` 列+配置表，V1.0 再补 |
| F11 | 喂养/睡眠/换尿布 速记工具 | §6.2 Timeline 页 Tab 扩展；P1 V1.0 | 前端：`pages/Timeline/components/QuickLog/`（🍼/😴/💩 三个 Tab）；后端：V1.0 新增 `feeding_log` / `sleep_log` / `diaper_log` 三表（MVP 先不建，留接口占位） |
| F12 | 时光胶囊（指定宝宝 N 岁生日或指定日期解锁）| P2 V2.0；复用 F02 record 表 type=6 | 前端：`pages/TimeCapsule/`；后端：`service/record.go` type=时光胶囊 + 解锁日期列+到期邮件通知（V2 接邮件服务） |
| F13 | 照片智能相册（相似聚合 + 去重 + 周精选 9 张）| P1 V1.0；复用 F02 record_media 表 | 前端：`pages/Gallery/` 拼图导出；后端：V1.0 `service/photo_album.go` 感知哈希相似检测+7 天自动精选 |
| F14 | 家人评论 & 点赞（仅家人可见，非公开）| §7.3 权限矩阵对齐；P1 V1.0 | 前端：`pages/Timeline/components/RecordCard/CommentSection.tsx`；后端：V1.0 新增 `record_comment` + `record_like` 两表+审计日志 |
| F15 | 一键打印纪念册（高清 PDF 导出 + 自动排版 + 手动调页）| §3.2 选型#3 前端优先+后端 chromedp 兜底；P1 V1.0 | 前端：`pages/PrintBook/`（5 步向导+手动拖页+≥300 DPI CMYK）；后端：V1.1 `service/print_book.go` chromedp server 渲染兜底 |
| F16 | AI 周记/月报（LLM 自动写总结）| P2 V2.0；复用项目现有 `dal/rpc/llm` 接入 | 前端：`pages/AIWeekly/`；后端：V2.0 `service/ai_weekly.go` 读本周记录→调 LLM→存草稿→人再编辑 |
| F17 | 家族树 + 多宝宝 + 父母档案 + 老照片扫描 | P2 V2.0；DB 新增 `family_tree_node` 等 | 前端：`pages/FamilyTree/`（树形结构+OCR）；后端：V2.0 `service/family_tree.go` |
| F18 | 实体物数字化（脚印/胎毛/出生证/疫苗本）| P2 V2.0；复用 F02 record type=7 + sha256 哈希存证 | 前端：`pages/PhysicalItem/`；后端：V2.0 `service/physical_item.go` |
| F19 | PWA 离线 + 移动端深度适配 | P2 V2.0；前端 Vite PWA 插件 + Service Worker | 前端：`vite.config.ts` 加 `vite-plugin-pwa` + `sw.ts` 拦截静态资源+IndexedDB 写记录；断网能写、能看已缓存、恢复网络自动增量同步 |
| F20 | 端到端加密（E2EE，宝宝档案级密钥）| P2 V2.0；技术选型独立安全 RD | 前端：12 词 BIP-39 助记词→浏览器端 AES-GCM 加密；后端仅存密文；本次 TD 仅声明占位，实现见后续安全 RD |
| F21 | 账号管理（登录 / 创建账号）| §4.3 API-20~23 + §4.5 导航栏展示 | 前端：`pages/Account/` 登录后把 username、identity 写入 `snow_account`；`components/Navbar.tsx` 展示「身份 · 用户名」 |
| F22 | 首次创建手账 | §4.4 API-24 + §5.1 表 0b | 前端：`pages/BabyHome/JournalCreate.tsx`（登录后、尚无手账才出现）；后端：`service/journal.go` + `handler/journal.go` |
| F23 | 成长足迹地图 + 逆地理 | §3.2 选型#10；§4.1 API-25/26；§4.6；§6.2 Map 页 | 前端：`pages/Map/`（Leaflet + Stamen Watercolor 水彩底图 + 桃粉心形标记）+ `RecordComposer` 发布前调逆地理；后端：`GET /snow/record/map_points`、`GET /snow/record/reverse_geocode`；`repo/rpc/geocode` 代理 Nominatim；Create/Update 在 location 空时服务端再兜底逆地理 |

---

## 3. 整体架构

### 3.1 系统分层图（严格对齐本项目 directory-structure-spec.md）

```
┌──────────────────────────────────────────────────────────┐
│ 前端 React SPA (front_end/snow_world/)                    │
│  Pages: BabyHome │ Timeline │ Milestone │ Growth         │
│         Family  │ Backup   │ PrintBook（V1.0）            │
│  存储：IndexedDB（V0.1 纯前端模式，不经过后端）            │
│  PWA：Service Worker 离线缓存（V2.0 F19 增强）            │
│  静态资源：assets/who/ × 6 份 WHO JSON                   │
└────────────────────────┬─────────────────────────────────┘
                         │ CORS 开放 HTTP JSON（Go :8882）
                         │   路由分组（router.go 新增 6 组）：
                         │   - /snow/account/*    (API-20~23，register/login 不挂登录)
                         │   - /snow/journal/*    (API-24，挂登录)
                         │   - /snow/baby/*       (API-01~03)
                         │   - /snow/record/*     (API-04~08)
                         │   - /snow/milestone/*  (API-09~10)
                         │   - /snow/growth/*     (API-11~12)
                         │   - /snow/family/*     (API-13~16)
                         │   - /snow/backup/*     (API-17~19)
                         │   - /snow/picture/*    (复用现有上传)
┌────────────────────────▼─────────────────────────────────┐
│ HTTPServer (Gin :8882)                                    │
│   server.go → middleware (common + param)                 │
│   router.go LoadRouter 新增 6 组路由 Group                │
│   controller/handler/ 新增 baby.go record.go milestone.go │
│                     growth.go family.go backup.go         │
│   中间件新增：RequireLogin + RequireBabyRole              │
└────────────────────────┬─────────────────────────────────┘
                         │ context.GetContext() 池
                         │ logger.Notice / views.GetErrInfoFromErr
┌────────────────────────▼─────────────────────────────────┐
│ Service 层（business logic）                              │
│   service/account.go   ← AccountService (注册/登录/会话)   │
│   service/journal.go   ← JournalService (首次创建手账)     │
│   service/baby.go      ← BabyService (CRUD + 生肖星座)    │
│   service/record.go    ← RecordService (CRUD + 筛选)      │
│   service/milestone.go ← MilestoneService (预置 40+ 标记) │
│   service/growth.go    ← GrowthService (录入+WHO 插值)    │
│   service/family.go    ← FamilyService (邀请+限流+权限)   │
│   service/backup.go    ← BackupService (zip 流式+校验)    │
│   service/task/task.go ← 注册 BackupTask 后台 goroutine   │
└───────┬───────────────────┬───────────────────┬────────────┘
        │                   │                   │
┌───────▼───────┐  ┌────────▼───────┐  ┌────────▼──────────┐
│ MySQL 3306    │  │ SeaweedFS      │  │ dal/rpc/llm       │
│ (主存储：     │  │ (对象存储：     │  │ (可选：F16 AI 周记 │
│  §5.1 9 张表) │  │  图片/视频/zip) │  │  V2.0 P2)         │
└───────────────┘  └────────────────┘  └───────────────────┘
```

### 3.2 技术选型说明

> 只列「本 RD 有新增 / 有争议」的选型。沿用本项目既有技术栈（Go+Gin+React+Vite+TS+MySQL+SeaweedFS）不必重复写。

| # | 选型点 | 选 A | 选 B | 最终选择 | 理由 |
|---|-------|-----|-----|---------|-----|
| 1 | 图表库 | ECharts | Recharts | **ECharts** | 成长曲线要叠加 WHO 百分位多条线，ECharts markLine/markArea 原生好画；按需加载体积可控（~300KB gzip） |
| 2 | 前端图片压缩 | browser-image-compression | 自写 Canvas | **browser-image-compression** | 支持 Web Worker，不阻塞主线程；已有成熟方案，轮子别自己造 |
| 3 | PDF 打印（F15 V1.0）| 前端 jsPDF + html2canvas | 后端 chromedp 渲染 | **前端优先 + 后端兜底** | MVP 先前端直接 `window.print()` 出 A4；P1 排版精致再上 chromedp server |
| 4 | 富文本编辑 | Tiptap（ProseMirror）| Markdown 极简 | **Markdown 极简** | 移动端 Markdown 更稳、迁移成本为零；复杂富文本 V2.0 再上 Tiptap |
| 5 | 家人验证码发送 | 阿里云/腾讯云短信 | **前端纯本地验证码（无需短信）** | **前端纯本地** | MVP 家庭场景：6 位数字验证码，链接走微信，24h 一次性；零成本+合规 |
| 6 | 后端 zip 导出并发 | 顺序写 | 4 路并发读 + 1 串行写 | **4 路并发读 + 1 串行写** | 复用 `dal/db/seaweedfs` ImportLocalDir 既有的 4 并发模式；zip 文件本身不能并发写 |
| 7 | 导出导入任务队列 | 引入独立 MQ（Redis/Rabbit）| MySQL backup_task 表 + 单 goroutine 轮询 | **MySQL + goroutine** | 本项目目前无 MQ；任务量级≤10/天，轮询足够 |
| 8 | 全文搜索（F05）| MySQL LIKE + 全文索引 | 引入 ES | **MySQL LIKE（V0.2）→ ES（V2.0）** | MVP 数据量≤1万条 LIKE 足够；现有项目已有 ES 接入（RD002），V2.0 迁移 |
| 9 | 登录态 | JWT 无状态 | 服务端 session token | **随机 token + `user_session` 表** | 可主动失效；密码用 bcrypt，不明文 |
| 10 | 地图瓦片 + 逆地理（F23）| MapLibre 矢量自绘 / 高德 SDK | Leaflet + OSM 灰蓝街道 | **Leaflet + Stamen Watercolor（Cooper Hewitt 托管）；逆地理仍走后端 Nominatim** | Watercolor 是水彩卡通底图，无 Key、不依赖 WebGL。MapLibre 矢量方案在部分环境会空白，故回退 Leaflet。GPS 逆地理仍不直连前端 |

---

## 4. 接口设计（HTTP API）

> **强制约定**：所有接口路径前缀 `/snow/<领域>/<动作>`；统一响应格式：
> ```json
> { "code": 0, "msg": "OK", "request_id": "<ctx.Logid>", "data": {...} }
> ```
> `code != 0` 为失败，`msg` 人类可读（中文，给前端 toast 直接显示）。
> 所有 Handler 严格按 §7.1 模板：`ctx := context.GetContext()` → `defer logger.Notice + PutContext`。

### 4.1 接口总表

| 编号 | 接口名 | 方法 | 路径 | 对应 F | 需要鉴权 | 幂等 | 说明 |
|------|-------|------|------|-------|---------|-----|-----|
| API-01 | 创建宝宝档案 | POST | `/snow/baby/create` | F01 | ✅ 登录 | ✅ | 当前手账未删除宝宝数已达 `max_baby_count` 则 409「这本手账最多 N 个宝宝」；还没有手账则 400；成功返回 baby_id |
| API-02 | 更新宝宝档案 | POST | `/snow/baby/update` | F01 | ✅（仅 owner）| ✅ | 部分字段 patch，传什么改什么 |
| API-03 | 宝宝列表 | GET | `/snow/baby/list` | F01 | ✅ 登录 | ✅ | 返回当前用户作为 owner 或成员能看到的手账里的宝宝 |
| API-04 | 发布记录 | POST | `/snow/record/create` | F02/F03/F04 | ✅（协同成员/主账号）| ❌（新建=新 id）| 图片/视频先复用 `/snow/picture/upload` 上传拿 storage_key 数组；本接口只传 storage_key + 元信息 |
| API-05 | 编辑记录 | POST | `/snow/record/update` | F02 | ✅（仅本人/主账号）| ✅ | patch 语义 |
| API-06 | 删除记录 | POST | `/snow/record/delete` | F02 | ✅ 仅记录创建者 | ✅ | 仅 `record.publisher_user_id == 当前 user_id` 可删；手账 owner 删别人的记录也是 403。软删除 `deleted_at`。前端无按钮时也不应发出请求 |
| API-07 | 时间轴列表 | GET | `/snow/record/list` | F05 | ✅ | ✅ | 完整筛选参数见 §4.2 |
| API-08 | 记录详情 | GET | `/snow/record/detail` | F05 | ✅ | ✅ | ?record_id=xxx；含 media 完整列表+评论（F14 V1.0） |
| API-09 | 标记里程碑 | POST | `/snow/milestone/mark` | F06 | ✅（仅本人/主账号）| ✅ | 重复标记=覆盖（uk_baby_milestone 唯一约束） |
| API-10 | 里程碑库（预设+自定义+达成）| GET | `/snow/milestone/list` | F06 | ✅ | ✅ | ?baby_id=xxx；返回 6 阶段 Tab 分组 |
| API-11 | 录入成长数据 | POST | `/snow/growth/add` | F07 | ✅（owner/member）| ✅（uk_growth 唯一）| 同一天同一宝宝再录入=覆盖更新；BMI 自动算冗余写 |
| API-12 | 成长曲线数据（含 WHO 百分位线）| GET | `/snow/growth/curve` | F07 | ✅ | ✅ | Query：baby_id + metric=height/weight/head + age_range=24m/36m/120m |
| API-13 | 邀请家人（生成链接+验证码）| POST | `/snow/family/invite` | F08 | ✅（仅 owner）| ❌（每次生成新 token）| 返回 invite_url + token + verify_code；24h 一次性 |
| API-14 | 接受邀请 | POST | `/snow/family/join` | F08 | ✅ 必须已登录 | ✅ | token + verify_code；`used_by_user_id` = 当前账号；进入邀请中的同一个 journal_id |
| API-20 | 创建账号 | POST | `/snow/account/register` | F21 | ❌ | ✅（用户名唯一）| body：username、identity、password；成功返回 user_id |
| API-21 | 登录 | POST | `/snow/account/login` | F21 | ❌ | ❌ | 成功返回 `token`、`user_id`、`username`、`identity`。前端据此在导航栏展示身份中文和用户名 |
| API-22 | 退出 | POST | `/snow/account/logout` | F21 | ✅ | ✅ | 作废当前 session token |
| API-23 | 当前账号 | GET | `/snow/account/me` | F21 | ✅ | ✅ | 返回 user_id、username、identity；若已有手账再带 journal_id、name、max_baby_count、opening_text、baby_count；joined 列表是 journal_id |
| API-24 | 首次创建手账 | POST | `/snow/journal/create` | F22 | ✅ 登录 | ✅（每账号最多 1 本）| body：name、max_baby_count、opening_text；已有未删除手账则 409 |
| API-15 | 家人成员列表 | GET | `/snow/family/members` | F08 | ✅（owner/member/readonly）| ✅ | ?baby_id=xxx；显示角色+加入时间+最后活跃 |
| API-16 | 移除家人 / 改角色 | POST | `/snow/family/update_member` | F08 | ✅（仅 owner）| ✅ | 移除 = `removed_at=NOW()` 软删除；移交所有权仅允许 1 次且不可逆 |
| API-17 | 全量导出任务（发起）| POST | `/snow/backup/export` | F09 | ✅（仅 owner）| ❌（每次新任务；可幂等同一 export_token）| 异步；提交任务返回 task_id；params：with_media=true/false |
| API-18 | 导出进度查询 | GET | `/snow/backup/export_status` | F09 | ✅ | ✅ | ?task_id=xxx；status=pending/progress/done/failed；progress_pct；done 时返回 download_url + sha256 |
| API-19 | 导入恢复（zip 文件上传）| POST | `/snow/backup/import`（multipart/form-data）| F09 | ✅（仅 owner）| ✅（按 record_id 幂等 UPSERT）| 先 sha256 校验 manifest 每个文件；篡改 1B 立即中断；返回报告 added/skipped/conflicts |
| API-25 | 地图打点列表 | GET | `/snow/record/map_points` | F23 | ✅ 读权限 | ✅ | Query：`baby_id`；只返回未删除且 lat/lng 合法的记录摘要，供地图打点 |
| API-26 | 逆地理 | GET | `/snow/record/reverse_geocode` | F23 | ✅ 登录 | ✅（同坐标可缓存）| Query：`lat`、`lng`；返回 `place` 文案；失败 `error_code != 0`，前端/发布流程不阻塞 |

### 4.2 关键接口详情

#### API-07 GET `/snow/record/list` 时间轴列表

**Query Params：**

| 参数 | 类型 | 必填 | 说明 |
|-----|------|------|-----|
| baby_id | bigint | ✅ | |
| page | int | 默认 1 | 从 1 开始 |
| size | int | 默认 20，最大 100 | 防止一次拉太多 |
| time_start | string(YYYY-MM-DD) | ❌ | publish_at >= time_start 00:00:00 |
| time_end | string(YYYY-MM-DD) | ❌ | publish_at <= time_end 23:59:59 |
| publisher_user_id | bigint[]（逗号分隔）| ❌ | 发布人筛选（OR 逻辑） |
| types | int[]（逗号分隔）| ❌ | 1=图文 2=视频 3=纯文 4=成长数据 5=里程碑（OR） |
| tags | string[]（逗号分隔）| ❌ | 标签名（不含 #）；大小写不敏感 |
| tag_logic | enum AND/OR | 默认 AND | tags 之间的组合逻辑 |
| keyword | string | ❌ | 全文搜 content + tag_name；300ms 防抖前端做；V0.2 MySQL LIKE，V2.0 ES |

**Response `data`：**

```json
{
  "total": 1234,
  "page": 1,
  "size": 20,
  "records": [
    {
      "id": 1001,
      "type": 1,
      "publisher": {
        "user_id": 1,
        "username": "mama",
        "identity": 2,
        "identity_label": "妈妈"
      },
      "content": "今天终于会翻身啦！😆 #第一次 #会翻身",
      "media": [
        {
          "id": 5001,
          "media_type": 1,
          "url": "https://seaweedfs/records/99/202609/abc123.jpg",
          "sha256": "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
          "size_bytes": 1024000,
          "width_px": 2000,
          "height_px": 1500,
          "mime": "image/jpeg",
          "sort_index": 0
        }
      ],
      "tags": ["第一次", "会翻身"],
      "mood": "😆",
      "weather": "☀️",
      "location": "家里",
      "location_lat": 39.9042,
      "location_lng": 116.4074,
      "publish_at": "2026-09-08T21:35:00+08:00",
      "milestone_code": null,
      "like_count": 3,
      "comment_count": 1,
      "created_at": "2026-09-08T21:36:02+08:00",
      "updated_at": "2026-09-08T21:36:02+08:00"
    }
  ]
}
```

#### API-17/18/19 导出导入（异步任务模型）

> **为什么设计异步**：1000 条记录 + 3000 图的 zip 生成 1~3 分钟，同步超时。

- **任务存储**：MySQL 表 `backup_task`（§5.1 表 9），字段含 status/progress_pct/params_json/result_json。
- **任务调度**：后端启动时 `service/task/task.go` 注册 1 个 `BackupWorker` goroutine，每 `conf.task_poll_interval_seconds`（默认 10 秒）轮询一次 `status=pending` 的任务，取一条 `FOR UPDATE SKIP LOCKED` 执行（MySQL 8）。
- **并发**：导出 4 路并发读 SeaweedFS 对象（复用项目既有的 4 并发模式），zip writer 1 路串行写（zip 格式不能并发写）。
- **幂等**：同一 `baby_id + params_hash` 10 分钟内重复提交 API-17，返回同一个 task_id（防用户连点）。
- **清理**：临时 zip 文件 24h 自动 `find $tmp_dir -mtime +1 -delete`；backup_task 表 30 天前的数据归档。

---

## 4.3 账号接口（F21）

身份枚举（请求与库内都用数字，展示用中文）：

| identity | 中文 |
|----------|------|
| 1 | 爸爸 |
| 2 | 妈妈 |
| 3 | 爷爷 |
| 4 | 奶奶 |
| 5 | 姥姥 |
| 6 | 姥爷 |
| 7 | 宠物 |

**API-20** `POST /snow/account/register`

```json
{ "username": "mama", "identity": 2, "password": "********" }
```

- 用户名 trim 后 2～32 字；`LOWER(username)` 唯一，冲突返回「用户名已存在」
- 密码 ≥ 8 位，只存 bcrypt，响应里不回密码
- 成功：`{ "user_id": 15, "username": "mama", "identity": 2 }`。`user_id` 即账号唯一 ID

**API-21** `POST /snow/account/login`

```json
{ "username": "mama", "password": "********" }
```

- 成功写入 `user_session`（`token` 32 字节 hex，默认 30 天），响应带 `token`、`user_id`、`username`、`identity`
- 用户名不存在或密码错：同一句「用户名或密码错误」，HTTP 仍走项目统一 `error_code != 0`
- 之后请求头：`Authorization: Bearer <token>`
- 前端把 `username`、`identity` 和 token 一起存进 `localStorage.snow_account`。导航栏用身份枚举表换成中文，展示「妈妈 · mama」。`GET /snow/account/me` 用来刷新后核对，字段与登录响应一致。退出登录清空这段展示

`/snow/account/register`、`/snow/account/login` 公开。`/snow/journal/*`、`/snow/baby/*`、`/snow/record/*`、`/snow/family/join` 全部先过 `RequireLogin`。未带或 token 失效 = 未登录，前端回到登录/创建页。`owner_user_id` 由服务端按 session 写入，不信客户端。

---

## 4.4 首次创建手账（F22）

只允许「当前账号还没有未删除手账」时调用。已加入别人手账的账号也不能调用。

**API-24** `POST /snow/journal/create`

```json
{ "name": "看看的第一年", "max_baby_count": 2, "opening_text": "从今天开始记" }
```

| 字段 | 校验 |
|------|------|
| name | trim 后 1～20 字，否则 400 |
| max_baby_count | 整数，只能是 1、2、3、4、5，否则 400 |
| opening_text | trim 后 1～80 字，否则 400 |

- 该账号已有 `deleted_at=0` 的手账：409「已经有一本手账了」
- 成功：`{ "journal_id": 1, "name": "看看的第一年", "max_baby_count": 2, "opening_text": "从今天开始记" }`
- 本版没有更新接口。手账名、上限、开篇语创建后只读

`GET /snow/account/me` 在已有手账时多返回 `journal_id`、`name`、`max_baby_count`、`opening_text`、`baby_count`。没有手账则这几项为空，前端据此决定要不要展示创建表单。

创建宝宝（API-01）前先查这本手账：没有手账返回 400；`baby_count >= max_baby_count` 返回 409，文案「这本手账最多 N 个宝宝」。

---

## 4.5 发布者、删除按钮、登录身份（v1.3）

不新增表，不新增接口。`record.publisher_user_id` 已有；账号身份已在 `user_account.identity`。

**发布（API-04）**

- 请求体不接受发布者。即使客户端传了 `publisher_user_id`，Create 也丢弃，改写为当前 session 的 `user_id`
- 成功响应除 `record_id` 外，带上 `publisher`：`user_id`、`username`、`identity`、`identity_label`
- 列表（API-07）每条记录同样带这个对象。`identity_label` 由服务端按 §4.3 枚举转成中文，前端不自己猜
- 发布页在提交前只读展示「将以 {identity_label} · {username} 发布」

**删除（API-06）**

- 允许条件只有一条：`record.publisher_user_id == 当前 user_id`。手账 owner、其他成员、只读都不可以删别人的记录，返回现有无权限错误
- 前端：时间轴卡片比较 `publisher.user_id` 与 `snow_account.userId`，相等才渲染「删除」。点下去先确认，再 `POST /snow/record/delete`，body `{ "id": record_id }`
- 列表刷新后不再出现该条

**登录身份展示**

- `Navbar` 在有 session 时渲染「{identity_label} · {username}」，没有 session 时不渲染
- 身份中文与 §4.3 表一致。数字身份不要直接显示

---

## 4.6 地图打点与逆地理（F23 / v1.4）

不改表结构：复用 `record.location` / `location_lat` / `location_lng`。

#### API-25 GET `/snow/record/map_points`

**Query：** `baby_id`（必填）

**规则：**

- 鉴权：`RequireLogin` + 对该 `baby_id` 至少读权限（与 API-07 相同）
- SQL：`deleted_at=0` 且 `location_lat`/`location_lng` 均非 NULL、非 0，且在合法范围内
- 单次最多返回 500 条（按 `publish_at` 降序）；超出不分页，地图场景够用
- 响应字段：`id`、`type`、`title`、`content`（服务端截断到 40 字）、`location`、`location_lat`、`location_lng`、`publish_at`、`publisher`（同 API-07）

#### API-26 GET `/snow/record/reverse_geocode`

**Query：** `lat`、`lng`（必填，浮点）

**规则：**

- 鉴权：仅需登录（不绑 baby，避免发布草稿阶段还没有权限上下文时卡住）
- 后端 `repo/rpc/geocode` 请求 Nominatim `reverse?format=jsonv2&lat=&lon=&accept-language=zh-CN`
- 进程内按「保留 4 位小数的坐标键」缓存成功结果，TTL 24h，降低配额压力
- 成功：`{ "place": "北京市朝阳区…" }`，长度截断 ≤ 256
- 失败：参数非法 / 上游超时 / 无结果 → 非 0 `error_code`，文案可读；Create 流程忽略该错误继续存

**Create / Update 兜底（API-04/05）**

- 若请求带合法 lat/lng，且 `location` 为空（或匹配 `^\s*-?\d+(\.\d+)?\s*,\s*-?\d+(\.\d+)?\s*$` 坐标兜底串）→ 服务端同步调用逆地理一次，成功则写入 `location`
- 上游失败：仍保存 lat/lng，`location` 可空

**前端**

- `pages/Map/Map.tsx` + `Map.css`：Leaflet 加载 `https://watercolormaps.collection.cooperhewitt.org/tile/watercolor/{z}/{x}/{y}.jpg`。标记用桃粉心形 `divIcon`，弹层奶粉白圆角；挂载后 `invalidateSize` 避免容器高度为 0。数据仍来自 `map_points`；popup → 跳 `/baby/timeline/:babyId`。不加 Key、不改打点接口。署名：Stamen Design / OpenStreetMap
- `RecordComposer`：EXIF/手填得到 lat/lng 且地点空时，先调 API-26 预填，用户可改；保存仍走 API-04/05

---

## 5. 数据模型设计

### 5.1 数据库表（MySQL 8.0，InnoDB，utf8mb4 / utf8mb3 兼容现有）

#### 表 0：`user_account` + `user_session`（F21）

**user_account：**

| 列名 | 类型 | 约束 | 说明 |
|------|------|-----|-----|
| id | BIGINT UNSIGNED | PRIMARY KEY AUTO_INCREMENT | 账号唯一 ID，创建后返回，不复用 |
| username | VARCHAR(32) | NOT NULL | 展示用原样 |
| username_key | VARCHAR(32) | NOT NULL, UNIQUE `uk_username` | `LOWER(TRIM(username))`，用来判重 |
| identity | TINYINT | NOT NULL | 1 爸爸 2 妈妈 3 爷爷 4 奶奶 5 姥姥 6 姥爷 7 宠物 |
| password_hash | VARCHAR(128) | NOT NULL | bcrypt，禁止明文 |
| created_at | BIGINT UNSIGNED | NOT NULL | unix ms，与现有宝宝表时间戳风格一致 |
| deleted_at | BIGINT UNSIGNED | NOT NULL DEFAULT 0 | 0=有效 |

**user_session：**

| 列名 | 类型 | 约束 | 说明 |
|------|------|-----|-----|
| id | BIGINT UNSIGNED | PRIMARY KEY AUTO_INCREMENT | |
| user_id | BIGINT UNSIGNED | NOT NULL, INDEX | → user_account.id |
| token | CHAR(64) | NOT NULL, UNIQUE `uk_token` | 登录签发 |
| expire_at | BIGINT UNSIGNED | NOT NULL | |
| created_at | BIGINT UNSIGNED | NOT NULL | |

#### 表 0b：`journal`（手账，F22）

一本手账是容器，宝宝档案挂在它下面。每个账号最多 1 本未删除手账。

| 列名 | 类型 | 约束 | 说明 |
|------|------|-----|-----|
| id | BIGINT UNSIGNED | PRIMARY KEY AUTO_INCREMENT | journal_id |
| owner_user_id | BIGINT UNSIGNED | NOT NULL, INDEX `idx_owner` | → user_account.id；代码层保证每个 id 最多 1 条 `deleted_at=0` |
| name | VARCHAR(64) | NOT NULL | 手账名，1～20 字 |
| max_baby_count | TINYINT UNSIGNED | NOT NULL | 只能是 1～5 |
| opening_text | VARCHAR(255) | NOT NULL | 开篇描述，1～80 字 |
| created_at | BIGINT UNSIGNED | NOT NULL | unix ms |
| deleted_at | BIGINT UNSIGNED | NOT NULL DEFAULT 0 | 0=有效 |

#### 表 1：`baby_profile`（宝宝档案）— F01

| 列名 | 类型 | 约束 | 说明 |
|------|------|-----|-----|
| id | BIGINT UNSIGNED | PRIMARY KEY AUTO_INCREMENT | |
| journal_id | BIGINT UNSIGNED | NOT NULL, INDEX `idx_journal` | → journal.id；同一手账下未删除行数不得超过 `journal.max_baby_count` |
| owner_user_id | BIGINT UNSIGNED | NOT NULL, INDEX `idx_owner` | → user_account.id；等于这本手账的 owner，不单独再限「一人一本宝宝」 |
| name | VARCHAR(64) | NOT NULL | 大名 |
| nickname | VARCHAR(64) | NULL | 小名 |
| gender | TINYINT | NOT NULL DEFAULT 3 | 1=男 2=女 3=保密 |
| birth_date | DATE | NOT NULL | 公历 |
| birth_time | TIME | NULL | 精确到分 |
| avatar_media_id | BIGINT UNSIGNED | NULL | → record_media.id（代码层关联，可空，不做 FK） |
| zodiac_sign | VARCHAR(16) | NULL | 生肖（冗余；代码按 birth_date 计算，写入钩子预填） |
| constellation | VARCHAR(16) | NULL | 星座（同上冗余） |
| birth_weight_g | INT UNSIGNED | NULL | 出生体重克 |
| birth_height_cm | DECIMAL(4,1) | NULL | 出生身长 |
| birth_place | VARCHAR(128) | NULL | |
| created_at | DATETIME | NOT NULL DEFAULT CURRENT_TIMESTAMP | |
| updated_at | DATETIME | NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP | |
| deleted_at | DATETIME | NULL | 软删除；所有业务查询 `WHERE deleted_at IS NULL` |

**唯一性**：UNIQUE KEY `uk_owner_name_birth` (`owner_user_id`, `name`, `birth_date`, `deleted_at`) — 同一主账号下同名+同生日=重复宝宝（允许软删除后重建同名）。

#### 表 2：`record`（成长记录）— F02/F03/F04

| 列名 | 类型 | 约束 | 说明 |
|------|------|-----|-----|
| id | BIGINT UNSIGNED | PRIMARY KEY AUTO_INCREMENT | |
| baby_id | BIGINT UNSIGNED | NOT NULL | → baby_profile.id |
| publisher_user_id | BIGINT UNSIGNED | NOT NULL | 记录创建者。发布时写入当前登录 user_id，不信客户端。删除只允许这一列等于当前用户 |
| type | TINYINT | NOT NULL | 1=图文 2=视频 3=纯文 4=成长数据 5=里程碑 6=时光胶囊(V2) 7=实体物(V2) |
| content | MEDIUMTEXT | NULL | 正文 Markdown，最长 5000 字（代码层校验，DB 冗余放宽） |
| mood | VARCHAR(16) | NULL | emoji 字面量，如 😆（8 个固定枚举） |
| weather | VARCHAR(16) | NULL | ☀️/🌧️… 9 种 |
| location | VARCHAR(256) | NULL | 展示文案，如「家里」「朝阳公园」 |
| location_lat | DECIMAL(10,7) | NULL | 纬度（-90~90，代码层校验） |
| location_lng | DECIMAL(10,7) | NULL | 经度（-180~180） |
| publish_at | DATETIME | NOT NULL | 用户可填过去时间；**默认 NOW()；代码层强校验不可 > NOW()** |
| milestone_code | VARCHAR(32) | NULL | 关联里程碑；NULL=未关联 |
| created_at | DATETIME | NOT NULL DEFAULT CURRENT_TIMESTAMP | |
| updated_at | DATETIME | NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP | |
| deleted_at | DATETIME | NULL, INDEX `idx_deleted` | 软删除 24h 可撤销 |

**核心索引**（§5.2 单独总结）：`idx_baby_publish` (`baby_id`, `publish_at` DESC) — 90% API-07 请求走它。

#### 表 3：`record_media`（记录 ↔ 图片/视频 多对一）— F02

| 列名 | 类型 | 约束 | 说明 |
|------|------|-----|-----|
| id | BIGINT UNSIGNED | PRIMARY KEY AUTO_INCREMENT | |
| record_id | BIGINT UNSIGNED | NOT NULL, INDEX `idx_record` | → record.id；可空（头像未关联 record 的情况用 NULL） |
| baby_id | BIGINT UNSIGNED | NOT NULL, INDEX `idx_baby` | 方便按宝宝批量清理 |
| media_type | TINYINT | NOT NULL | 1=图 2=视频 |
| storage_key | VARCHAR(512) | NOT NULL | SeaweedFS path，如 `records/<baby_id>/202609/<sha256>.jpg`；**禁止硬编码 Filer Host**，URL 由 `dal/db/seaweedfs/client.go PublicURL()` 拼 |
| sha256 | CHAR(64) | NOT NULL, UNIQUE KEY `uk_sha256` | **去重键 + 完整性校验双用途**；UNIQUE 捕获并发写入冲突 |
| size_bytes | BIGINT UNSIGNED | NOT NULL | |
| width_px | INT UNSIGNED | NULL | 图片才有 |
| height_px | INT UNSIGNED | NULL | 图片才有 |
| duration_seconds | INT UNSIGNED | NULL | 视频才有 |
| mime | VARCHAR(64) | NOT NULL | 入库前必须 512 字节 MIME sniff（§7.2 Hard Rule）；禁止信任扩展名 |
| exif_json | JSON | NULL | 拍摄时间 / GPS / 相机型号；前端上传时解析填入 |
| sort_index | TINYINT UNSIGNED | NOT NULL DEFAULT 0 | 同一 record_id 内排序；0=第一张 |
| created_at | DATETIME | NOT NULL DEFAULT CURRENT_TIMESTAMP | |

**去重策略（强制）**：写入前先 `SELECT id, storage_key FROM record_media WHERE sha256 = ?` → 命中 = 复用 storage_key，不再写 SeaweedFS；并发冲突用 `UNIQUE uk_sha256` 捕获 Duplicate → 退化为 SELECT 复用。

#### 表 4：`tag_definition` + `record_tag`（标签系统 F03）

**tag_definition：**

| 列名 | 类型 | 约束 | 说明 |
|------|------|-----|-----|
| id | BIGINT UNSIGNED | PRIMARY KEY AUTO_INCREMENT | |
| baby_id | BIGINT UNSIGNED | NOT NULL, INDEX `idx_baby` | **标签按宝宝隔离，不跨宝宝复用** |
| tag_name | VARCHAR(32) | NOT NULL | 不含 `#`，写入时自动去头 trim |
| preset_code | VARCHAR(32) | NULL | 预设识别码（`first_time` / `full_moon` 等）；NULL=自定义 |
| usage_count | INT UNSIGNED | NOT NULL DEFAULT 0 | 展示用计数，异步定期更新（不事务强一致） |
| created_at | DATETIME | NOT NULL DEFAULT CURRENT_TIMESTAMP | |

UNIQUE KEY `uk_baby_tag` (`baby_id`, `tag_name`)。

**record_tag：** 多对多联结表

| 列名 | 类型 | 约束 |
|------|------|-----|
| record_id | BIGINT UNSIGNED | NOT NULL |
| tag_id | BIGINT UNSIGNED | NOT NULL |
| created_at | DATETIME | DEFAULT CURRENT_TIMESTAMP |

PRIMARY KEY (`record_id`, `tag_id`) + INDEX `idx_tag_id` (`tag_id`)。

#### 表 5：`milestone_definition` + `milestone_achievement`（里程碑 F06）

**milestone_definition：**

| 列名 | 类型 | 约束 | 说明 |
|------|------|-----|-----|
| id | BIGINT UNSIGNED | PRIMARY KEY AUTO_INCREMENT | |
| scope | ENUM('preset','custom') | NOT NULL DEFAULT 'preset' | 系统预置 / 自定义 |
| baby_id | BIGINT UNSIGNED | NULL, INDEX | custom 才非空；preset 全宝宝共享 = NULL |
| stage | VARCHAR(16) | NOT NULL | 0-1m / 2-4m / 5-8m / 9-15m / 16-24m / 3y+ 共 6 阶段 |
| code | VARCHAR(32) | NOT NULL, UNIQUE KEY `uk_code` | 如 `first_smile` / `roll_over` |
| title | VARCHAR(64) | NOT NULL | 如「第一次会翻身」 |
| description | VARCHAR(512) | NULL | 详细描述 |
| icon | VARCHAR(32) | NULL | emoji 字面量 🏆/🎊/🦶 |
| sort_order | INT | NOT NULL DEFAULT 0 | 同 stage 内顺序 |
| created_at | DATETIME | DEFAULT CURRENT_TIMESTAMP | |

**预置数据（强制）**：`service/data/sqldb/db.go InitMysql` 启动时 **INSERT IGNORE** 40+ 条 0~24 月标准里程碑（具体清单与 PRD §3.4.3 对齐）。

**milestone_achievement：**

| 列名 | 类型 | 约束 | 说明 |
|------|------|-----|-----|
| id | BIGINT UNSIGNED | PRIMARY KEY AUTO_INCREMENT | |
| baby_id | BIGINT UNSIGNED | NOT NULL | |
| milestone_id | BIGINT UNSIGNED | NOT NULL, INDEX | |
| achieved_at | DATETIME | NOT NULL | |
| linked_record_id | BIGINT UNSIGNED | NULL | → record.id；可空（手动标记不关联记录） |
| created_by | BIGINT UNSIGNED | NOT NULL | 标记人 user_id |
| created_at | DATETIME | DEFAULT CURRENT_TIMESTAMP | |

UNIQUE KEY `uk_baby_milestone` (`baby_id`, `milestone_id`) — 同一宝宝同一里程碑只能一条达成。

#### 表 6：`growth_record`（身高体重头围 F07）

| 列名 | 类型 | 约束 | 说明 |
|------|------|-----|-----|
| id | BIGINT UNSIGNED | PRIMARY KEY AUTO_INCREMENT | |
| baby_id | BIGINT UNSIGNED | NOT NULL, INDEX | |
| record_date | DATE | NOT NULL | 记录日期 |
| height_cm | DECIMAL(4,1) | NULL | 身高；NULL=未录入 |
| weight_kg | DECIMAL(5,2) | NULL | 体重；NULL=未录入 |
| head_circumference_cm | DECIMAL(4,1) | NULL | 头围；NULL=未录入 |
| bmi_auto | DECIMAL(4,1) | NULL | 写入时代码自动算 `weight_kg / (height_m^2)`；仅缓存 |
| source | TINYINT | NOT NULL DEFAULT 1 | 1=家测 2=社区儿保 3=医院体检 |
| note | VARCHAR(512) | NULL | |
| created_at | DATETIME | DEFAULT CURRENT_TIMESTAMP | |
| updated_at | DATETIME | DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP | |

**UNIQUE KEY `uk_baby_date` (`baby_id`, `record_date`)** — 同一天同一宝宝再录入 = UPSERT 覆盖更新（幂等语义）。
**代码层校验**：height_cm/weight_kg/head_circumference_cm 三个至少一个 NOT NULL，否则拒绝。

#### 表 7：`family_member`（F08 家人）

| 列名 | 类型 | 约束 | 说明 |
|------|------|-----|-----|
| id | BIGINT UNSIGNED | PRIMARY KEY AUTO_INCREMENT | |
| journal_id | BIGINT UNSIGNED | NOT NULL, INDEX | → journal.id；邀请进的是整本手账，不是单个宝宝 |
| user_id | BIGINT UNSIGNED | NOT NULL, INDEX | → user_account.id；必须是已登录账号，不再匿名发号 |
| role | TINYINT | NOT NULL | 1=owner 主账号 2=member 协同可写 3=readonly 只读访客 |
| nickname | VARCHAR(64) | NOT NULL | 展示昵称 |
| avatar_media_id | BIGINT UNSIGNED | NULL | → record_media.id |
| last_active_at | DATETIME | NULL | 最后活跃时间；用于成员列表排序 |
| joined_at | DATETIME | NOT NULL DEFAULT CURRENT_TIMESTAMP | |
| removed_at | DATETIME | NULL | 软删除式移除；NULL=未移除 |
| removed_by | BIGINT UNSIGNED | NULL | 谁移除的（owner user_id）|

**UNIQUE KEY `uk_journal_user` (`journal_id`, `user_id`, `removed_at`)** — 同一本手账下同一用户仅能一个有效成员。
**约束**：每个 journal_id 必须至少 1 条 role=owner 的记录（代码层校验，不允许 owner 移除自己除非先移交）。

#### 表 8：`invite_token`（F08 邀请凭证）

| 列名 | 类型 | 约束 | 说明 |
|------|------|-----|-----|
| id | BIGINT UNSIGNED | PRIMARY KEY AUTO_INCREMENT | |
| journal_id | BIGINT UNSIGNED | NOT NULL, INDEX | → journal.id |
| invite_role | TINYINT | NOT NULL | 加入后的角色：2=member 3=readonly |
| token | CHAR(32) | NOT NULL, UNIQUE KEY `uk_token` | crypto/rand 32 字节 hex；URL 安全 |
| verify_code | CHAR(6) | NOT NULL | 6 位数字；fallback 验证码 |
| expire_at | DATETIME | NOT NULL, INDEX `idx_expire` | NOW() + 24h；超过即无效 |
| used_by_user_id | BIGINT UNSIGNED | NULL | 一次性；NOT NULL 立即失效 |
| used_at | DATETIME | NULL | |
| fail_count | TINYINT UNSIGNED | NOT NULL DEFAULT 0 | 错误码累计；5 次立即废 token |
| created_by | BIGINT UNSIGNED | NOT NULL | owner user_id |
| created_at | DATETIME | DEFAULT CURRENT_TIMESTAMP | |

#### 表 9：`backup_task`（F09 导出/导入异步任务，API-17~19）

| 列名 | 类型 | 约束 | 说明 |
|------|------|-----|-----|
| id | BIGINT UNSIGNED | PRIMARY KEY AUTO_INCREMENT | |
| baby_id | BIGINT UNSIGNED | NOT NULL, INDEX | |
| owner_user_id | BIGINT UNSIGNED | NOT NULL | |
| task_type | ENUM('export','import') | NOT NULL | |
| status | ENUM('pending','progress','done','failed') | NOT NULL, INDEX `idx_status` | |
| progress_pct | TINYINT UNSIGNED | NOT NULL DEFAULT 0 | 0~100 |
| params_json | JSON | NOT NULL | export: {with_media:bool, time_start, time_end}；import: {conflict_strategy} |
| result_json | JSON | NULL | export: {download_url, total_size_bytes, sha256, record_count, media_count}；import: {added, skipped, conflicts:[…]} |
| error_msg | VARCHAR(1024) | NULL | 失败原因；最多 1024 字 |
| started_at | DATETIME | NULL | |
| finished_at | DATETIME | NULL, INDEX `idx_finished` | |
| created_at | DATETIME | DEFAULT CURRENT_TIMESTAMP | |

### 5.2 索引设计总结（必须覆盖核心查询）

| 表 | 索引 | 类型 | 用途 |
|----|-----|-----|-----|
| baby_profile | `uk_owner_name_birth` | UNIQUE | 幂等创建宝宝；防重复 |
| record | `idx_baby_publish` (baby_id, publish_at DESC) | COMPOSITE | **时间轴核心（API-07）90% 请求走它** |
| record | `idx_baby_publisher` (baby_id, publisher_user_id) | COMPOSITE | 按发布人筛选 |
| record_media | `uk_sha256` | UNIQUE | 去重+并发冲突捕获 |
| record_media | `idx_record` (record_id) + `idx_baby` (baby_id) | INDEX | JOIN / 批量清理 |
| tag_definition | `uk_baby_tag` (baby_id, tag_name) | UNIQUE | 宝宝内标签唯一 |
| record_tag | `(record_id, tag_id)` PK + `idx_tag_id` | PK + INDEX | 标签筛选 JOIN |
| milestone_achievement | `uk_baby_milestone` (baby_id, milestone_id) | UNIQUE | 幂等标记 |
| growth_record | `uk_baby_date` (baby_id, record_date) | UNIQUE | 同日录入幂等 |
| family_member | `uk_journal_user` (journal_id, user_id, removed_at) | UNIQUE | 同一本手账成员唯一 |
| invite_token | `uk_token` (token) + `idx_expire` (expire_at) | UNIQUE + INDEX | 快速查 token+定时清理过期 |
| backup_task | `idx_status` (status) + `idx_finished` (finished_at) | INDEX | 轮询调度 + 归档清理 |

### 5.3 数据迁移方案

#### 首次部署（dev → staging → prod）

- **迁移 SQL 存放**：`service/data/sqldb/migrations/YYYYMMDDHHMMSS_up_baby_growth_9_tables.sql`；配套 `YYYYMMDDHHMMSS_down_baby_growth_9_tables.sql`。
- **执行器**：`service/data/sqldb/db.go` 的 `InitMysql()` 启动时按文件名时间顺序 **自动执行未跑过的 up.sql**（自维护一张 `schema_migrations` 表记录已执行版本号）。
- **DB 迁移硬规则（§9.2 重复，写死）**：
  1. ✅ 允许：`CREATE TABLE` / `ADD COLUMN` / `ADD INDEX` / `MODIFY COLUMN <扩长度>` / `INSERT IGNORE`
  2. ❌ **绝对禁止**：`DROP TABLE` / `ALTER TABLE DROP COLUMN` / `MODIFY COLUMN <缩长度>` / `TRUNCATE`
  3. 所有 `ALTER TABLE` 必须 `ALGORITHM=INPLACE, LOCK=NONE`（MySQL 8 原生支持大部分），线上大表（>100 万行）走 pt-online-schema-change。
- **staging 先演练**：prod 迁移前，staging 必须「执行 up.sql → 全量回归 → 执行 down.sql → 再执行 up.sql」完整演练一遍无报错。

#### 存量迁移（V0.1 纯前端 IndexedDB → V0.2 云协同）

- 流程：前端 `Backup.tsx` 点「一键导出 zip」(V0.1 纯前端实现 zip) → 主账号打开 V0.2 云模式 → 点「一键导入 zip」→ 后端 API-19 调 `BackupService.Import()` → UPSERT 幂等 → 报告 added/skipped/conflicts → 用户逐条确认冲突。
- 冲突策略：用户可选「保留云端」/「覆盖为本地」/「逐条选择」；默认「保留云端，跳过新的」。

---

## 6. 前后端模块落点（精确到文件）

> 严格对照 [directory-structure-spec.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/knowledge/main/directory-structure-spec.md)，禁止乱放。

### 6.1 后端（Go）新增/修改清单

| 文件路径 | 动作（新增/修改） | 职责 | 对应接口 / F |
|---------|-----------------|-----|-------------|
| `conf/snow.conf`（+ `global/config.go` 结构体）| 修改 | 新增 `baby_growth_conf { who_dataset_assets_path, backup_zip_tmp_dir, backup_concurrency=4, task_poll_interval_seconds=10 }` | 全局配置 |
| `global/config.go` GCliResource 结构体 | 修改 | 新增 `WHOData *WHODatasetLoader` 句柄；初始化时反序列化 6 份 WHO JSON 到内存只读 | API-12 / F07 |
| `service/data/sqldb/db.go` InitMysql() | 修改 | 新增 §5.1 9 张表建表 SQL（若不存在）+ 里程碑预置 40+ 条 `INSERT IGNORE` | 启动时 |
| `service/data/sqldb/migrations/` 下一对 up/down SQL | **新增** 2 个文件 | §5.3 迁移脚本；schema_migrations 表记录版本 | 迁移时 |
| `views/errcode.go` | 修改 | 新增错误码 `ErrPermissionDenied = 403` + `ErrDuplicateBaby = 409` + `ErrInviteInvalid = 410` | 全局错误 |
| `service/account.go` | **新增** | Register / Login / Logout / Me；Me 附带已有手账摘要 | API-20~23 / F21 |
| `service/journal.go` | **新增** | Create：校验三项、每账号最多 1 本；owner 取 session | API-24 / F22 |
| `service/baby.go` | **新增** | BabyService：Create 前校验已有手账，且未删除宝宝数 < max_baby_count | API-01~03 / F01 |
| `service/record.go` | **新增** | RecordService：Create / Update / Delete（软删 24h 撤销）+ List（复杂 WHERE 用现有 rawsql Builder，禁止 fmt.Sprintf 手拼）| API-04~08 / F02/F03/F04/F05 |
| `service/milestone.go` | **新增** | MilestoneService：Mark / List + 预置库读取 | API-09~10 / F06 |
| `service/growth.go` | **新增** | GrowthService：Add（BMI 自动算）/ Curve（WHO P3/P15/P50/P85/P97 月龄段线性插值） | API-11~12 / F07 |
| `service/family.go` | **新增** | FamilyService：Invite（32 hex token + 6 位码）/ Join（IP+token 滑动窗口限流 5/分钟）/ Members / UpdateMember（移交仅允许一次） | API-13~16 / F08 |
| `service/backup.go` | **新增** | BackupService：ExportTask（4 并发读 SeaweedFS + 1 串行 zip writer 流式落盘 SSD）/ ImportTask（zip 流式解压 → sha256 逐文件校验 → UPSERT）| API-17~19 / F09 |
| `service/task/task.go` | 修改 | 注册 BackupWorker goroutine；`conf.task_poll_interval_seconds` 轮询 pending；失败退避重试 ≤ 3 次 | API-17~19 |
| `httpserver/controller/handler/family.go` | **新增** | Join 必须已登录，`used_by_user_id` 取当前用户 | API-13~16 |
| `httpserver/controller/handler/account.go` | **新增** | Register / Login 不挂登录；Logout / Me 挂 RequireLogin | API-20~23 |
| `httpserver/controller/handler/journal.go` | **新增** | Create 挂 RequireLogin；owner 不从 body 取 | API-24 |
| `httpserver/controller/middleware/common.go` | 修改 | `RequireLogin`：Bearer token → user_session；`RequireBabyRole`：查 family_member | 除 register/login 外的手账路由 |
| `httpserver/controller/handler/baby.go` | **新增** | BabyHandler（严格走 §7.1 Handler 模板）| API-01~03 |
| `httpserver/controller/handler/record.go` | **新增** | RecordHandler；上传先复用 `handler/local_picture.go` Upload 拿 storage_key，再 create | API-04~08 |
| `back_end/repo/rpc/geocode/` | **新增** | Nominatim reverse 客户端 + 进程内坐标缓存 | API-26 / F23 |
| `back_end/service/record/` | 修改 | MapPoints；Create/Update 空 location 时逆地理兜底 | API-25/26、API-04/05 / F23 |
| `back_end/application/httpserver/controller/handler/record/` | 修改 | MapPoints / ReverseGeocode handler | API-25/26 |
| `back_end/application/httpserver/router.go` | 修改 | 注册 `GET /snow/record/map_points`、`GET /snow/record/reverse_geocode` | F23 |
| `httpserver/controller/handler/milestone.go` | **新增** | 同上模板 | API-09~10 |
| `httpserver/controller/handler/growth.go` | **新增** | 同上模板 | API-11~12 |
| `httpserver/controller/handler/backup.go` | **新增** | 同上模板；API-19 multipart 接 zip 文件 | API-17~19 |
| `httpserver/router.go` LoadRouter() | 修改 | register/login 公开；`/snow/journal/create` 与其余手账路由挂 RequireLogin | 全局路由 |

### 6.2 前端（React + TS）新增/修改清单

| 文件路径 | 动作 | 职责 | 对应 F |
|---------|-----|-----|-------|
| `front_end/snow_world/src/config/api.ts` | 修改 | 新增 API-01~19 路径常量 + 19 组 Request/Response interface（全局复用）| 全局 |
| `front_end/snow_world/src/types/baby-growth.d.ts` | **新增** | 全局类型：BabyProfile / RecordItem / MediaItem / TagItem / MilestoneDef / MilestoneAchievement / GrowthPoint / FamilyMember / InviteToken / BackupTask | 全局 |
| `front_end/snow_world/src/utils/baby-growth/` | **新增** | 工具函数：`calcZodiac(birth_date)` / `calcConstellation(birth_date)` / `calcAgeText(birth_date, nowDate)` 精确到天 / `sha256File(file)` / `calcWHOPercentile(dataset, gender, months, value)` | F01/F07/F09 |
| `front_end/snow_world/src/pages/Account/` | **新增** | 进入 `/baby` 前的门：登录（用户名+密码）/ 创建账号（用户名+身份七选一+初始密码，成功展示 user_id）| F21 |
| `front_end/snow_world/src/pages/BabyHome/` | **新增** | 已有手账：标题=手账名，其下展示开篇语，再列宝宝；无手账且未加入别人：只渲染 `JournalCreate.tsx` | F01 / F22 |
| `front_end/snow_world/src/pages/BabyHome/JournalCreate.tsx` | **新增** | 手账名输入、宝宝个数 1～5 点选（默认 1）、开篇描述输入；三样都填了才能提交；成功后不再出现 | F22 |
| `front_end/snow_world/src/pages/Timeline/` (Timeline.tsx + Timeline.css + `components/RecordCard/` + `components/RecordComposer/` + `components/FilterBar/`) | **修改** | 发布页只读展示当前登录者；卡片展示 `publisher.identity_label · publisher.username`；仅创建者看到删除按钮并调用 API-06 | F02/F05 |
| `front_end/snow_world/src/pages/Milestone/` (Milestone.tsx + Milestone.css) | **新增** | 勋章墙：6 阶段 Tab / 卡片网格（达成点亮+未达成占位引导）/ 点击跳关联记录详情 | F06 |
| `front_end/snow_world/src/pages/Growth/` (Growth.tsx + Growth.css + `components/GrowthChart.tsx` + `components/GrowthForm.tsx`) | **新增** | ECharts 按需引入（仅 Line + Tooltip + Legend + Grid + MarkLine）；实际点 + WHO 百分位 5 条线叠加；录入弹窗（家测/儿保/医院 3 源）；异常 <P3 或 >P97 黄色柔和提示框 + 免责声明 | F07 |
| `front_end/snow_world/src/pages/Family/` (Family.tsx + Family.css) | **新增** | 成员列表（角色+最后活跃）/ 邀请弹窗：链接+二维码大按钮+6 位码大字体+24h 有效期说明 / 移除&改角色（二次确认）/ 移交所有权（警告仅允许一次） | F08 |
| `front_end/snow_world/src/pages/Backup/` (Backup.tsx + Backup.css) | **新增** | 导出：大按钮「立即导出完整 zip」+ 进度条轮询 API-18 + 完成后 sha256 展示 + 下载；导入：选 zip → manifest 校验前端预检查 → 预览冲突报告 → 确认 → 合并结果；篡改导入报错面板 | F09 |
| `front_end/snow_world/src/assets/who/` | **新增** 静态资源 | 6 份 WHO JSON：`boys_height_for_age.json` / `boys_weight_for_age.json` / `boys_head_for_age.json`；girls 对应 × 3；**必须从 WHO 官网原封不动下载，doc/raw 留存快照+sha256 写入代码常量启动时校验** | F07 |
| `front_end/snow_world/src/App.tsx` | 修改 | 新增 6 条 Route：`/baby`、`/baby/:id/timeline`、`/baby/:id/milestone`、`/baby/:id/growth`、`/baby/:id/family`、`/baby/:id/backup`；整包用 `React.lazy + Suspense` 动态 import（当 `VITE_ENABLE_BABY=false` 时首页首屏完全不加载这 6 个 chunk）| 全局 |
| `front_end/snow_world/src/pages/Map/` | **新增** | Leaflet 水彩卡通地图页；拉 API-25 打点；popup 跳时间轴 | F23 |
| `front_end/snow_world/src/pages/BabyHome/BabyHome.tsx` | 修改 | 功能菜单「日常」增加「地图」入口 | F23 |
| `front_end/snow_world/src/pages/Timeline/components/RecordComposer/` | 修改 | 有 lat/lng、地点空时调 API-26 预填 | F23 |
| `front_end/snow_world/src/App.tsx` | 修改 | 增加 `/baby/map/:babyId` 懒加载路由 | F23 |
| `front_end/snow_world/src/components/Navbar.tsx` | 修改 | 已登录时展示「身份 · 用户名」（身份按 §4.3 枚举转中文）；退出后去掉。未登录不展示 | F21 |
| `front_end/snow_world/package.json` | 修改 | dependencies 新增：`echarts` / `browser-image-compression` / `jszip` / `file-saver` / `leaflet`；devDependencies 新增 `@types/file-saver` / `@types/jszip` / `@types/leaflet`；build 体积红线 gzip ≤ 650KB 总 | 全局 |
| `front_end/snow_world/.env` / `.env.staging` / `.env.production` | 修改（.env.prod 设 false）| 新增 `VITE_ENABLE_BABY=false` 线上默认关；`.env.local` 开发可 true | 灰度 |

---

## 7. 关键技术细节与风险

### 7.1 Handler 模式一致性（防止造轮子）

所有新增 Handler 严格按本项目模板，**禁止出现以下错误模式**：
- ❌ 手拼 `c.JSON(200, map[string]any{...})`，必须走 `views.CommonResponse`
- ❌ 未 `context.GetContext()` / 未 `defer logger.Notice + PutContext`
- ❌ 直接 `fmt.Sprintf` 拼 SQL，必须走 service/data 层 rawsql Builder

**正确模板：**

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
    // RequireBabyRole(owner) 中间件已经挂在 router 上了
    var baby *BabyProfile
    if baby, err = service.BabyService.Create(ctx, &req); err != nil {
        return
    }
    res.Data = baby
}
```

### 7.2 图片/视频存储安全（Hard Rule，沿用 dal/db/seaweedfs 既有约束，禁止绕过）

1. **扩展名白名单**：`jpg / jpeg / png / webp / gif / mp4 / mov / webm`；扩展名在上传时先拦；扩展名与实际 MIME 不一致 = 拒绝。
2. **MIME Sniff 必做**：读文件前 512 字节 → `http.DetectContentType(raw)`；图片必须 `image/*`，视频必须 `video/*`；和扩展名对不上直接拒。
3. **路径归一化**：传入 SeaweedFSClient 的 `storage_key` 必须先经 `SeaweedFSClient.cleanPath()`：绝对化 + 禁止 `..` + 拒绝非 ASCII 路径；命中 `ErrInvalidPath` 直接拒。
4. **sha256 去重**：上传前先算 hash（前端算了传 storage_key，后端**再算一次**双重校验），命中 `record_media.uk_sha256` → 直接复用 `storage_key`，不重复写 SeaweedFS（省空间+省带宽）。

### 7.3 权限校验矩阵（代码层强制，与 PRD §5.4.3 100% 字节级一致）

| 操作 | 主账号 owner | 协同成员 member | 只读 readonly | 未登录 / 陌生人 |
|------|------------|---------------|-------------|-------------|
| 创建/编辑/删除/归档 宝宝档案 | ✅ 全部 | ❌ | ❌ | ❌ |
| 发布记录 | ✅ 任意类型；发布者固定为当前账号 | ✅ 可发布自己的 | ❌ | ❌ |
| 编辑记录 | ✅ 全部 | ✅ 仅本人发布的 | ❌ | ❌ |
| 删除记录 | ✅ 仅 `publisher_user_id` 是自己；前端才有删除按钮 | ✅ 同上 | ❌ 不渲染按钮 | ❌ |
| 标记里程碑 | ✅ | ✅ 仅关联自己发布的记录 | ❌ | ❌ |
| 录入成长数据 / 查看曲线 | ✅ | ✅（协同成员在家测完可录入）| ⚠️ 只能看曲线，不能录入 | ❌ |
| 邀请成员 / 移除成员 / 改角色 / 移交所有权 | ✅ 仅 owner（移交仅允许一次且不可逆）| ❌ | ❌ | ❌ |
| 导出完整备份 / 导入恢复 | ✅ 仅 owner 可导出全部 | ⚠️ member 仅可导出自己发布的图片子集（不含宝宝完整档案）| ❌ | ❌ |
| 家人接受邀请 F08 | — | — | — | ❌ 必须先登录；Join 写入当前 user_id，journal_id 用邀请上的那一个 |
| 评论 / 点赞 F14 | ✅ | ✅ | ⚠️ readonly 可点赞不可评论 | ❌ |

> 实现方式：`RequireLogin` 解析 `Authorization: Bearer`；`RequireBabyRole` 再查 `family_member`。`/snow/account/register` 与 `/snow/account/login` 不挂登录。`/snow/family/join` 必须挂登录。

### 7.4 技术风险清单 & 应对

| # | 风险项 | 概率 | 影响 | 应对方案 |
|---|-------|-----|-----|---------|
| T-1 | ECharts 打包后 > 700KB，首屏变慢 | 高 | 中 | ① 按需 import（仅 LineChart + Tooltip + Legend + Grid + MarkLine）；② WHO JSON 用 vite `manualChunks` 拆 `who-data.[hash].js`；③ 整个 `/baby/*` 路由 `React.lazy + Suspense` 动态 import；`VITE_ENABLE_BABY=false` 时首页 0 字节加载 |
| T-2 | zip 导出 3000 张图 OOM（>4GB 内存）| 中 | 高 | ① **流式写**：`archive/zip.NewWriter(os.File)` 逐张 copy 进 zip，绝对不用 `bytes.Buffer`；② 4 路并发读 SeaweedFS（复用现有并发模式），写 zip 1 路串行（zip 格式不支持并发写）；③ 临时 dir `conf.backup_zip_tmp_dir` 强制 SSD；超过 24h 自动 `find -mtime +1 -delete` 清理 |
| T-3 | 邀请 6 位验证码暴力撞库 | 中 | 中 | ① 24h 一次性；② `/snow/family/join` 按 `IP+token` 滑动窗口限流 5 次/分钟（无 Redis，MVP 用 `sync.Map + ring-buffer` 计数）；③ 错 5 次立即废 token；④ invite_token.fail_count DB 记录持久化 |
| T-4 | WHO JSON 被手改错，百分位离谱（F07 核心价值受损）| 低 | 高 | ① doc/raw/baby-growth/ 存 6 份原始 JSON 的 sha256 快照；② `global/WHODatasetLoader` 初始化时校验 hash，不对 = **启动 panic** 拒绝上线；③ `service/growth_test.go` 写 12 组单测：0/12/24 月男女各 × P3/P50/P97，与 WHO 官网精确值 `assert.Equal`（小数点后一位不等=挂），**严禁 tolerance 近似** |
| T-5 | 并发上传同一张图 sha256 去重竞争 | 中 | 低（仅多余存一份）| `record_media.sha256` 列加 **UNIQUE 约束** → 并发写入第二个=唯一键冲突 → 捕获 MySQL Duplicate error → 退化为 SELECT 复用 → 全程幂等；正确性优先，性能稍差可接受 |

### 7.5 性能目标（对应 PRD §6 NFR，落地成工程指标）

| 指标 | 目标 | 压测方案 |
|-----|-----|---------|
| API-07 时间轴列表（baby_id 下 10000 条记录，默认 page=1 size=20）| P95 ≤ 100ms | `wrk -t2 -c100 -d30s` 压 endpoint；staging 先跑达标再上 prod |
| API-04 记录创建（含 1 图 2MB，SeaweedFS 写入）| P95 ≤ 300ms（其中 SeaweedFS ≤ 200ms）| 脚本批量造 100 条请求，含 1 张 2MB 图 |
| 导出任务 1GB zip（1000 条+3000 图）| 总耗时 ≤ 120s（4 并发读）；内存峰值 ≤ 256MB（RSS） | 造测试数据集跑 API-17；用 `top` 看 RSS |
| 前端首屏 BabyHome 空数据 | FCP ≤ 800ms（M1 MacBook Chrome 最新）| Lighthouse 连跑 3 次取均值；`VITE_ENABLE_BABY=true` |
| 前端总构建体积 | 全量 gzip ≤ 650KB（包含 ECharts + WHO JSON）| `npm run build` 后 `.vite/manifest.json` 算总 gzip；超了必须拆 lazy |

---

## 8. 测试方案（技术视角）

### 8.1 Go 单元测试（核心逻辑 ≥ 70% 覆盖率）

新增测试文件按本项目既有 `_test.go` 同目录模式：

| 测试文件 | 覆盖重点 | 断言级别 |
|---------|---------|---------|
| `service/baby_test.go` | 生肖计算（春节边界 2026-02-17 腊月廿九=马/2026-02-19 正月=马）；星座（6.21 双子/6.22 巨蟹）；UNIQUE 冲突重复创建返回 ErrDuplicateBaby | 边界值全部 `assert.Equal`；错误码精确 |
| `service/growth_test.go` | BMI 自动算；WHO 百分位插值（12 组边界值男女各×月龄×百分位，精确到 0.1）；同日重复录入覆盖 | 严格 `reflect.DeepEqual` / `assert.Equal`；**禁止 tolerance** |
| `service/family_test.go` | Invite→Join 成功；错 5 次验证码→再试失败；24h 过期（mock 时间）；重复 invite 生成不同 token；IP+token 限流（5/分钟，第 6 次返回 429） | gomock 时间；并发 race 场景 |
| `service/backup_test.go` | 导入幂等：同一个 zip 连导 3 次 DB count 不变；篡改 1 字节导入被检测（sha256 mismatch）；并发两个 export 任务不冲突（SKIP LOCKED）| `-race` 必过；造随机篡改工具函数 |
| `httpserver/controller/handler/record_test.go` | 完整 Handler 链路：member 角色 → 调用 delete 删除 owner 的记录 → 返回 403；owner 删成功；未登录 401 | 起真实 httptest server；mock service 层 |
| `dal/db/seaweedfs/client_test.go`（补齐现有缺失）| cleanPath：`../../etc/passwd` → ErrInvalidPath；MIME sniff：`.jpg` 实际是 `text/plain` → 拒绝；sha256 去重命中复用 storage_key | 100% 覆盖所有错误路径；造伪 MIME 测试文件 |

> 跑法：`go test ./... -race -count=1`（`-race` 必须，防止 backup 并发导出 goroutine 竞态）。

### 8.2 前端测试

| 类型 | 工具 | 覆盖要求 |
|-----|-----|---------|
| 逻辑单元 | Vitest（Vite 原生集成）| `utils/baby-growth/`：生肖/星座/年龄文案/sha256File/WHO 插值 **100% 覆盖**；RecordComposer 表单：超限/空值拦截；RecordList 筛选 AND/OR 逻辑 |
| 组件 UI | Playwright（E2E）— P1 礼物版之前可仅 smoke | 核心链路：创建宝宝→发 3 图 1 文记录→时间轴出现→筛选标签 AND→导出 zip→篡改导入报错；375px 宽无横向滚动；奶奶端验证码 6 格数字输入流畅 |
| 类型检查 | `npx tsc --noEmit`（CI 红线）| 0 error；strict=true 打开 |
| Lint | `npm run lint`（eslint.config.js 已有）| 0 error/warning 允许最多 10 个 |
| 构建体积 | `npm run build` + 自写体积脚本 | gzip 总 ≤ 650KB；超了必须拆 lazy chunk |

### 8.3 集成回归（全局，PR 必过）

1. **后端**：`go test ./... -race -count=1` 全绿（0 FAIL 0 race）
2. **前端**：`tsc + lint + build` 全通过；体积 ≤ 650KB
3. **既有页面**：首页 / 聊天 / 棉花糖 / 素材展示 / ES Storage / 关于 —— 各点 1 个按钮，无 404，无 Console red
4. **既有接口**：`scripts/validation/regression_api_curl.sh`（新增脚本）批量跑 `/snow/chat` / `/snow/get_material_list` / `/snow/get_picture_list` / `/snow/import_picture_metadata` 等 10 个老接口；返回 `code=0`；无 breaking field
5. **灰度开关**：`VITE_ENABLE_BABY=false` → Navbar 不显示 Tab、直接访问 `/baby/99/timeline` 仍能打开、老用户 0 感知

---

## 9. 部署 & 发布方案

### 9.1 环境与配置

| 环境 | 后端地址 | 前端地址 | 备注 |
|-----|---------|---------|-----|
| 本地开发 | Go :8882 | Vite :5173 | `.env.local` 设 `VITE_ENABLE_BABY=true` 开 Tab |
| Dev 联调 | 内网 dev :8882 | 内网 dev CDN | `VITE_ENABLE_BABY=true` |
| Staging 灰度 | staging :8882 | staging CDN | 与 prod 配置一致；灰度前先全量回归 + 压测 |
| Production | 公网 prod :8882 | 公网 CDN | 上线前 24h staging 压测 + 监控；`VITE_ENABLE_BABY=false` 默认关 |

**新增配置项（必须先配再发）：**
- `conf/snow.conf`：`baby_growth_conf { ... }` 段落（§6.1）
- 前端 `.env.staging` / `.env.production`：新增 `VITE_ENABLE_BABY=false`（灰度再开 true）
- WHO JSON 6 份：CI 构建流程中校验 hash，不对直接 `exit 1` fail build（防手改）

### 9.2 发布步骤（按顺序一步不能跳）

1. **数据库迁移**
   - staging 先跑：备份 staging DB → 跑 up.sql → smoke test 19 接口全通 → 跑 down.sql → 再跑 up.sql（验证可回滚）
   - prod 跑迁移前：**整库物理备份一份**（xtrabackup 或 mysqldump），留存 ≥ 30 天
   - ❌ 禁止：DROP TABLE / ALTER DROP COLUMN / MODIFY 缩长度（§5.3 重复）
2. **后端发布**
   - `scripts/build_snow.sh` → 新二进制 `bin/snow.v1.2.0`（保留上一版 `bin/snow.v1.1.9`）
   - systemd 两个 service：`snow-old` + `snow-new`；`systemctl stop snow-old && systemctl start snow-new`
   - 观察 5 分钟：无 panic；日志 5xx < 0.1%；API-07 P95 < 200ms
3. **前端发布**
   - `npm run build` → dist/ → 上传 CDN；上一版 dist 留存服务器
   - 先 `VITE_ENABLE_BABY=false`：Navbar Tab 不显示，直接 URL `/baby/*` 能打开（给内部人员先测）
4. **灰度观察 24h**
   - 监控：接口 5xx 率、API-07 P95、backup_task 成功率、DB 慢查询（>500ms）
   - 家庭 5 人先测 24h → 20% 用户 `VITE_ENABLE_BABY=true`（可按 cookie hash 灰度）→ 72h
5. **全量**
   - `VITE_ENABLE_BABY=true` 重发前端；Navbar Tab 全部用户可见
   - 发 Changelog：`doc/rd/baby-journal/RD002-baby-growth-journal/changelog.md` + 家庭群/邮件

### 9.3 回滚方案（每步失败随时可退，不用进机房）

- **前端（秒级）**：nginx.conf 改 root 指向上一版 dist 目录 → `nginx -s reload`；或者 `VITE_ENABLE_BABY=false` 重发 1 分钟，Tab 消失用户无感
- **后端（≤ 5 分钟）**：`systemctl stop snow-new && systemctl start snow-old`；上一版二进制始终在 `bin/`
- **数据库（最坏情况）**：停服务 → 恢复 prod 备份 → 跑 down.sql → 起服务 → 修复 → 再 up；**staging 必须先演练一遍 down.sql**
- **灰度总开关**：`VITE_ENABLE_BABY=false` 最速救急，1 分钟 Tab 全藏，不用动后端不用动 DB

---

## 10. 监控 & 报警（运维视角）

> 本项目已有 Kibana 接入（front_end ESStorage iframe 5601），以下埋点直接进 ES 可查。

| 报警项 | 触发阈值 | 级别 | 处理人 |
|-------|---------|-----|-------|
| 接口 5xx 率 | 连续 5 分钟 ≥ 1% | P0 | 后端负责人 |
| API-07 时间轴 P95 | 连续 5 分钟 ≥ 500ms | P1 | 后端负责人 |
| backup_task 失败率 | 连续 3 个任务失败 | P1 | 后端负责人 |
| 前端 JS error（如接 Sentry）| 10 分钟 ≥ 50 次/h | P1 | 前端负责人 |
| DB 连接数耗尽 | `Threads_connected > 80% max_connections` 持续 2 分钟 | P0 | 后端负责人 |
| SeaweedFS 上传失败率 | 1 分钟窗口失败 ≥ 5% | P1 | 后端负责人 |
| invite_token.fail_count 激增 | 单 token 10 分钟内 fail_count ≥ 5 | P2（疑似撞库） | 后端负责人 |

---

## 11. 任务拆解 & 工期估算（给到项目管理）

> 可直接复制进 Jira/Trello。每个子任务 ≤ 1 人日。

| 编号 | 任务 | 负责人 | 工期（人日）| 依赖 | 交付物 |
|-----|-----|-------|-----------|-----|-------|
| T-BE-01 | DB schema + 9 表 up/down SQL + InitMysql 预置 40 条里程碑 | 后端 | 1 | 无 | migration SQL + service/data/sqldb/ 改动 |
| T-BE-02 | BabyService + BabyHandler + 路由（API-01~03）+ baby_test | 后端 | 1 | T-BE-01 | service/baby.go + handler/baby.go |
| T-BE-03 | RecordService + RecordHandler + tag 逻辑 + SeaweedFS 接入（API-04~08）+ record_test | 后端 | 2 | T-BE-01 / dal/db/seaweedfs 已存在 | service/record.go + handler/record.go |
| T-BE-04 | MilestoneService + GrowthService（含 WHO 插值 12 组单测）+ milestone/growth handler | 后端 | 2 | T-BE-01 / WHO JSON 到位 | service/milestone.go + growth.go + growth_test |
| T-BE-05 | FamilyService（邀请 + IP+token 限流）+ family handler + family_test | 后端 | 1.5 | T-BE-01 | service/family.go + handler/family.go |
| T-BE-06 | BackupService（导出 4 并发流式 zip + 导入 sha256 校验）+ BackupTask worker + backup_test | 后端 | 2.5 | T-BE-03（record_media）| service/backup.go + service/task/ 改动 + -race 全过 |
| T-BE-07 | RequireBabyRole 中间件 + 串所有 Handler 权限 + errcode.go 扩展 | 后端 | 0.5 | T-BE-02~06 | middleware/common.go + views/errcode.go |
| T-FE-01 | baby-growth 类型定义 + api.ts 扩展 + utils 4 个算法 + WHO JSON 入库校验 | 前端 | 0.5 | T-BE-01 设计完字段 | baby-growth.d.ts + api.ts + utils/ |
| T-FE-02 | BabyHome 仪表盘页（精确年龄 + 速记按钮 + 最近 5 条） | 前端 | 1.5 | T-FE-01 | pages/BabyHome/ |
| T-FE-03 | Timeline + RecordComposer（含 browser-image-compression + EXIF 解析 + IndexedDB 草稿）+ FilterBar | 前端 | 3 | T-FE-01 + T-BE-03 联调接口 | pages/Timeline/** |
| T-FE-04 | Milestone 勋章墙（6 阶段 Tab + 卡片网格） | 前端 | 1 | T-FE-01 + T-BE-04 | pages/Milestone/ |
| T-FE-05 | Growth 成长曲线（ECharts 按需引入 + WHO 叠加 + 异常提示 + 录入弹窗） | 前端 | 2 | T-FE-01 + T-BE-04 + WHO JSON | pages/Growth/** |
| T-FE-06 | Family 协同页（邀请弹窗 + 二维码 + 6 位码大字体 + 角色管理 + 移交警告） | 前端 | 1.5 | T-BE-05 | pages/Family/ |
| T-FE-07 | Backup 导入导出页（进度条轮询 + sha256 展示 + 冲突报告预览 + 篡改报错面板）| 前端 | 2 | T-BE-06 | pages/Backup/ |
| T-FE-08 | App.tsx 6 Route 路由 + Navbar Tab（VITE_ENABLE_BABY 灰度）+ 构建拆包（lazy + manualChunks + 体积 ≤650KB） | 前端 | 1 | T-FE-02~07 全部完成 | App.tsx + Navbar.tsx + vite.config.ts |
| T-INT-01 | 前后端联调 + Bug 修（19 接口全跑通） | 前后端 | 3 | T-BE-07 + T-FE-08 | 联调环境 19 接口 100% 通过 |
| T-QA-01 | 测试用例设计 + 执行（§8）+ P0/P1 Bug 清零 | 测试 | 3 | T-INT-01 | 测试报告；Bug 清单 P0=0 P1≤2 |
| T-REL-01 | Staging 压测 + 监控报警配置 + 正式上线 + 回滚演练 | 后端+运维 | 1.5 | T-QA-01 | 发布完成；Changelog |
| | | **合计** | **31 人日 ≈ 6 周（1 前端 + 1 后端并行）** | | |

---

## 12. 参考 & 链接

### 12.1 本项目内链（必须填）

- 对应 **产品需求文档 PRD**：[requirement.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/rd/baby-journal/RD002-baby-growth-journal/requirement.md)
- 本 RD 索引：[rd-RD002-baby-growth-journal-index.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/rd/baby-journal/RD002-baby-growth-journal/rd-RD002-baby-growth-journal-index.md)
- 架构 & 目录规范：[architecture-modules.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/knowledge/main/architecture-modules.md) + [directory-structure-spec.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/knowledge/main/directory-structure-spec.md)
- 接口规范（统一响应/错误码）：[http-api.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/knowledge/base/http-api.md)
- 存储协议（SeaweedFS/MySQL/conf 规范）：[storage-protocol.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/knowledge/base/storage-protocol.md)
- DB Schema 规范：[db-schema.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/knowledge/base/db-schema.md)
- **SeaweedFS 客户端（Hard Rule 必读）**：`dal/db/seaweedfs/rpc.go` + `client.go`（MIME sniff / cleanPath / sha256 去重 / 4 并发模式）
- 已有 Handler 模板参考：`httpserver/controller/handler/chat.go` / `material.go` / `local_picture.go`
- 参考本项目既有的 MySQL DDL 风格：RD004 [requirement.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/rd/data-display/RD003-local-picture-metadata/requirement.md)（`local_picture_metadata` 20 列建表 SQL）

### 12.2 外部链接 / 原始资料快照（doc/raw 留存）

- WHO 儿童生长标准数据源（原始 JSON 下载页；快照 `doc/raw/baby-growth/` + sha256 锁死）：<https://www.who.int/tools/child-growth-standards/standards>
- 前端技术参考：
  - [ECharts 按需引入指南](https://echarts.apache.org/handbook/zh/basics/import/)
  - [browser-image-compression 文档](https://github.com/Donaldcwl/browser-image-compression)
  - [JSZip 流式写文档](https://stuk.github.io/jszip/documentation/howto/write_zip.html)

---

## 变更记录

| 日期 | 版本 | 修改人 | 变更内容（必须写清楚「改了什么、为什么改」）|
|------|------|-------|------------------------------------------------------|
| 2026-09-12 | v1.0（初稿）| Trae + user | 按 `rd-template.md` 12 章骨架完整落地：① §1 技术卡片+31 人日；② §2 需求映射 F01~F20 20 行 100% 覆盖；③ §3 系统分层图（front_end→Gin→Service→dal/MySQL/SeaweedFS）+ 7 项技术选型；④ §4 19 接口总表（API-01~19）+ API-07 详细查询/响应 + 导出导入异步任务模型；⑤ §5.1 9 张 MySQL 表完整 DDL + 唯一性索引 + §5.2 索引总结 + §5.3 迁移三硬规则；⑥ §6 前后端模块落点（后端 19 项+前端 14 项 精确到文件）；⑦ §7.1 Handler 模板 + §7.2 SeaweedFS 4 硬规则 + §7.3 权限矩阵（与 PRD §5.4.3 字节级对齐）+ §7.4 T-1~T-5 风险应对 + §7.5 4 项性能目标；⑧ §8 测试方案（Go 6 文件 race / 前端 4 类 / 集成回归 5 条）；⑨ §9 部署发布 5 步+回滚 4 类；⑩ §10 监控 7 条；⑪ §11 任务拆解 22 项 31 人日；⑫ §12 内链外链齐全 |
| 2026-09-19 | v1.1 | user | 对齐 PRD F21：新增 `user_account`/`user_session`、API-20~23、`RequireLogin`；创建手账每账号最多 1 本；`family/join` 改为必须登录，成员看到邀请中的同一个 baby_id。 |
| 2026-09-19 | v1.2 | user | 对齐 PRD F22：新增 `journal` 表与 `POST /snow/journal/create`。首次创建必填手账名、max_baby_count（1～5）、开篇语。`baby_profile.journal_id` 挂在手账下，个数不得超过上限。家人邀请改为绑 `journal_id`。 |
| 2026-09-19 | v1.3 | user | 对齐 PRD v1.3：发布记录的 `publisher_user_id` 只取登录态，列表和创建响应返回身份中文和用户名。删除接口只允许记录创建者。导航栏用登录返回的 username、identity 持续展示「身份 · 用户名」。 |
| 2026-10-18 | v1.4 | user | 对齐 PRD F23：§2 映射增加 F23；选型 Leaflet+OSM+Nominatim；新增 API-25/26 与 §4.6；Create/Update 空地点逆地理兜底；前后端落点补 Map 页与 geocode RPC。 |
| 2026-10-18 | v1.5 | user | 对齐 PRD v1.5：F23 底图保持 OSM，前端用暖色滤镜、桃粉圆标和奶粉白弹层做成可爱风格。不换瓦片供应商。 |
| 2026-10-18 | v1.6 | user | 对齐 PRD v1.6：F23 底图改为 MapLibre + OpenFreeMap 矢量卡通样式，替换 OSM 栅格滤镜。逆地理与打点接口不变。 |
| 2026-10-18 | v1.7 | user | 对齐 PRD v1.7：MapLibre 矢量底图易空白，改回 Leaflet + Stamen Watercolor，保证地图可见。 |
