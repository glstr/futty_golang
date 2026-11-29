# RD025 用户画像 - 技术设计文档（Tech Design）

> 文档类型：**技术设计文档 (Tech Design)**  
> 前置阅读：[requirement.md](./requirement.md)。范围不超过 PRD §2.3。  
> 关键词：**JSON 文件 · 读取时计算标签 · 人群且条件**  
> 状态标签：`草稿`

规则以 PRD §5 为准。本文件只说明落点和接口。

---

## 1. 技术卡片（TL;DR）

| 字段 | 内容 |
|------|------|
| 对应 RD | RD025 |
| 设计文档名称 | 用户画像 技术设计 |
| 技术负责人 | 待定 |
| 创建日期 | 2026-10-18 |
| 版本号 | v0.1 |
| 当前状态 | `草稿` |
| **涉及端** | 后端 Go，前端 React |
| **涉及存储** | `data/portrait/store.json`。不建 MySQL 表 |
| **新增外部依赖** | 无 |
| **预估工期** | 与本文件同一轮落地 |
| 相关 PR / MR 链接 | 开发完再补 |

规则标签不落库。档案、行为、手工标签、人群定义落在同一个 JSON 文件。

---

## 2. 需求映射（WHAT → HOW 对照表）

| PRD F 编号 | 功能名称 | 对应技术方案章节 | 前后端落点（精确到文件） |
|-----------|---------|----------------|--------------------------|
| F01 | 用户档案 | §4 用户列表 | `service/portrait/service.go` Users；`pages/Portrait/Portrait.tsx` 列表 |
| F02 | 行为事件 | §4 记行为 | `service/portrait/service.go` AddEvent；详情页表单 |
| F03 | 规则标签 | §7 `buildTags` | `service/portrait/profile.go` |
| F04 | 手工标签 | §4 手工标签 | `service/portrait/service.go` SetTag；详情页 |
| F05 | 画像详情 | §4 用户详情 | `service/portrait/service.go` Detail；`/portrait/user/:id` |
| F06 | 人群圈选 | §4 人群 | `service/portrait/service.go` SaveSegment、Segment；`/portrait/segments` |
| F07 | 演示用户 | §5 种子 | `service/portrait/seed.go`；列表页「恢复演示数据」 |

---

## 3. 整体架构

```text
浏览器 /portrait
    │  /snow/portrait/*
    ▼
handler/portrait     只绑参、填统一响应
    ▼
service/portrait     校验、种子、调用 buildTags
    ▼
repo/portrait        data/portrait/store.json 读写
```

不调用 `service/recommend`，不读写账号表。时区固定 `Asia/Shanghai`，便于单测把「现在」设成某一天。

---

## 4. 接口设计（HTTP API）

前缀 `/snow/portrait`，挂在现有 OptionalLogin 分组，与推荐接口一样不要求登录。统一响应含 `error_code`、`error_msg`、`request_id`。参数不合法时 `error_code` 为 400，正文 `error_msg` 为人话。

| 方法 | 路径 | 作用 |
|------|------|------|
| GET | `/users?q=` | 用户摘要列表。`q` 可空 |
| GET | `/user?id=` | 一人详情：档案、`tags`、`manual_tags`、`events` |
| POST | `/event` | `{user_id,type,genre}`。成功后返回该用户详情 |
| POST | `/tag` | `{user_id,tag,op}`。`op` 为 `add` 或 `remove`。返回详情 |
| GET | `/segments` | 人群定义列表，含当前命中人数 |
| POST | `/segment/save` | `{name,lifecycle,pay_status,interest,language,city}`。返回该人群及名单 |
| POST | `/segment/delete` | `{id}` |
| GET | `/segment?id=` | 人群定义加名单 |
| POST | `/reset` | 清空并重新种子 |

`type`：`open`、`play`、`pay_coin`、`subscribe`、`ad_unlock`、`follow`。

列表项字段：`id,name,city,language,lifecycle,pay_status,interest`。

`tags` 字段：`lifecycle,pay_status,interest,unlock_habit,active_slot`。

---

## 5. 数据模型设计

`data/portrait/store.json`：

