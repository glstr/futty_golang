# 海外支付调研维度

检索日期写在每次报告里。下面的官方入口是 2026-10-18 的起点，回答前必须再打开，不得把本文件里的句子当成最新事实。

## 九个必答维度

1. 平台能力：收款、退款、订阅、发票、税务、通知、客户门户中，官方页明确列出的部分。
2. 基础概念：商品、价格、订单、订阅、优惠各自叫什么，谁创建，谁持有支付方式。
3. 商品和价格怎么定义：一次性与重复收费是否分成两种对象，价格是否按国家或币种拆开。
4. 怎么接入：客户端、服务端、托管页、后台配置、异步通知分别落在哪。
5. 一次性付费接入方式，以及一次性商品有哪些促销。
6. 订阅接入方式，以及订阅有哪些促销。
7. 扣费失败有哪些可配置项：重试次数、间隔、宽限期、账号保留、暂停、暂停后权益是否保留。
8. 支付方式：谁向用户收钱，开发者能否自选卡组织或本地方式。
9. 汇率：谁决定买家看到的币种，价格是预先写死还是下单时换算，换汇由谁承担。

## 报告骨架

```markdown
# <标题>（YYYY-MM-DD）

## 对照
| 维度 | 平台 A | 平台 B |
|------|--------|--------|

## <平台>
### 1. 能力
### 2. 基础概念
### 3. 商品和价格
### 4. 接入
### 5. 一次性付费与促销
### 6. 订阅与促销
### 7. 扣费失败
### 8. 支付方式
### 9. 汇率
来源：

## 本次未检索到
```

## 官方入口（起点，不是结论）

| 平台 | 入口 | 用来核对 |
|------|------|----------|
| 苹果 | https://developer.apple.com/help/app-store-connect/reference/in-app-purchases-and-subscriptions/in-app-purchase-types/ | 四种内购类型 |
| 苹果 | https://developer.apple.com/app-store/subscriptions/ | 订阅组、升级降级、分成 |
| 苹果 | https://developer.apple.com/help/app-store-connect/manage-subscriptions/enable-billing-grace-period-for-auto-renewable-subscriptions/ | 宽限期 3、16、28 天 |
| 苹果 | https://developer.apple.com/documentation/StoreKit/handling-subscriptions-billing | 账单重试最长 60 天 |
| 谷歌 | https://support.google.com/googleplay/android-developer/answer/12154973?hl=en | 订阅、基础方案、优惠 |
| 谷歌 | https://support.google.com/googleplay/android-developer/answer/16430488?hl=en | 一次性商品、购买选项、折扣 |
| 谷歌 | https://developer.android.com/google/play/billing/subscriptions | 宽限期与账号保留 |
| Stripe | https://docs.stripe.com/products-prices/how-products-and-prices-work | Product 与 Price |
| Stripe | https://docs.stripe.com/billing/subscriptions/coupons | 优惠券与促销码 |
| Stripe | https://docs.stripe.com/billing/revenue-recovery/smart-retries | 失败重试 |
| Stripe | https://docs.stripe.com/payments/currencies/localize-prices/adaptive-pricing | 展示币种 |
| PayPal | https://developer.paypal.com/api/orders/v2/ | 一次性订单 |
| PayPal | https://developer.paypal.com/subscriptions/integrate | 订阅方案 |
| PayPal | https://developer.paypal.com/subscriptions/payment-failure-retry | 失败阈值与重试 |
