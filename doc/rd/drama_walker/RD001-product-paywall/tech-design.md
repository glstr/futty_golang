# RD006 商品管理与付费墙 - 技术设计文档（Tech Design）

> 文档类型：**技术设计文档 (Tech Design)** —— 本文件回答「怎么做、用什么做、有哪些技术风险、如何在沙盒里验收」。
> 前置阅读：[requirement.md](./requirement.md)。范围不超过 PRD §2.3。
> 关键词：**Stripe · PayPal · Apple · Google · Checkout · MySQL · Go · React**
> 状态标签：`草稿`

---

## 1. 技术卡片（TL;DR）

| 字段 | 内容 |
|------|------|
| 对应 RD | RD006（PRD 同目录 `requirement.md`） |
| 设计文档名称 | 商品管理与付费墙技术设计 |
| 技术负责人 | 待定 |
| 创建日期 | 2026-09-24 |
| 版本号 | v0.1 |
| 当前状态 | `草稿` |
| **涉及端** | 后端 Go / 前端 React+TS |
| **涉及存储** | MySQL。不使用 SeaweedFS、ES、IndexedDB |
| **新增外部依赖** | Go：`github.com/stripe/stripe-go`（实现时锁定当时的 v82 稳定版）。前端不引入 `@stripe/stripe-js`，托管页用整页跳转 |
| **预估工期** | 后端 4 人日 + 前端 3 人日 + 沙盒联调 2 人日 = **合计 9 人日** |
| 相关 PR | 开发完成后补 |

⚠️ 技术负责人仍是「待定」。

响应格式以本仓库为准，不用模板里的 `code` / `msg`。现有 `CommonResponse` 是 `error_code`、`error_msg`、`request_id`，业务字段与它们平级。见 `doc/knowledge/base/http-api.md`。

---

## 2. 需求映射（WHAT → HOW）

| PRD F 编号 | 功能名称 | 对应章节 | 落点 |
|-----------|---------|---------|------|
| F01 | 主页入口 | §6.2 | `Profile.tsx` 增加入口卡片；`App.tsx` 增加 `/pay`、`/pay/result` |
| F02 | 商品列表 | §4.2 API-01、§5.1 `product` | `GET /snow/product/list`；页面 `pages/Pay/ProductAdmin.tsx` |
| F03 | 单次商品新建 / 修改 / 删除 | §4.2 API-02～04、§7.2 | `service/product.go`。新建和修改只写 MySQL。一次性支付发生在 F06 |
| F04 | 订阅商品新建 / 修改 / 删除 | §7.3 | 新建时先在 Stripe 创建 Product + recurring Price，再落库。改价新建 Price。删除时 Stripe Product `active=false` |
| F05 | 付费墙编排 | §4.2 API-05、API-06 | `product.on_paywall` + `sort_index`。公开列表 `GET /snow/paywall/list` |
| F06 | 唤起 Stripe Checkout 托管页 | §7.4 | `POST /snow/pay/checkout` 返回 `url`，前端 `location.assign(url)` |
| F07 | 支付结果回站 | §7.5 | 成功/取消 URL 回到 `/pay/result`。`POST /snow/stripe/webhook` 写 `pay_order` / `pay_subscription` |

`/tools/revenue` 是现成的示例折线图，本 RD 不改它，也不把它当成商品入口。

---

## 3. 整体架构

### 3.1 系统分层

```
作品墙 Profile (/)
        │ 入口卡片
        ▼
前端 /pay
  ├─ 商品管理（需登录，Bearer）
  └─ 付费墙（可匿名）
        │ 点击商品
        ▼
POST /snow/pay/checkout
        │ 返回 Stripe Checkout Session.url
        ▼
浏览器整页跳到 checkout.stripe.com（托管页）
        │ 付完 / 取消
        ▼
/pay/result
        ▲
        │ checkout.session.completed 等
stripe listen → POST /snow/stripe/webhook → MySQL
```

后端仍是 Gin `:8882`，`httpserver/router.go` 的 `LoadRouter`。商品写接口挂在现有 `middleware.RequireLogin` 组里。付费墙列表、创建 Checkout、Webhook 不走登录中间件。

