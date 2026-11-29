# RD011 gldrama - 技术设计文档（Tech Design）

> 文档类型：**技术设计文档 (Tech Design)** —— 回答「怎么做、用什么做、有哪些风险」。  
> 前置阅读：[requirement.md](./requirement.md)（范围不超过 PRD §3）  
> 关键词：**gldrama · Go Gin · React · MySQL · Stripe · 金币 VIP · 激励**  
> 状态标签：`草稿`  
> 演进说明：由原 gldrama（`:8883` / `gldrama`）升级为 gldrama 全能力设计；**代码物理改名可分批**，API 建议新前缀 `/drama_walker/`。

---

## 1. 技术卡片（TL;DR）

| 字段 | 内容 |
|------|------|
| 对应 RD | RD011 gldrama |
| 技术负责人 | 待定 |
| 创建日期 | 2026-10-18 |
| 版本号 | v0.9 |
| 当前状态 | `草稿` |
| **涉及端** | 后端 Go / 前端 React+TS（C 端 + `/ops` 运营页）；iOS 对齐消费端 |
| **涉及存储** | 账号/钱包/VIP/配置优先 **MySQL `glstr_*`**；无库时回落内存 store（同进程可演示）。媒资仍 `data/drama_walker/catalog.json` |
| **支付** | Stripe Checkout 沙盒（对齐 RD006）+ `confirm_mock` |
| **预估工期** | 与 PRD §11 一致：约 **40 人日**（含 M8 四域补齐） |
| **端口（建议）** | API `0.0.0.0:8883`；前端 Vite `:5174` |

---

## 2. 需求映射（WHAT → HOW）

| PRD 方向 | F 编号 | 方案章节 | 主要落点 |
|---------|--------|----------|---------|
| 用户 | F-U01～U11 | §4 §5.1 §6 §7.6 | `service/gldrama` device/auth/guest/oauth/merge/history/favorite/ops users |
| 分发 | F-D01～D13 | §4 §5.2 §6 §7.7 | catalog/detail/ticket/layout/tabs/search；`Home`/`Search`/`Detail`/`OpsLayout` |
| 变现 | F-M01～M08 | §4 §5.3 §6 §7.3 | paywall/sku/campaign CRUD；checkout；unlock |
| 增长 | F-G01～G06 | §4 §5.4 §7.4 | reward + task `reward_type` coins/vip_days |
| 品牌壳 | F-B01～B05 | §3 §8 | 文案；底栏；`/ops/*` 运营配置区 |
| 短剧闭环 | F-R01～R11、R13、R15～R23 | §7.5 | 既有闭环；R23 优惠改配置驱动 |
| 短剧 P1 | F-R12、F-R14 | §7.5 / PlayVideo | 倍速前端；`/drama_walker/unlock/remaining_quote|remaining_pack` |

---

## 3. 整体架构

**图 1：系统上下文（v0.9）**

```text
     ┌──────────────────────┐    ┌──────────────────────┐
     │ C 端 Web (:5174)     │    │ 运营区 /ops (:5174)  │
     │ 游客/升级/首页/搜索  │    │ 布局/SKU/活动/筛用户 │
     └──────────┬───────────┘    └──────────┬───────────┘
                │ Bearer + X-Device-Id      │
┌───────────────▼───────────────────────────▼───────────────┐
│  gldrama API  Gin :8883                                 │
│  /drama_walker/device /auth /oauth/mock /catalog /play /search    │
│  /history /favorite /paywall /pay /wallet /vip /unlock     │
│  /reward /config/home /config/tabs /ops/*                  │
└───────┬───────────────────┬───────────────────┬───────────┘
        │                   │                   │
   ┌────▼────┐        ┌─────▼─────┐       ┌─────▼─────┐
   │ MySQL   │        │ Stripe    │       │ catalog   │
   │ glstr_* │        │ + mock    │       │ JSON      │
   └─────────┘        └───────────┘       └───────────┘
```

### 3.1 与现有工程关系

