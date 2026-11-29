# rd-RD001-product-paywall-index

RD006 商品管理与付费墙。文档按 `doc/template/requirement-template.md` 与 `doc/template/rd-template.md` 编写。

| 文档 | 说明 | 链接 |
|------|------|------|
| 需求文档（requirement.md） | PRD v0.3 | [requirement.md](./requirement.md) |
| 技术设计文档（tech-design.md） | TD v0.2 | [tech-design.md](./tech-design.md) |
| 进度文档（progress.md） | 进行中 | [progress.md](./progress.md) |

## 本 RD 阶段进度

| 阶段 | 完成情况 | 说明 |
|------|---------|------|
| PRD v0.1 | 已完成（2026-09-24） | 主页入口、单次商品、订阅商品、付费墙、Stripe Checkout 托管页、沙盒 snow tech sandbox |
| 技术设计 v0.1 | 已完成（2026-09-24） | 9 个接口、4 张表；订阅新建时创建 Stripe Product 与周期 Price；结账整页跳转 |
| PRD / TD v0.2 | 已完成（2026-10-18） | F08 多渠道 Stripe / PayPal / Apple / Google |
| PRD v0.3 | 已完成（2026-10-18） | 附录 C：Stripe / PayPal / Apple / Google 账号申请方式与官方入口 |
| 登记到 `doc/rd/rd-index.md` | 已登记（2026-09-24） | |
| 开发 | 进行中（2026-10-18） | 商品管理、付费墙、Checkout；多渠道 mock（providers / confirm_mock / 渠道 webhook）已落地 |

## 关联知识库

本轮只写 RD 文档，不改 `doc/knowledge/`。开发完成后若需要同步，再更新：

- `doc/knowledge/base/http-api.md`：API-01～09
- `doc/knowledge/base/db-schema.md`：`product`、`pay_order`、`pay_subscription`、`stripe_event`
- `doc/knowledge/main/architecture-modules.md`：主页入口与 `/pay` 路由

### 四件套补齐链接

| 文档 | 说明 | 链接 |
|------|------|------|
| 测试 Case | 场景 / 步骤 / 预期 / 完成情况 | [test-cases.md](./test-cases.md) |

| 2026-11-14 | 历史补齐四件套链接 |

> 2026-11-14 已按四件套硬约束核对/补齐链接（requirement / tech-design / progress / test-cases）。