Stripe 只连沙盒 **snow tech sandbox**。进程启动时若 `STRIPE_SECRET_KEY` 以 `sk_live_` 开头，支付相关路由拒绝服务并打错误日志，避免误连生产。

### 3.2 选型

| # | 选型点 | 备选 | 采用 | 理由 |
|---|--------|------|------|------|
| 1 | 结账 UI | 站内 Payment Element / Stripe.js | **Checkout 托管页，前端只跳 `session.url`** | PRD 指定托管页。卡号不进本站，前端不必装 Stripe.js |
| 2 | 单次商品何时进 Stripe | 建档时就建 Product | **建档只写 MySQL；结账时 `price_data` 做一次性支付** | PRD：只有订阅商品在新建时创建 Stripe 商品 |
| 3 | 订阅商品何时进 Stripe | 第一次有人买时再建 | **新建接口里同步创建 Product + recurring Price，拿到 id 再提交本站记录** | 建档失败不能留下一条没有 Stripe 编号的订阅 |
| 4 | 改价 | 改原 Price 的金额 | **新建 Price，停用旧 Price，本站改 `stripe_price_id`** | Stripe Price 金额不可变。已有订阅保持原价 |
| 5 | 付费墙关系 | 独立墙表 | **`product.on_paywall` + `sort_index`** | PRD 只有一面墙 |
| 6 | 支付是否成功 | 只看成功回跳 | **回跳只做展示；落账以 Webhook 签名校验后的事件为准** | 回跳可以被人伪造 |
| 7 | 币种 | 多币种 | **USD，金额用美分整数** | PRD 本版约定 |

---

## 4. 接口设计（HTTP API）

路径前缀 `/snow/`。响应：

```json
{
  "error_code": 0,
  "error_msg": "success",
  "request_id": 123,
  "product": {}
}
```

`error_code != 0` 时 `error_msg` 用简体中文，前端直接提示。Handler 沿用现有写法：`context.GetContext()`，结束时 `logger.Notice` 和归还 context，错误经 `views.GetErrInfoFromErr`。

| error_code | 何时 |
|------------|------|
| 0 | 成功 |
| 400 | 参数不合法（空名称、价格 ≤ 0、类型和周期不匹配、改类型） |
| 401 | 商品管理未登录 |
| 404 | 商品不存在或已删除 |
| 409 | 商品不在付费墙或已删除，不能创建结账 |
| 502 | Stripe API 失败。本站订阅商品不落库 |

### 4.1 接口总表

| 编号 | 方法 | 路径 | 登录 | 作用 |
|------|------|------|------|------|
| API-01 | GET | `/snow/product/list` | 要 | 管理列表，含未上墙商品 |
| API-02 | POST | `/snow/product/create` | 要 | 新建。`kind=2` 时同步建 Stripe |
| API-03 | POST | `/snow/product/update` | 要 | 修改。订阅改价会新建 Stripe Price |
| API-04 | POST | `/snow/product/delete` | 要 | 软删除。订阅同时停用 Stripe Product |
| API-05 | POST | `/snow/product/paywall` | 要 | 加入、移出或重排付费墙 |
| API-06 | GET | `/snow/paywall/list` | 不要 | 只返回在墙上且未删除的商品 |
| API-07 | POST | `/snow/pay/checkout` | 不要 | body: `product_id` + `provider`（`stripe\|paypal\|apple\|google`，默认 stripe）；返回 `url` / `session_id` / `provider` / `mock` |
| API-08 | GET | `/snow/pay/order` | 不要 | 用 `session_id` 查这笔的展示状态 |
| API-09 | POST | `/snow/stripe/webhook` | 不要 | Stripe 签名通知。必须读原始 body |
| API-10 | GET | `/snow/pay/providers` | 不要 | 返回可用渠道列表（含是否 mock） |
| API-11 | POST | `/snow/pay/confirm_mock` | 不要 | body: `session_id`；仅 mock 会话；幂等写成 paid（与 webhook 同路径） |
| API-12 | POST | `/snow/paypal/webhook` | 不要 | PayPal 通知（MVP 可接 mock JSON） |
| API-13 | POST | `/snow/apple/webhook` | 不要 | Apple 通知占位 / mock |
| API-14 | POST | `/snow/google/webhook` | 不要 | Google 通知占位 / mock |

