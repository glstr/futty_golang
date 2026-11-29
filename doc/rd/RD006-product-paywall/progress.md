# RD006 商品管理与付费墙 — 进度

| 字段 | 内容 |
|------|------|
| 状态 | 进行中 |
| 最近更新 | 2026-10-18 |
| 当前阶段 | M3b 多渠道 mock 已落地；正式 SDK 待接 |

## 已完成

- 商品管理、付费墙、Stripe Checkout 托管页（沙盒）
- PRD / Tech Design v0.2：F08 多渠道、AC-MVP-16～18
- 后端：`checkout.provider`、`GET /snow/pay/providers`、`POST /snow/pay/confirm_mock`、PayPal/Apple/Google webhook 占位（与 Stripe 同 `completeCheckout`）
- snow_world：付费墙渠道选择；结果页对 mock 会话自动 `confirm_mock`
- 单测：`TestMockProviderCheckoutConfirmAndWebhook` 通过

## 进行中

- （无阻塞开发项）

## 下一步

- PayPal / Apple / Google 正式密钥与 SDK（替换 mock）；申请步骤见 PRD 附录 C
- live 切换另开变更
- 知识库 API/模块同步（按需）

## 阻塞

- （无）

## 变更记录

| 日期 | 说明 |
|------|------|
| 2026-10-18 | 初始化进度文档；多渠道需求落在 RD006（非 GlstrWorld） |
| 2026-10-18 | M3b mock 实现完成：路由/服务/前端/单测 |
| 2026-10-18 | PRD v0.3：附录 C 补充四方渠道账号申请方式 |


## 历史补齐：按 F 分组门禁任务

> 以下分组仅用于七段「执行方案」门禁；勾选状态不代表新开业务需求。

## 门禁分组 F01（1/1）

- [x] L-F01 历史交付物已在仓库，门禁分组补齐

## 门禁分组 F02（1/1）

- [x] L-F02 历史交付物已在仓库，门禁分组补齐

## 门禁分组 F03（1/1）

- [x] L-F03 历史交付物已在仓库，门禁分组补齐

## 门禁分组 F04（1/1）

- [x] L-F04 历史交付物已在仓库，门禁分组补齐

## 门禁分组 F05（1/1）

- [x] L-F05 历史交付物已在仓库，门禁分组补齐

## 门禁分组 F06（1/1）

- [x] L-F06 历史交付物已在仓库，门禁分组补齐

## 门禁分组 F07（1/1）

- [x] L-F07 历史交付物已在仓库，门禁分组补齐

## 门禁分组 F08（1/1）

- [x] L-F08 历史交付物已在仓库，门禁分组补齐
