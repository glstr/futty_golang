# Stripe CLI 命令补充参考

> 由 `stripe-cli` Skill 按需加载。完整参数以 `stripe <cmd> --help` 为准。

## Trigger 常用事件（节选）

```text
checkout.session.completed
checkout.session.expired
checkout.session.async_payment_succeeded
checkout.session.async_payment_failed
payment_intent.succeeded
payment_intent.payment_failed
charge.succeeded
charge.failed
charge.refunded
customer.created
customer.subscription.created
customer.subscription.updated
customer.subscription.deleted
invoice.paid
invoice.payment_failed
invoice.payment_succeeded
```

完整列表：`stripe trigger --help`。

## listen 常用 flags

| Flag | 作用 |
|------|------|
| `--forward-to` | 转发目标，如 `localhost:8882/webhook` |
| `--events` | 逗号分隔事件白名单 |
| `--print-secret` | 只打印 whsec（可先拿 secret 再正式 listen） |
| `--format json` | JSON 事件流 |
| `--all-snapshot` / `--all-thin` | 订阅全量 snapshot / thin 事件 |
| `--events-from` | `@self` / `@accounts` / `all`（Connect） |
| `--connect-headers` | Connect 转发自定义头 |

## 资源命令发现

```bash
stripe resources
stripe --map
stripe --map=compact
stripe payment_intents --help
stripe help payment_intents create
stripe checkout sessions --help
stripe customers --help
stripe subscriptions --help
stripe invoices --help
stripe products --help
stripe prices --help
```

## 嵌套参数示例

```bash
# metadata
--metadata[order_id]=123 --metadata[source]=cli

# automatic_payment_methods
--automatic_payment_methods[enabled]=true

# Checkout line_items
--line_items[0][price]=price_xxx --line_items[0][quantity]=1

# 展开响应字段（若支持）
--expand=customer --expand=payment_intent
```

## 插件（按需）

```bash
stripe plugin install apps
stripe plugin install generate
stripe plugin install projects
stripe plugin install directory
stripe plugin install tools
stripe plugin install pay
```

Agent 生态：`npx skills add --all stripe/ai`（官方 Stripe AI skills，与本项目 `stripe-cli` 互补，不互相替代）。

## 测试卡（Dashboard Testing）

常用：`4242 4242 4242 4242`（成功）、`4000 0000 0000 0002`（decline）。  
完整列表：https://docs.stripe.com/testing#cards

## 配置文件位置

默认：`$HOME/.config/stripe/config.toml`  
可用 `--config` / `--project-name` 隔离多项目。