| 现况 | 目标 |
|------|------|
| `front_end/drama_walker` | 演进为 gldrama UI；目录可改名 `gldrama`（M1 后） |
| `application/drama_walker` + `snow drama_walker` | 演进为 gldrama API；兼容期可双注册 `/content/*` 与 `/drama_walker/*` |
| `data/drama_walker/catalog.json` | 扩展 comic；逐步迁 MySQL `glstr_content` |
| Snow `:8882` | 保持隔离，不混路由 |

### 3.2 选型要点

| 点 | 选择 | 理由 |
|----|------|------|
| 用户域 | gldrama 独立用户表（开放问题：是否与 snow 打通） | 避免手账权限模型污染；后续可用 SSO |
| 媒资 | MVP 种子 JSON + 外链/本地 static；P1 表驱动 | 先跑通体验 |
| 支付 | Stripe Checkout 托管页 | 对齐 RD006，降 PCI |
| 金币 | 账户余额 + 流水表；业务侧乐观锁/条件更新 | 防超扣 |
| 激励 | 服务端任务状态机 + 幂等 `award_key` | 防刷 |

---

## 4. 领域模块划分（对应四大方向）

```text
service/drama_walker/          # 本批仍集中在 service.go + store（可再拆包）
  device / auth / guest / oauth_mock / merge
  catalog / play / search_highlight
  history / favorite
  paywall / sku_config / campaign_config / pay / wallet / vip / unlock
  reward（含 vip_days）
  home_layout / tabs / ops_user_filter
```

前端页面：

```text
front_end/drama_walker/src/
  pages/Home, Search, Detail, PlayVideo, PlayNovel, PlayComic
  pages/Account, Me, History, Favorites, Paywall, Rewards
  pages/ops/OpsHome, OpsLayout, OpsPaywall, OpsTasks, OpsUsers
```

---

## 5. 接口设计（HTTP）

统一响应：

```json
{ "error_code": 0, "error_msg": "success", "request_id": 123, "...": {} }
```

鉴权约定：

- `X-Device-Id`：几乎全站可带（设备注册后）
- `Authorization: Bearer <token>`：用户写接口与云同步必带
- 播放拉流：`/drama_walker/play/ticket` 校验权益后返回短时 `play_url`

### 5.1 用户

| 方法 | 路径 | 登录 | 说明 |
|------|------|------|------|
| POST | `/drama_walker/device/register` | 否 | fingerprint → `device_id`；可顺带签发游客 |
| POST | `/drama_walker/auth/guest` | 否 | 显式签发/复用游客 token（`account_type=guest`） |
| POST | `/drama_walker/auth/register` | 否 | 账密注册（正式号） |
| POST | `/drama_walker/auth/login` | 否 | 账密登录；可带游客 token 触发合并 |
| POST | `/drama_walker/auth/oauth/mock` | 可选游客 | body: `provider`+`mock_id_token` → 升级或登录 + 合并 |
| POST | `/drama_walker/auth/logout` | 是 | 失效 token |
| GET | `/drama_walker/me` | 是 | 资料 + `account_type` + VIP + 金币 |
| GET/POST | `/drama_walker/history/*` | 游客或正式 | list / upsert |
| GET/POST | `/drama_walker/favorite/*` | 游客或正式 | list / add / remove |
| GET | `/ops/users` | 运营（本版任意登录可调，演示） | query 条件筛用户 |

### 5.2 分发

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/drama_walker/catalog/list` | 列表；`q` 搜索；可选 `tab=rank\|new\|category` |
| GET | `/drama_walker/catalog/detail` | 含 units；返回 `content_url`；有权限时 `play_url`，否则 `lock_reason` |
| GET | `/drama_walker/search` | `q`；结果带 `title_highlight` / `summary_highlight` |
| GET | `/drama_walker/config/home` | 首页布局模块（banner/feed/…） |
| PUT | `/ops/config/home` | 保存首页布局 |
| GET | `/drama_walker/config/tabs` | 可配 Tab 列表 |
| PUT | `/ops/config/tabs` | 保存 Tab |
| POST | `/drama_walker/play/ticket` | 播放票据 |
| GET | `/drama_walker/health` | 探活 |

### 5.3 变现

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/drama_walker/paywall/list` | 上架 SKU + 活动装饰 |
| GET/PUT | `/ops/sku` | SKU 列表/保存（可配商品 F-M07） |
| GET/PUT | `/ops/campaigns` | 活动列表/保存（F-M08） |
| POST | `/drama_walker/pay/checkout` | Checkout |
| POST | `/drama_walker/pay/confirm_mock` | mock 确认入账 |
| POST | `/drama_walker/pay/webhook` | Stripe webhook |
| GET | `/drama_walker/wallet/balance` | 余额 |
| GET | `/drama_walker/wallet/ledger` | 流水 |
| GET | `/drama_walker/vip/status` | VIP |
| POST | `/drama_walker/unlock/coin` | 金币解锁 |