### 4.2 商品

`kind`：`1` 单次，`2` 订阅。`interval`：单次为 `0`，订阅为 `1` 每月或 `2` 每年。`amount_cents` 为正整数。

创建请求：

```json
{
  "kind": 2,
  "name": "每月手账",
  "description": "按月",
  "amount_cents": 499,
  "interval": 1
}
```

创建成功在响应里带 `product`：`id`、`kind`、`name`、`description`、`amount_cents`、`currency`（固定 `usd`）、`interval`、`on_paywall`、`sort_index`、`stripe_product_id`、`stripe_price_id`。单次商品这两个 Stripe 字段为空字符串。

更新请求带 `id` 以及要改的名称、说明、金额、周期。缺少的字段视为不改。`kind` 若出现且与库中不一致，返回 400。

删除请求：`{ "id": 1 }`。

付费墙编排：

```json
{ "id": 1, "on_paywall": true, "sort_index": 10 }
```

`sort_index` 越小越靠前。只改其中一个字段时，另一个保持原值。

### 4.3 付费墙与结账

`GET /snow/paywall/list` 的每一项比管理列表少内部字段，保留购买者需要的：`id`、`kind`、`name`、`description`、`amount_cents`、`currency`、`interval`。按 `sort_index`、`id` 升序。

`POST /snow/pay/checkout` 请求 `{ "product_id": 1 }`。成功：

```json
{
  "error_code": 0,
  "error_msg": "success",
  "request_id": 1,
  "url": "https://checkout.stripe.com/c/pay/cs_test_...",
  "session_id": "cs_test_..."
}
```

商品已删除或不在墙上：409，不返回 `url`。

`GET /snow/pay/order?session_id=cs_test_...` 返回 `status`（`pending` / `paid` / `canceled`）、`kind`、`product_name`。查不到该 `session_id` 返回 404。不返回完整邮箱。

### 4.4 Webhook

`POST /snow/stripe/webhook`，头 `Stripe-Signature`。校验失败返回 400。校验通过且事件已处理过：返回 200，不重复改状态。处理成功返回 200。临时性数据库失败返回 500，让 Stripe 重试。

---

## 5. 数据模型设计

MySQL 8，InnoDB，utf8mb4。软删除用 `deleted_at`。建表放在 `service/data/product_repo.go` 的 `InitSchema`，并在 `scripts/tools/init_mysql_schema.go` 注册。

### 5.1 `product`

| 列 | 类型 | 约束 | 说明 |
|----|------|------|------|
| id | BIGINT UNSIGNED | PK AI | |
| kind | TINYINT | NOT NULL | 1 单次，2 订阅 |
| name | VARCHAR(80) | NOT NULL | |
| description | VARCHAR(500) | NOT NULL DEFAULT '' | |
| amount_cents | INT UNSIGNED | NOT NULL | 当前标价，美分 |
| currency | CHAR(3) | NOT NULL DEFAULT 'usd' | |
| interval_unit | TINYINT | NOT NULL DEFAULT 0 | 0 无，1 月，2 年 |
| on_paywall | TINYINT | NOT NULL DEFAULT 0 | 1 在墙上 |
| sort_index | INT | NOT NULL DEFAULT 0 | |
| stripe_product_id | VARCHAR(64) | NOT NULL DEFAULT '' | 仅订阅有值 |
| stripe_price_id | VARCHAR(64) | NOT NULL DEFAULT '' | 当前用于新结账的 Price |
| created_by | BIGINT UNSIGNED | NOT NULL | 登录用户 id |
| created_at / updated_at | DATETIME | NOT NULL | |
| deleted_at | DATETIME | NULL | |

