---
name: "stripe-cli"
description: "安装、登录、沙箱、Webhook 转发与 Stripe API 资源操作（payment_intents/checkout/customers 等）。Invoke when user asks for Stripe CLI, stripe login/listen/trigger/sandbox, 本地联调支付 Webhook, 或用命令行测 Stripe API。"
---

# Stripe CLI（stripe）Skill

官方 Stripe 命令行工具：登录账号、起沙箱、转发 Webhook、触发测试事件、对 Customers / PaymentIntents / Checkout Sessions 等资源发 API 请求。Agent 用本 Skill **真正执行** `stripe` 命令，而不是只给文档链接。

> 官方文档：https://docs.stripe.com/stripe-cli ｜ LLM 指引：https://docs.stripe.com/llms.txt  
> 本机已装版本可用 `stripe version` 确认（写作时基线：1.51.x）。

## 1. 作用与触发时机

| 场景 | 是否必须 Invoke |
|------|----------------|
| 安装 / 登录 / 登出 Stripe CLI | 是 |
| `stripe sandbox create` / 切换沙箱 | 是 |
| 本地联调：`stripe listen --forward-to` | 是 |
| `stripe trigger checkout.session.completed` 等测事件 | 是 |
| 用 CLI 创建/查询 Customer、PaymentIntent、Checkout Session | 是 |
| 只问 Stripe 产品概念、选型对比（无 CLI 操作） | 否 → 读知识库 / 飞书调研文即可 |
| 在业务代码里接 Checkout / PaymentIntent | 否 → 写代码；需要联调 Webhook 时再 Invoke 本 Skill |

**与其他 Skill 边界**：

- `local-deployer`：起本项目前后端；本 Skill 只负责把 Stripe 事件转到本地 webhook URL。
- `feishu-cli`：写飞书文档；支付概念调研可写飞书，CLI 操作仍走本 Skill。
- `knowledge-aware`：若落地支付模块改代码，读/同步 doc 时走 knowledge-aware。

## 2. 前置检查（执行前必须做）

- [ ] `which stripe && stripe version` —— 未安装则先走 §3.1
- [ ] `stripe whoami` —— 未登录则走 §3.2（或用 `STRIPE_API_KEY` / `--api-key`）
- [ ] 确认目标是 **test/sandbox** 还是 **live**；默认只用测试环境，**禁止**在未明确授权时对 live 密钥写操作
- [ ] 转发 Webhook 前确认本地服务已监听对应路径（如 `http://127.0.0.1:8882/.../webhook`）

## 3. 执行流程

### 3.1 安装

**优先顺序（macOS）**：

```bash
# 方式 A：Homebrew（推荐）
brew install stripe/stripe-cli/stripe

# 方式 B：npm 全局（与 @stripe/cli 同源）
npm i -g @stripe/cli

# 验证
stripe version
```

若 `command not found`：检查 PATH，或重新开终端。

### 3.2 登录与鉴权

**If** 交互式终端有浏览器 → `stripe login`（打开 Dashboard 配对）。  
**Else if** Agent/无浏览器 → 两步非交互登录：

```bash
# 1) 拿到 browser_url + next_step
stripe login --non-interactive

# 2) 把 verification URL 交给用户扫码/打开；用户确认后执行 JSON 里的 next_step
#    或：stripe login --complete <poll-url>
```

**If** 已有密钥 → 不必 login：

```bash
export STRIPE_API_KEY=sk_test_xxx   # 优先于登录态
# 或单次：stripe customers list --api-key sk_test_xxx
```

**If** 多项目 → `stripe login --project-name <name>`；切换：`stripe switch` / `stripe whoami`。

登出：`stripe logout`。

### 3.3 沙箱（无账号也能测）

官方 Agent 指引：无账号时优先沙箱，无需注册。

```bash
stripe sandbox create                 # 临时可 claim 沙箱，密钥写入当前 CLI profile
stripe sandbox create --from-git      # 用 git user.email
stripe sandbox create --email you@example.com --non-interactive
stripe sandbox claim                  # 浏览器认领沙箱
```

约定：

- 新集成用**独立 general sandbox**，与 live、旧 test mode 隔离。
- 本地开发与 CI 用不同 sandbox，避免测试数据互踩。
- 跨跑复用同一 sandbox，不要每次新建。

### 3.4 Webhook 本地联调（最高频）

```bash
# 打印签名密钥（给后端 STRIPE_WEBHOOK_SECRET）
stripe listen --print-secret

# 转发到本地（按项目实际路径改）
stripe listen --forward-to localhost:8882/snow/stripe/webhook

# 只关心关键事件
stripe listen \
  --events checkout.session.completed,payment_intent.succeeded,invoice.paid \
  --forward-to localhost:8882/snow/stripe/webhook

# 机器可读
stripe listen --format json --forward-to localhost:8882/snow/stripe/webhook
```

Connect：`--events-from @self|@accounts|all`；需要时可加 `--connect-headers`。

签名校验：后端必须用 `listen` 打印的 `whsec_...` 验 `Stripe-Signature`，**不要**用 Dashboard 生产 endpoint 的 secret 测本地。

### 3.5 触发测试事件

先保证 `stripe listen` 已在跑，再：