### 5.4 增长

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/drama_walker/reward/home` | 签到 + 任务（含 `reward_type`） |
| POST | `/drama_walker/reward/checkin` | 签到 |
| POST | `/drama_walker/reward/task/claim` | 领奖：coins 或 vip_days |
| PUT | `/ops/tasks` | 配置任务奖励 |
| POST | `/drama_walker/reward/ad/unlock` | 模拟广告解锁 |
| POST | `/drama_walker/reward/ad/coins` | 模拟广告领币 |
| POST | `/drama_walker/reward/share` | 分享领币 |
| POST | `/drama_walker/reward/push` | 模拟开通知 |

---

## 6. 数据模型（MySQL，表前缀 `glstr_`）

> MVP 可先种子 JSON 撑分发，同时落地账号/钱包/权益表；内容表可第二迭代迁入。

### 6.1 用户与设备

| 表 | 要点 |
|----|------|
| `glstr_device` | device_id PK；fingerprint；platform；channel；created_at |
| `glstr_user` | id；username 可空；password_hash 可空；nickname；`account_type`=`guest\|password\|oauth_google\|oauth_meta\|oauth_tiktok`；channel；platform；last_active_at；created_at |
| `glstr_oauth_bind` | provider；subject；user_id；UK(provider,subject) |
| `glstr_session` | token；user_id；expire_at |
| `glstr_user_device` | user_id ↔ device_id |
| `glstr_merge_log` | merge_key UK；from_uid；to_uid；created_at |

### 6.2 内容（分发）

| 表 | 要点 |
|----|------|
| `glstr_content` | id；type；title；cover；summary；status；ext_json |
| `glstr_content_unit` | id；content_id；ordinal；title；access；coin_price；payload_ref（正文/播放地址键） |

### 6.3 历史与收藏

| 表 | 要点 |
|----|------|
| `glstr_history` | user_id；content_id；unit_id；progress_sec / page；updated_at；UK(user,content) |
| `glstr_favorite` | user_id；content_id；created_at；UK(user,content) |

### 6.4 变现与运营配置

| 表 | 要点 |
|----|------|
| `glstr_sku` | id；kind=`coin_pack\|vip`；title；price_cents；coins；vip_days；sort；enabled；payload_json |
| `glstr_campaign` | id；name；sku_ids；type；value_json；start_at；end_at；priority；enabled |
| `glstr_home_layout` | id=`default`；modules_json（banner 列表 + 模块 order/enabled） |
| `glstr_tab_config` | tab_key PK；display_name；enabled；sort |
| `glstr_order` | id；user_id；sku_id；campaign_snapshot；status；created_at |
| `glstr_wallet` | user_id PK；balance；updated_at |
| `glstr_wallet_ledger` | id；user_id；delta；biz_type；biz_id；UK(biz_type,biz_id) |
| `glstr_vip` | user_id PK；expire_at |
| `glstr_unlock` | user_id；unit_id；source；UK(user,unit) |

### 6.5 增长

| 表 | 要点 |
|----|------|
| `glstr_reward_task` | task_code；title；`reward_type`=`coins\|vip_days`；reward_value；rule_json；enabled |
| `glstr_reward_progress` | user_id；task_code；date；status；UK(user,task,date) |
| `glstr_checkin` | user_id；date；UK(user,date) |

时间字段统一 **unix ms BIGINT**。无 MySQL 时上述结构落在 `store.go` 内存等价物，接口不变。

---

## 7. 关键流程

### 7.1 金币解锁（变现核心）

```text
客户端 POST /drama_walker/unlock/coin { unit_id }
  → 鉴权用户
  → 查 unit.access/coin_price
  → 已解锁则直接成功
  → BEGIN
       条件更新 wallet.balance >= price
       写 ledger（biz_id=unlock:{user}:{unit}）
       写 unlock 行
     COMMIT
  → 返回新余额