索引：`idx_paywall (on_paywall, sort_index, id)`，`idx_stripe_product (stripe_product_id)`。

### 5.2 `pay_order`

一笔 Checkout Session 一行。

| 列 | 类型 | 说明 |
|----|------|------|
| id | BIGINT UNSIGNED PK | |
| product_id | BIGINT UNSIGNED NOT NULL | 下单时的商品，商品后来被删也保留 |
| kind | TINYINT NOT NULL | 下单时的类型快照 |
| amount_cents | INT UNSIGNED NOT NULL | 下单时金额快照 |
| currency | CHAR(3) NOT NULL | |
| checkout_session_id | VARCHAR(128) NOT NULL UNIQUE | `cs_test_...` |
| status | TINYINT NOT NULL | 1 已创建，2 已支付，3 已取消，4 失败 |
| stripe_customer_id | VARCHAR(64) NOT NULL DEFAULT '' | |
| stripe_subscription_id | VARCHAR(64) NOT NULL DEFAULT '' | 订阅结账才有 |
| created_at / updated_at | DATETIME | |

### 5.3 `pay_subscription`

| 列 | 类型 | 说明 |
|----|------|------|
| id | BIGINT UNSIGNED PK | |
| product_id | BIGINT UNSIGNED NOT NULL | |
| stripe_subscription_id | VARCHAR(64) NOT NULL UNIQUE | |
| stripe_customer_id | VARCHAR(64) NOT NULL DEFAULT '' | |
| status | VARCHAR(32) NOT NULL | 与 Stripe 订阅状态一致，如 `active`、`canceled`、`past_due` |
| created_at / updated_at | DATETIME | |

### 5.4 `stripe_event`

| 列 | 类型 | 说明 |
|----|------|------|
| event_id | VARCHAR(64) PK | `evt_...` |
| event_type | VARCHAR(64) NOT NULL | |
| created_at | DATETIME NOT NULL | 本站处理时间 |

重复投递插入冲突则直接当已处理。

---

## 6. 前后端模块落点

### 6.1 后端

| 文件 | 动作 | 职责 |
|------|------|------|
| `service/data/product_repo.go` | 新增 | 四张表 DDL 与读写 |
| `service/product.go` | 新增 | 校验、软删除、付费墙标记 |
| `service/stripe_pay.go` | 新增 | Stripe Product / Price / Checkout / Webhook。密钥只在这里读 |
| `httpserver/controller/handler/product.go` | 新增 | API-01～05 |
| `httpserver/controller/handler/pay.go` | 新增 | API-06～09。Webhook 用原始 body |
| `httpserver/router.go` | 修改 | 管理接口进 `RequireLogin` 组；公开接口单独注册 |
| `scripts/tools/init_mysql_schema.go` | 修改 | 注册 `ProductService.InitSchema` |
| `global` 或现有配置读取处 | 修改 | 增加 §9.1 的环境变量 |

不新增 SeaweedFS、不改账号表。

### 6.2 前端

| 文件 | 动作 | 职责 |
|------|------|------|
| `front_end/snow_world/src/pages/Profile.tsx` | 修改 | 作品墙增加「商品与付费」卡片，链到 `/pay`。样式沿用现有宝宝入口卡片 |
| `front_end/snow_world/src/App.tsx` | 修改 | `/pay`、`/pay/result` |
| `front_end/snow_world/src/pages/Pay/PayHome.tsx` | 新增 | 两个分区：商品管理、付费墙 |
| `front_end/snow_world/src/pages/Pay/ProductAdmin.tsx` | 新增 | 列表、新建、编辑、删除确认、上下墙、排序 |
| `front_end/snow_world/src/pages/Pay/Paywall.tsx` | 新增 | 墙上商品。点击后请求 checkout，再跳转 |
| `front_end/snow_world/src/pages/Pay/PayResult.tsx` | 新增 | 读 query `status` 与 `session_id`，再请求 API-08 |
| `front_end/snow_world/src/config/api.ts` | 修改 | 上述路径和类型 |
| `front_end/snow_world/src/pages/Pay/Pay.css` | 新增 | 奶粉白 `#FFFBF7`、薄荷绿 `#A7E0C4`、桃粉 `#F6C6C6`，和主页一致 |

