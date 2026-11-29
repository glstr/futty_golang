# rd-RD002-baby-growth-journal-index

RD005 宝宝成长手账（Baby Growth Journal）需求索引。所有文档严格按 `doc/template/` 下的 `requirement-template.md` 与 `rd-template.md` 两个模板 1:1 对齐重构（2026-09-12 v1.0）。

| 文档 | 说明 | 链接 |
|------|------|------|
| 需求文档（requirement.md）| **PRD v1.7** | [requirement.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/rd/baby-journal/RD002-baby-growth-journal/requirement.md) |
| 技术设计文档（tech-design.md）| **TD v1.7** | [tech-design.md](./tech-design.md) |
| 项目进度（progress.md）| Web + F23 地图；2026-10-18 iOS 原生 `ios_app/snow_baby` | [progress.md](./progress.md) |

## 本 RD 阶段进度

| 阶段 | 完成情况 | 说明 |
|------|---------|------|
| PRD v1.0（按 requirement-template 重写）| ✅ 已完成（2026-09-12）| 12 章对齐模板；新增场景5个/US20条/AC-MVP-15条/R-1~R-6/FAQ10/埋点9/视觉3色/竞品对比；F01~F20 功能矩阵完整 |
| 技术设计文档 v1.0（按 rd-template 落地）| ✅ 已完成（2026-09-12）| 12 章对齐模板；需求映射20行；19接口+9表DDL；前后端33项落点；权限矩阵与PRD字节级对齐；任务31人日6周 |
| UI 设计稿 | ❌ 待产出 | 继承 RD003 手绘风三色系（奶粉白#FFFBF7+薄荷绿#A7E0C4+桃粉#F6C6C6） |
| 技术评审（PRD+TD 双文档签字确认）| ❌ 待评审 | 重点评审：F09本地备份流式zip防OOM / F08家人协同防撞库限流+24h一次性 / F07 WHO百分位精确性(12组单测) / F15 PDF打印纪念册排版；评审通过后进入开发阶段 |
| V0.1 MVP 开发（纯前端 IndexedDB，F01~F07+F09 无后端）| ❌ 未开始 | 目标 2026-09-25 提测；PRD §7.1 AC-MVP-01~07,10,11 自测通过 |
| V0.2 云协同（账号 + 家人同一本手账）| 🔄 文档已补到 v1.3（2026-09-19）| 发布记录带发布者；删除按钮只给记录创建者；登录后导航栏展示身份和姓名 |
| V1.1 增量 F23 成长足迹地图 | ✅ 文档+代码（2026-10-18）| PRD/TD v1.7；`pages/Map` 水彩卡通（Leaflet + Stamen Watercolor）；`map_points` / `reverse_geocode` |
| V1.0 礼物版（F10~F15 倒计时/喂养/时光胶囊/评论/打印PDF）| 🔄 已落地可用版（2026-09-19）| 倒计时、照护速记、时光胶囊、相册、评论点赞、A4 打印向导已接上；印刷级 300 DPI CMYK 仍留到后续 |
| V2.0 探索版（F16~F20）| 🔄 已落地可用版（2026-09-19）| 周记为本地摘要；家族树手填背面文字；实体物可存证；PWA 可离线记草稿；加密页只说明仍是明文 |
| iOS 原生客户端 | ✅ 首版可用（2026-10-18）| `ios_app/snow_baby`：账号/手账/宝宝/时间轴/里程碑/成长/家人/备份/礼物与探索功能入口；模拟器编译通过 |

## 关联知识库（knowledge-aware 映射）

> 以下为 **未来代码开发阶段开始时（等本 PRD+TD 评审通过）** 需同步更新的知识库清单；本轮仅文档梳理，暂不改动 knowledge/（等用户显式确认后再执行 knowledge-aware 流程）。

- 领域知识：建议后续新建 `doc/knowledge/domain/baby-growth/`：`overview.md`（业务背景+范围）+ `knowledge-domain-baby-growth-index.md`（唯一路径索引，含关联代码）
- HTTP 接口：`doc/knowledge/base/http-api.md` 后续需追加 API-01~19 共 19 个 `/snow/` 接口（baby/record/milestone/growth/family/backup 6组）
- 数据库表：`doc/knowledge/base/db-schema.md` 后续需追加 §5.1 共 9 张 MySQL 核心表完整 DDL + §5.2 索引设计总结
- 存储协议：`doc/knowledge/base/storage-protocol.md` 后续追加 SeaweedFS 四条硬规则（扩展名白/MIME sniff/cleanPath/sha256去重）+ WHO JSON 6份静态资源规范
- 架构总览：`doc/knowledge/main/architecture-modules.md` 后续前端页面新增 6 个（BabyHome/Timeline/Milestone/Growth/Family/Backup）及对应 6 条 Route；后端新增 baby/record/milestone/growth/family/backup 6 个 service + 6 个 handler + RequireBabyRole 中间件
- 项目总览：`doc/knowledge/main/project-overview.md` 后续产品列表追加「RD005 宝宝成长手账」一行描述
- 目录规范：`doc/knowledge/main/directory-structure-spec.md` 已覆盖本次新增落点，无需调整

### 四件套补齐链接

| 文档 | 说明 | 链接 |
|------|------|------|
| 测试 Case | 场景 / 步骤 / 预期 / 完成情况 | [test-cases.md](./test-cases.md) |

| 2026-11-14 | 历史补齐四件套链接 |

> 2026-11-14 已按四件套硬约束核对/补齐链接（requirement / tech-design / progress / test-cases）。
