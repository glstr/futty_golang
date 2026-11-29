---
name: "overseas-payment-research"
description: "调研海外支付平台的能力、概念、商品价格、接入、一次性与订阅促销、扣费失败、支付方式和汇率。Invoke when user asks 海外支付、苹果、谷歌商店、Stripe、PayPal、订阅、促销或扣费失败。"
---

# 海外支付平台调研（overseas-payment-research）

按固定维度核对苹果 App Store、Google Play、Stripe、PayPal 及其他海外支付平台的官方说明，并写出可核对的调研。
本 Skill 只做检索和成文。安装 Stripe CLI、收单联调走 stripe-cli。不在本 Skill 里写接入代码，除非用户明确要求实现。
维度定义和官方入口见 [dimensions.md](references/dimensions.md)。入口会过期，回答前必须再打开对应官方页。

---

## 0. 硬约束

- 先读 [dimensions.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/.agent/skills/overseas-payment-research/references/dimensions.md)，再对每个被点名的平台做实时检索。禁止只复述入口表。
- 能力、价格规则、促销、重试次数、币种范围必须能指回官方文档 URL。检索不到的项写「本次未在官方文档检索到」，禁止用常识补齐。
- 商店（苹果、谷歌）和支付服务商（Stripe、PayPal）分开写。商店替开发者收款；服务商把卡和本地支付方式直接接进商家订单。
- 一次性付费和订阅分开写促销、扣费失败。订阅的宽限期不能写成一次性购买也有。
- 费率、抽成、具体国家名单只有官方页写明才录入。未逐国打开的支付方式写成「本次未逐国展开」。
- 用户只要调研时，输出报告后停止。用户指定飞书链接时，用 feishu-cli 写入该文档。用户要求改本仓库支付代码时，先停，改代码另走 knowledge-aware 与 backend-layering。

## 1. 作用与触发时机

| 场景关键词 | 是否必须 Invoke | 备注 |
|-----------|----------------|------|
| 海外支付 / 支付平台调研 / 苹果内购 / Google Play 结算 / Stripe / PayPal | 是 | 按维度成文 |
| 商品价格、订阅、促销、优惠券、扣费失败、宽限期、汇率、支付方式 | 是 | 只展开被问到的维度，其余标未展开 |
| 把调研写入飞书或指定文档 | 是 | 先按本 Skill 检索，再用 feishu-cli 写入 |
| stripe login、listen、trigger、沙盒 Webhook | 否 | 走 stripe-cli |
| 在本仓库实现支付接口 | 否 | 调研结束后停止，除非用户明确要求改代码 |

## 2. 前置检查

- [ ] 读 dimensions.md 的九个维度和报告骨架
- [ ] 确认平台清单。用户没点名时默认苹果、Google Play、Stripe、PayPal
- [ ] 区分问题是「全量调研」还是只问促销、扣费失败、汇率中的一项

## 3. 执行流程

### 3.1 定范围

1. 用户点名平台时只调研这些平台。未点名且说「海外支付平台」时，用默认四家。
2. 用户只问一个维度时，四家都答该维度，其余维度各用一行标「本次未展开」。
3. 用户给了飞书或本地文档链接时，成文后写入该处。空文档用 overwrite。已有正文时先 fetch，再 append 或按用户要求的「重新整理」overwrite。

### 3.2 检索

1. 每个平台至少打开 1 个官方文档页。全量调研时，一次性付费、订阅、扣费失败、汇率各自至少有 1 条官方 URL。
2. 优先 developer.apple.com、developer.android.com、support.google.com/googleplay/android-developer、docs.stripe.com、developer.paypal.com。博客和代销文只作线索。
3. 同一事实在两份官方页冲突时，两句都保留，并写明页面标题和检索日期。
4. 检索失败的格子保留维度名，填「本次检索失败」。

### 3.3 成文

1. 按 dimensions.md 的骨架输出。每个平台九个维度都要有标题。
2. 促销分成「一次性」和「订阅」两节。扣费失败写清哪些参数可配、默认行为、失败后订阅进入什么状态。
3. 文首用不超过 10 行对照四家差异：谁收款、商品模型、一次性促销、订阅促销、扣费失败、汇率。
4. 文末列本次使用的官方 URL。不写未打开的链接。

## 4. 常见失败 → 处理映射

| 现象 | 可能原因 | 处理方式 |
|------|---------|---------|
| 把苹果宽限期写到一次性购买上 | 商店文档把重试放在自动续期订阅 | 一次性购买单独写「当次失败即结束」；宽限期只留在订阅 |
| 把 Stripe 优惠券写成 PayPal 也有同名对象 | 用一家的模型套另一家 | PayPal 只写订单折扣明细和订阅试用周期，除非官方页出现 Coupon 对象 |
| 汇率写成实时锁汇 | 商店是地区标价，服务商才有展示币种换算 | 商店写「按店面或地区选择价格点」；Stripe、PayPal 再写展示币种和账号是否接受该币种 |
| 国家支付方式列表过长且无官方页 | 检索停在总览 | 写「本次未逐国展开」，不列举未打开的本地钱包 |

## 5. 文档位置

- 维度与骨架：[dimensions.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/.agent/skills/overseas-payment-research/references/dimensions.md)
- Skill 索引：[agent-skills-index.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/.agent/skills/agent-skills-index.md)
- Stripe 命令行操作不在本 Skill：[stripe-cli/SKILL.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/.agent/skills/stripe-cli/SKILL.md)

## 6. 最小示例

- 输入：「调研 Stripe 的订阅促销和扣费失败」
- 行为：读 dimensions.md 的第 6、7 维 → 打开 docs.stripe.com 的优惠券与 Smart Retries → 只展开这两维，其余标未展开 → 每条规则附 URL 和检索日期