```bash
stripe trigger checkout.session.completed
stripe trigger payment_intent.succeeded
stripe trigger customer.subscription.created
stripe trigger invoice.payment_failed
```

查看支持列表：`stripe trigger --help`。`trigger` 会连带创建副作用对象（Customer 等）。

### 3.6 资源 API（CRUD）

发现资源：`stripe resources` / `stripe --map`。  
某资源操作：`stripe <resource> --help`；完整参数：`stripe help <resource> <operation>`。

**嵌套字段必须用方括号，禁止点号：**

```bash
# ✅
stripe payment_intents create --amount=1099 --currency=usd --metadata[order_id]=6735

# ❌ 不要用 --metadata.order_id=
```

常用示例：

```bash
# Customer
stripe customers create --email="buyer@example.com" --name="Test Buyer"
stripe customers list --limit=5
stripe customers retrieve cus_xxx

# PaymentIntent（底层；多数产品集成优先 Checkout Session）
stripe payment_intents create --amount=1999 --currency=usd --automatic_payment_methods[enabled]=true
stripe payment_intents retrieve pi_xxx

# Checkout Session（推荐收款会话）
stripe checkout sessions create \
  --mode=payment \
  --success-url="https://example.com/success" \
  --cancel-url="https://example.com/cancel" \
  --line_items[0][price]=price_xxx \
  --line_items[0][quantity]=1

# 通用 HTTP
stripe get /v1/balance
stripe post /v1/customers -d email=a@b.com
```

JSON 输出便于管道：多数命令加 `--format json`（以该子命令 `--help` 为准）或配合 `jq`。

### 3.7 日志与文档

```bash
stripe logs tail                  # 实时 API 请求日志
stripe docs                       # 终端浏览文档
stripe open dashboard             # 打开 Dashboard（子命令以 --help 为准）
stripe fixtures <file.json>       # 用 fixtures 灌测试数据
```

### 3.8 推荐联调闭环（Agent 按序执行）

1. `stripe whoami`（或 `sandbox create`）确认测试身份。  
2. 确认本地 webhook 路由已实现且进程在跑。  
3. 新开终端：`stripe listen --print-secret` → 把 `whsec_` 配进本地环境 → `stripe listen --forward-to <url>`。  
4. `stripe trigger <event>` 或走前端真实 Checkout 测一笔 test 卡。  
5. 核对：listen 输出、本地日志、Dashboard → Developers → Events。  
6. 向用户汇报：事件名、对象 id（`cs_`/`pi_`/`cus_`）、本地处理结果。

## 4. 常见失败 → 处理映射

| 现象 / 错误 | 可能原因 | 处理 |
|-------------|----------|------|
| `stripe: command not found` | 未安装或 PATH | `brew install stripe/stripe-cli/stripe` 或 `npm i -g @stripe/cli` |
| 401 / Invalid authentication | 未 login 或密钥错 | `stripe login` 或检查 `STRIPE_API_KEY` 是否 `sk_test_` |
| Webhook 签名校验失败 | secret 不匹配 | 用**当前** `listen --print-secret` 的 whsec；重启 listen 后密钥会变则需更新配置 |
| listen 无事件 | 连错账号/未 trigger/过滤过严 | `whoami`；去掉 `--events` 试；确认 trigger 与 listen 同一 profile |
| live 误操作风险 | 用了 `sk_live_` | 立刻停写；切回 test；`stripe switch` / 换 `STRIPE_API_KEY` |
| 嵌套参数无效 | 用了点号 | 改为 `--parent[child]=value` |
| sandbox create 失败 | 网络/挑战失败 | 加 `--email`；或回退 `stripe login` |
| 端口连不上 | 本地服务未起 / 路径错 | 先起业务服务；curl 探活 webhook 路径 |

## 5. 安全红线（强制）

1. **默认 test**：未获用户明确说「生产/live」前，禁止使用 `sk_live_` 做 create/update/delete。  
2. **不落盘密钥**：不要把完整 API key / whsec 写进 git、知识库、飞书公开页；日志里打码（`sk_test_…xxxx`）。  
3. **client_secret 不下发到不可信处**；CLI 打印的 secret 仅用于当前联调。  
4. Webhook **必须验签**；联调 secret ≠ 生产 endpoint secret。

## 6. 对应代码 / 文档位置

- Skill 索引：[agent-skills-index.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/.agent/skills/agent-skills-index.md)
- 命令速查补充：[references/commands.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/.agent/skills/stripe-cli/references/commands.md)
- Stripe 入门概念（飞书调研）：https://m17ztitv4v8.feishu.cn/wiki/Dlsjw78M9iM4vxkOxiOch1q8nab
- 官方 CLI：https://docs.stripe.com/stripe-cli
- 测试卡与场景：https://docs.stripe.com/testing

## 7. 命令速查（高频）

```bash
stripe version
stripe whoami
stripe login | stripe logout | stripe switch
stripe sandbox create [--from-git|--email x]
stripe listen --forward-to localhost:PORT/path [--events a,b] [--print-secret]
stripe trigger checkout.session.completed
stripe customers create --email=a@b.com
stripe payment_intents create --amount=1099 --currency=usd
stripe checkout sessions create --mode=payment ...
stripe resources | stripe --map
stripe logs tail
```

更全的 trigger 事件列表与 Connect/插件说明见 [references/commands.md](references/commands.md)。