```

### 7.2 播放鉴权

```text
POST /drama_walker/play/ticket { type, content_id, unit_id }
  → 免费：直接通过
  → 已有金币解锁：通过，不扣币
  → type=video 且 VIP 未过期：通过，不扣币
  → 小说/漫画不因 VIP 通过
  → 否：allowed=false，带 coin_price 与原因
```

### 7.3 支付到账

```text
Checkout 按当前活动快照写入订单（活动 id、实付分、加赠金币、限时加赠、加天）
  → 模拟确认或 Stripe webhook 只按这份快照入账，重复确认不加
  → coin_pack: 加基础金币
       快照里的首充加赠记 first_bonus，只在第一笔成功金币包
       快照里的限时加赠记 campaign，与首充不同单
       记 coinPackOnce
  → vip: 周卡 +7 天、月卡 +30 天、年卡 +365 天；首周快照另加 3 天
       未到期从原到期时间往后加
优先级：金币包先看首充资格，否则再看大档限时窗；周卡看是否已领首周加天。
```

### 7.4 签到发奖

```text
POST /drama_walker/reward/checkin
  → 当日已有记录则拒绝，余额不变
  → 昨日有签到则 streak+1，满 7 天后回到 1
  → 否则 streak=1
  → 奖励依次为 10、15、20、25、30、40、50
```

### 7.5 短剧闭环（本版实现）

规则以 PRD §8.3 为准。账号仍在 `service/gldrama` 内存表，重启清空。

| 点 | 做法 |
|----|------|
| 免费钩子 | `catalog.go` 在装载时把 `type=video` 的前 `free_count` 集写成 `free`。缺省 3。其后写成 `coin`，未标价则为 10。种子《夜班便利店》有第 4 集且未标价 |
| 竖屏连播 | `PlayVideo.tsx` 使用 9:16 舞台。上滑下一集，下滑上一集，播完调用同一套切换。下一集由票据决定是否出付费墙，切换本身不扣币 |
| 选集 | 播放页按钮打开选集。`access=coin` 且本页尚未拿到通过票据时显示锁和金币价 |
| 集内付费墙 | 锁集时封面留在舞台上，付费墙盖住下半部。已登录且余额够显示「解锁本集」；不够显示「去充值」；未登录去登录。旁边有开通 VIP |
| 继续观看 | 首页取 `/drama_walker/history/list` 里 `content_type=video` 且 `updated_at` 最新的一条。没有则不渲染该栏 |
| 商品 | `coin_100/500/1200` 与 `vip_week/vip_month/vip_year`。确认订单走 `confirm_mock`。下单时把活动快照写进订单。首充：小档实付 99 分加赠 20，中档 499 分加赠 100，大档 999 分加赠 300。2026-10-01 至 2026-12-31 已用过首充后再买大档加 80。同一笔只命中一个活动。`GET /drama_walker/campaign/list` 与 `GET /drama_walker/paywall/list`（按登录用户装饰实付和角标） |
| 签到 | `RewardHome` 返回 `schedule` 与当日可得 `checkin_reward`。注册仍送 50 |
| iOS | `HomeView` 对齐继续观看、搜索、题材、For You、新品、主推。`PlayVideoView` 有锁标、竖屏、上下滑、进度、重播、分享、模拟看完和模拟插屏。`ProfileView` 可切语言并领取模拟通知金币。充值页仍在网页 |

本版补齐调研里标 ●、上一版还没有的演示能力：

| 点 | 做法 |
|----|------|
| 广告解锁 / 领币 | 内存按自然日计数，上限各 5。解锁写 `source=ad`，不扣币。`GET /drama_walker/reward/home` 带 `ad_unlock_left`、`ad_coin_left` |
| 分享 / 通知 | 分享按日去重 +5。通知领币按账号去重 +20。前端只复制链接或记本地开关，不调系统推送 |
| 首周 / 年卡 | 第一张 `vip_week` 到账 10 天，之后周卡 7 天。`vip_year` 为 365 天 |
| For You | 前端用列表里的 `tags` 和最近一条短剧历史算重合，不新增推荐服务 |
| 新品 | 目录字段 `released_at`（`YYYY-MM-DD`），缺省排后 |
| 搜索 | 复用 `GET /drama_walker/catalog/list?q=`。热词与最近 8 条历史在浏览器 `localStorage` |
| 插屏 | 非 VIP 用 `localStorage` 记当天是否已关。VIP 读 `/drama_walker/me` 的 `vip` |
| 语言 | Web 用 `src/i18n.ts` 和 `localStorage` 键 `gldrama:lang`。iOS 用 `UserDefaults` 键 `gldrama.lang` |

单测：`catalog_drama_test.go`、`drama_test.go`（含 `TestUnlockRemainingPack`）、`oauth_merge_test.go`。F-R12 倍速在 `PlayVideo.tsx`；F-R14 打包价为剩余付费集单价之和的 80%（低于原价）。离线、配音、真 Push、真 OAuth SDK 不实现。

### 7.6 游客签发与 mock OAuth 升级

```text
POST /drama_walker/device/register → device_id
POST /drama_walker/auth/guest { device_id } → guest token（同 device 复用未升级游客）
POST /drama_walker/auth/oauth/mock
  provider, mock_id_token="mock:<provider>:<subject>", Authorization? guest
  → 校验 token 前缀
  → 查 oauth_bind
       无绑定且当前为游客：升级当前 uid 的 account_type，写绑定，发正式 token；符合条件发新人礼
       无绑定且无游客：建正式号
       已绑定：发该 uid token；若带了游客 token 且 uid 不同则 MergeGuest(from,to)
  → Merge：history 取新、favorite 并集、wallet 相加、unlock 并集、vip max(expire)；merge_key 幂等