商品管理在未登录时引导到现有账号登录，不在本页做第二套登录。付费墙不包 `BabyGate`。

---

## 7. 关键技术细节与风险

### 7.1 配置与密钥

| 变量 | 作用 |
|------|------|
| `STRIPE_SECRET_KEY` | 沙盒私钥，`sk_test_`。只在后端进程环境中 |
| `STRIPE_WEBHOOK_SECRET` | `stripe listen` 打印的 `whsec_` |
| `STRIPE_SANDBOX_NAME` | 固定 `snow tech sandbox`，写进启动日志，便于验收核对 |
| `PAY_WEB_ORIGIN` | 前端原点，本地默认 `http://127.0.0.1:5173`。用来拼成功/取消 URL |

密钥不写入仓库、不写入本设计正文、不打进前端包。日志里只留 Stripe 对象 id 的前后四位。

启动检查：密钥为空则支付接口返回 502，商品管理里的单次商品仍可保存；订阅新建同样 502 且不落库。密钥为 `sk_live_` 则支付与订阅新建一律拒绝。

### 7.2 单次商品

创建和修改只校验并写 `product`。`stripe_product_id`、`stripe_price_id` 保持空。删除只设 `deleted_at`，并把 `on_paywall` 置 0。

结账时（§7.4）用 Checkout `mode=payment`，`line_items[0].price_data`：

- `currency=usd`
- `unit_amount=amount_cents`
- `product_data.name` / `description` 取当前商品文案

不在 Stripe 预建可复用的 Product。

### 7.3 订阅商品与 Stripe 对齐

新建顺序：

1. 校验名称、金额、周期。
2. 调 Stripe `Product.create`：`name`、`description`，`metadata.local_kind=subscription`。
3. 调 Stripe `Price.create`：`product` 为上一步 id，`currency=usd`，`unit_amount`，`recurring.interval` 为 `month` 或 `year`。
4. 两步都成功后插入 `product`，写入两个 id。
5. 第 2 步成功、第 3 步失败：调用 Product `active=false`，本站不插入。
6. 第 4 步插入失败：同样停用该 Product，接口返回 502。本站列表里不能出现没有编号的订阅行。

修改名称或说明：`Product.update` 与本站同一事务外先改 Stripe，成功后再改本站。Stripe 失败则本站不改。

修改金额或周期：

1. 用当前 `stripe_product_id` 新建 Price。
2. 将旧 `stripe_price_id` 设为 `active=false`。
3. 本站更新 `amount_cents`、`interval_unit`、`stripe_price_id`。
4. 不修改已经存在的 Stripe Subscription，避免在订用户被立刻改价。

删除：本站 `deleted_at`，`on_paywall=0`，Stripe Product `active=false`，当前 Price `active=false`。不调用 Stripe 的删除接口。

### 7.4 Checkout 托管页

只接受未删除且 `on_paywall=1` 的商品。

| | 单次 | 订阅 |
|--|------|------|
| mode | `payment` | `subscription` |
| 行项目 | `price_data`（§7.2） | `price=product.stripe_price_id` |
| 成功 URL | `{PAY_WEB_ORIGIN}/pay/result?status=success&session_id={CHECKOUT_SESSION_ID}` | 同左 |
| 取消 URL | `{PAY_WEB_ORIGIN}/pay/result?status=cancel&session_id={CHECKOUT_SESSION_ID}` | 同左 |

Session `metadata` 写入 `product_id` 和 `kind`。`client_reference_id` 写本站商品 id 的十进制字符串。

先向 Stripe 创建 Session，成功后再插入 `pay_order`（status=1）。若插库失败，把错误返回给前端，不跳转；Stripe 上那张未支付的 Session 过期即可，不在本站记一笔对不上的已支付。

前端拿到 `url` 后执行 `window.location.assign(url)`。不打开站内 iframe，不渲染卡号输入框。

### 7.4.1 多渠道结账（F08）