| 字段 | 含义 |
|------|------|
| seeded | 是否已写入演示数据 |
| users | 档案。`registered_at` 为毫秒时间戳 |
| events | `user_id,type,genre,at` |
| tags | 手工标签。`user_id,name` |
| segments | `id,name` 加五项条件字符串，空串表示不限制 |
| next_segment | 下一个人群编号 |

不新增 SQL。文件不存在时读为空库，第一次 Users / Detail / Reset 会种子。

演示行为不写死公历：种子按距「今天」的天数和钟点生成时间戳。恢复演示数据覆盖整个文件。

---

## 6. 前后端模块落点（精确到文件）

| 路径 | 动作 |
|------|------|
| `back_end/repo/portrait/store.go` | 新增。JSON 锁与读写 |
| `back_end/service/portrait/profile.go` | 新增。五类标签与人群匹配 |
| `back_end/service/portrait/seed.go` | 新增。五用户与预置人群 |
| `back_end/service/portrait/service.go` | 新增。用例 |
| `back_end/service/portrait/service_test.go` | 新增。AC 对应单测 |
| `back_end/application/httpserver/controller/handler/portrait/handler.go` | 新增 |
| `back_end/application/httpserver/router.go` | 注册上述路由 |
| `front_end/snow_world/src/pages/Portrait/api.ts` | 新增 |
| `front_end/snow_world/src/pages/Portrait/Portrait.tsx` | 新增。列表、详情、人群 |
| `front_end/snow_world/src/pages/Portrait/Portrait.css` | 新增 |
| `front_end/snow_world/src/App.tsx` | 路由 `/portrait/*` |
| `front_end/snow_world/src/components/Navbar.tsx` | 导航「画像」 |

---

## 7. 关键技术细节与风险

### 7.1 计算时机

`buildTags` 是纯函数：输入用户、其事件、`now`，输出五类标签。列表和详情都调用它。禁止把结果写回 JSON 后再当真相。

### 7.2 人群

匹配在读取时做：对每个用户现算标签，再与条件字符串比较。城市、语言用档案字段，不用标签。条件空串跳过。

### 7.3 风险

| 风险 | 应对 |
|------|------|
| 服务器时区不是上海 | 代码使用 `Asia/Shanghai`，不使用 `time.Local` |
| 与推荐兴趣画像混淆 | 路由和存储文件分开 |
| 手工改 JSON 导致重复标签 | 添加时去重；读取时原样展示已存在的重复项，添加路径不再制造 |

---

## 8. 测试方案（技术视角）

`go test ./service/portrait/` 覆盖：

- 种子后五人标签等于 PRD §5.7
- 搜索「林」
- 周屿再记开通会员后变为会员
- 林晓添加并取消「高潜」
- 预置人群只有陈蔓
- 播放缺题材被拒绝
- Reset 后手工标签消失且预置人群恢复

前端用页面手测 AC-05 的分区是否都在。无浏览器自动化时，用接口返回字段核对详情结构。

---

## 9. 部署 & 发布方案

随现有 snow 后端与 snow_world 前端发布。首次请求创建 `data/portrait/`。回滚时去掉路由和页面即可，JSON 可留在 data 目录，不影响其他功能。

---

## 10. 监控 & 报警（运维视角）

演示功能不另设报警。接口错误走现有请求日志。文件写失败返回 500。

---

## 11. 任务拆解 & 工期估算（给到项目管理）

| 任务 | 交付物 | 对应进度 |
|------|--------|----------|
| T1 | 档案列表与搜索 | F01 |
| T2 | 记行为与题材校验 | F02 |
| T3 | 五类规则标签 | F03 |
| T4 | 手工标签 | F04 |
| T5 | 详情页 | F05 |
| T6 | 人群保存、名单、删除 | F06 |
| T7 | 种子与恢复 | F07 |
| T8 | 单测与路由注册 | 全局回归 |

---

## 12. 参考 & 链接

| 文档 | 链接 |
|------|------|
| PRD | [requirement.md](./requirement.md) |
| 进度 | [progress.md](./progress.md) |

---

## 变更记录

| 日期 | 版本 | 说明 |
|------|------|------|
| 2026-10-18 | v0.1 | 按 F01～F07 映射到 JSON 存储、读取时算标签和 `/portrait` 页面 |