```

### 7.7 详情鉴权 URL / 布局 / 搜索高亮

```text
GET /drama_walker/catalog/detail?type&id&unit_id?
  → content_url = "/detail/{type}/{id}"
  → 若 unit 有权限：play_url = ticket 同规则短链；否则 play_url="" + lock_reason

GET /drama_walker/config/home → modules[]
GET /drama_walker/search?q= → items[].title_highlight 用 <em>q</em> 包裹（大小写不敏感）
```

---

## 8. 前端信息架构与状态

| 模块 | 本地状态 | 云端 |
|------|---------|------|
| device_id | localStorage | device 表 |
| token（含游客） | localStorage | session 表 |
| 搜索历史 | localStorage 最近 8 条 | — |
| 播放器进度 | 定时 upsert history | history 表 |
| 布局/Tab | 拉取 config 缓存 | home_layout / tab_config |

路由见 PRD §7；`/ops/*` 仅 Web。品牌文案统一 gldrama。

---

## 9. 启动与迁移计划

### 9.1 近期（兼容）

```bash
./bin/snow drama_walker          # 仍启动 :8883
cd front_end/drama_walker && npm run dev   # :5174
```

### 9.2 命名迁移（建议分两步）

1. **文档与 UI 文案**先全面 gldrama（本 RD v0.2）  
2. **代码 rename**：`gldrama` → `gldrama`，`gldrama` → `gldrama`，CLI `gldrama`；旧命令别名保留 1～2 个迭代  

### 9.3 数据迁移

- `InitSchema` 增加 `glstr_*` 建表  
- catalog.json 增加 `comic` 种子；并行写 MySQL 开关 `GLSTR_CATALOG_SOURCE=json|mysql`

---

## 10. 测试计划

| 编号 | 用例 | 期望 |
|------|------|------|
| T-U1 | 设备注册两次 | 同一 fingerprint 返回同一 device_id（或明确轮换策略） |
| T-U2 | 登录后写历史 | 换浏览器 Token 可拉到 |
| T-D1 | list 三 type | 各类非空 |
| T-D2 | 无权益 play/ticket | 403/402 + 文案 |
| T-M1 | 金币刚好够解锁 | 余额正确；重复请求幂等 |
| T-M2 | 短剧 VIP 有效期内 | 付费集可播且不扣币；小说 vip 章仍拒绝 |
| T-M3 | VIP 过期 | 未金币解锁的短剧付费集重新拒绝；已金币解锁的集仍可播 |
| T-M4 | 首充 | 第一笔小档到账 120；第二笔中档只到账 500 |
| T-G1 | 同日两次签到 | 第二次失败且余额不变 |
| T-G3 | 七日签到 | 连续奖励 10 到 50，第 8 天回到 10；断签回到 10 |
| T-G2 | 任务重复 claim | 不双发 |

---

## 11. 风险与监控

| 风险 | 缓解 |
|------|------|
| 金币超扣 | 单行条件更新 + 流水唯一键 |
| Webhook 丢单 | 订单状态机 + 补单脚本 |
| 激励回调伪造 | 签名、IP 限制、仅 P1 开放 |
| 媒资盗链 | ticket 短 TTL |
| 与 RD006 SKU 混乱 | gldrama SKU 表独立；Stripe metadata 带 `app=gldrama` |

监控建议：解锁失败率、支付成功数、签到 DAU、ticket 403 率。

---

## 12. 任务拆解（摘要）

| 编号 | 任务 | 对应 F | 人日 |
|------|------|--------|------|
| T1～T12 | 历史短剧闭环（已落地） | F-R* / 基础 UDMG | 28 |
| T13 | 游客签发 + mock OAuth 升级 + 资产合并 + 持久化层 | F-U01/03/08/09 | 3 |
| T14 | 详情 content_url/play_url 鉴权；搜索高亮；布局/Tab 配置 API | F-D02/06/11～13 | 3 |
| T15 | `/ops` 配置页：布局/Tab/SKU/活动/任务 | F-B05、F-M07/08、F-G06 配 | 3 |
| T16 | 付费墙读可配 SKU/活动；购买解锁回归 | F-M07/08 | 2 |
| T17 | 任务 reward_type=vip_days；运营用户筛选 | F-G06、F-U11 | 2 |
| T18 | 单测 + delivery 门禁校正 | — | 1 |
| | **本批 M8 小计** | | **14** |
| | **累计** | | **42** |

与 progress.md 分组一一对应：文档 D* → 实现按上表 T13～T17。

---

## 13. 变更记录

| 日期 | 版本 | 说明 |
|------|------|------|
| 2026-10-18 | v0.1 | gldrama：catalog + 双播放页 |
| 2026-10-18 | v0.2 | 升级 gldrama：四方向模块、表结构、支付/金币/VIP/激励、迁移策略 |
| 2026-10-18 | v0.3 | 体裁字段 genre/heat/episodes；首页 Trend 3×3 + Feed 2×2；底栏首页/Profile |
| 2026-10-18 | v0.5 | 映射 F-R01～F-R14；§11 增加 T8～T12 |
| 2026-10-18 | v0.6 | §7.5 写明内存实现与落点。F-R01～F-R10 按该节落地；F-R11～F-R14 仍不实现 |
| 2026-10-18 | v0.7 | 对照海外短剧功能调研补接口与首页/播放器落点。F-R12、F-R14 仍不实现 |
| 2026-10-18 | v0.8 | F-R23：活动快照入账 |
| 2026-11-18 | v0.9 | 映射 F-U08～11、F-D11～13、F-M07/08、F-G06、F-B05；§5 新接口；§6 配置表；§7.6/7.7；§12 T13～T18 |

## 14. 门禁 F01～F12 落点

| F | 落点 |
|---|------|
| F01 | `IssueGuest` / device register；`api.ts` ensureGuest |
| F02 | `OAuthMock` / `mergeGuest`；Me/Account 升级按钮 |
| F03 | `CatalogDetailView`；`Detail.tsx` |
| F04 | `GetHomeLayout`/`GetTabs`；Home/TabPage/OpsLayout |
| F05 | `Search` + highlight；`Search.tsx` |
| F06 | `SaveSKUs`/`PaywallList`；OpsPaywall |
| F07 | `SaveCampaignConfigs`/`CampaignList` |
| F08 | `ClaimTask` vip_days；OpsTasks/Rewards |
| F09 | `FilterUsers`；OpsUsers |
| F10 | `/ops/*` 路由与页面 |
| F11 | Detail 分享 + rewardShare |
| F12 | 既有 drama/paywall/reward 闭环 |