`POST /snow/pay/checkout` 增加 `provider`：

| provider | 有密钥 | 无密钥（MVP） |
|----------|--------|----------------|
| `stripe` | 现有 CreateCheckout | 仍要求 test key（不变） |
| `paypal` | 创建 PayPal Order（后续） | `session_id=pp_mock_*`，`mock=true`，`url` 指向本站 `/pay/result?status=success&session_id=...&mock=1` |
| `apple` | StoreKit / ASN（后续） | `session_id=ap_mock_*`，同上 |
| `google` | Play Billing（后续） | `session_id=gp_mock_*`，同上 |

mock 路径：

```text
checkout(provider) → InsertOrder(session_id, status=created)
  → 前端若 mock：POST /snow/pay/confirm_mock { session_id }
      → 调 completeCheckout 等价逻辑（paid；订阅写合成 sub id）
  → 或前端跳 result 页时自动 confirm_mock
渠道 webhook（paypal/apple/google）收到成功事件时走同一 completeCheckout
```

`pay_order.checkout_session_id` 仍作唯一键；前缀区分渠道。幂等：已 paid 再确认直接成功。

### 7.5 Webhook

本地转发：

```bash
stripe listen --forward-to localhost:8882/snow/stripe/webhook
```

监听并处理：

| 事件 | 本站动作 |
|------|----------|
| `checkout.session.completed` | 按 `checkout_session_id` 找到 `pay_order`。`payment_status=paid` 时把订单改为已支付。模式为订阅时，写入或更新 `pay_subscription`，状态取订阅对象 |
| `checkout.session.expired` | 若订单仍是「已创建」，改为已取消 |
| `customer.subscription.updated` | 按 `stripe_subscription_id` 更新 `pay_subscription.status` |
| `customer.subscription.deleted` | 状态改为 `canceled` |
| `invoice.paid` | 若能关联到订阅，把订阅保持为有效；不新造订单类型 |
| `invoice.payment_failed` | 订阅状态改为 `past_due`。不把历史已支付订单改回未支付 |

处理前插入 `stripe_event`。主键冲突说明已处理。签名使用 `webhook.ConstructEvent(payload, header, secret)`，payload 必须是未经 JSON 重新序列化的原始字节。

成功页的 `status=success` 只决定文案。API-08 在 Webhook 未到时返回 `pending`，页面写「结账已提交，到账确认中」。只有订单 status=2 时才显示已支付。

### 7.6 风险

| 风险 | 处理 |
|------|------|
| 沙盒名称和密钥不是同一账号 | 验收时用 `stripe whoami` 核对显示名包含 snow tech sandbox，再跑 AC |
| Webhook 比浏览器回跳慢 | 成功页允许 `pending`，不在回跳当时把订单写成已支付 |
| 运营连续点两次新建，Stripe 出现两个 Product | 创建订阅时带 Idempotency-Key：`sub-{user_id}-{name}-{amount_cents}-{interval}`，同一密钥 24 小时内重复提交复用同一次 Stripe 创建。本站插入使用该 `stripe_product_id` 的唯一检查，重复则返回已有商品 |
| 公开的 session 查询被枚举 | `cs_test_` id 由 Stripe 生成，接口只返回状态和商品名 |

---

## 8. 测试方案

### 8.1 自动化

- `service/product` 表驱动测试：空名称、0 金额、改 `kind`、订阅缺周期，均返回参数错误。
- Stripe 用接口替身：订阅创建在 Price 失败时不插入行，并调用了停用 Product。
- Webhook 测试：错误签名 400；同一 `event_id` 两次，订单只从「已创建」变「已支付」一次；`checkout.session.expired` 不覆盖已支付。

不在单测里访问真实 Stripe。

### 8.2 沙盒手工

环境：本机 snow `:8882`、前端 `:5173`、Stripe CLI 已登录且沙盒为 **snow tech sandbox**。卡号用 Stripe 测试卡 `4242`，不要用真实卡。

步骤与 PRD §7.1 AC-MVP-01～15 一一对应。订阅新建后在 Dashboard 打开该 Product，核对 monthly / yearly 与美分金额。删除后 Dashboard 里 Product 为停用且仍可搜索。

---

## 9. 部署与发布

### 9.1 本地

沿用 `scripts/start_all.sh` 拉起前后端。另开终端：

```bash
stripe listen --forward-to localhost:8882/snow/stripe/webhook
```

把 CLI 输出的 webhook secret 配到当前 snow 进程的 `STRIPE_WEBHOOK_SECRET`，改密钥后重启 snow。`STRIPE_SECRET_KEY` 使用该沙盒的测试私钥。

建表：

```bash
go run ./scripts/tools/init_mysql_schema.go
```

### 9.2 发布限制

本 RD 的发布物可以跟现有站点一起出现，但运行配置必须是测试密钥。出现 `sk_live_` 时支付功能拒绝工作。切生产不在本设计的发布步骤里。

---

## 10. 监控与报警

本地阶段用现有 Notice 日志，每条结账和 Webhook 打：`request_id`、路径、商品 id、Stripe 对象 id 前后缀、`error_code`。不打密钥、不打卡号、不打完整邮箱。

需要人工看的情况：

- 订阅新建返回 502
- Webhook 签名失败连续出现（secret 配错）
- `checkout.session.completed` 处理返回 500

正式环境和告警通道等 live 切换时再定，本 RD 不新增告警系统。

---

## 11. 任务拆解

| 序号 | 任务 | 人日 | 完成标准 |
|------|------|------|----------|
| 1 | 四张表 + ProductService 校验与 CRUD（不含 Stripe） | 1.5 | 单次商品 AC 对应的服务测试通过 |
| 2 | stripe_pay 订阅创建、改价、停用 | 1.5 | 替身测试覆盖失败回滚 |
| 3 | Checkout Session + pay_order | 1 | 单次与订阅两种 mode 的请求断言 |
| 4 | Webhook 验签与状态机 | 1 | §8.1 事件测试通过 |
| 5 | 路由、配置、拒绝 live 密钥 | 0.5 | `sk_live_` 时 checkout 返回 502 |
| 6 | 主页入口、商品管理、付费墙、结果页 | 3 | 浏览器能完成跳到托管页之前的全部点击 |
| 7 | snow tech sandbox 联调 | 2 | PRD AC-MVP-01～15 打勾 |

合计 9 人日。负责人待定，不在这里排日历。

---

## 12. 参考与链接

| 项 | 位置 |
|----|------|
| PRD | `doc/rd/drama_walker/RD001-product-paywall/requirement.md` |
| 索引 | `doc/rd/drama_walker/RD001-product-paywall/rd-RD001-product-paywall-index.md` |
| 现有响应格式 | `doc/knowledge/base/http-api.md` |
| 登录中间件 | `httpserver/controller/middleware/common.go` `RequireLogin` |
| 路由注册 | `httpserver/router.go` |
| 建表入口 | `scripts/tools/init_mysql_schema.go` |
| 主页 | `front_end/snow_world/src/pages/Profile.tsx` |
| Stripe CLI 操作说明 | `.cursor/skills/stripe-cli/SKILL.md` |
| 渠道账号申请（Stripe / PayPal / Apple / Google） | PRD [附录 C](./requirement.md#13-附录-c支付渠道账号申请方式2026-10-18) |
| Checkout 托管页 | https://docs.stripe.com/payments/checkout |
| 订阅商品与价格 | https://docs.stripe.com/billing/subscriptions/build-subscriptions |

代码落地并得到确认后，再按 knowledge-aware 补 `http-api.md`、`db-schema.md`。本次只写 RD 文档。

---

## 变更记录

| 日期 | 版本 | 修改人 | 变更说明 |
|------|------|--------|---------|
| 2026-09-24 | v0.1 | 待定 | 初稿：商品表、订阅预建 Stripe、Checkout 托管页、沙盒 snow tech sandbox |
| 2026-10-18 | v0.2 | Agent | F08 多渠道：checkout.provider、providers、confirm_mock、paypal/apple/google webhook 占位 |
