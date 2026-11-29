# RD014 广告对接平台 - 技术设计文档（Tech Design）

> 对应 PRD：[requirement.md](./requirement.md)
> 状态：`开发中` / v0.2
> 技术负责人：待定

## 1. 技术卡片

| 字段 | 内容 |
|------|------|
| 对应 RD | RD014 |
| 涉及端 | 后端 Go，前端 React |
| 存储 | MySQL `ad_network_account`、`ad_revenue_daily` |
| 外部依赖 | Meta Graph Audience Network 报表、TikTok Pangle 收入接口。标准库 HTTP，无新 Go 依赖 |

## 2. 需求映射

| F 编号 | 功能名 | 后端 | 前端 |
|--------|--------|------|------|
| F01 | 保存媒体账号 | `POST /snow/ad/account/save`，`GET /snow/ad/account/list` | `front_end/snow_world/src/pages/AdPlatform/AdPlatform.tsx` |
| F02 | 删除账号 | `POST /snow/ad/account/delete` | 同上 |
| F03 | 拉取收益 | `POST /snow/ad/revenue/sync`；`repo/rpc/adnetwork` | 账号行「拉取」 |
| F04 | 收益看板 | `GET /snow/ad/revenue/summary` | 指标卡、按媒体、按天、明细 |
| F05 | 示例数据 | `POST /snow/ad/revenue/sample` | 「载入示例」 |

新增媒体：在 `service/adplatform` 的 `networkCatalog` 增加字段说明，并在 `repo/rpc/adnetwork.Client.Fetch` 增加分支。不要在 handler 里写拉取逻辑。

## 3. 数据与接口

账号表存网络、名称、外部 ID 和凭证 JSON。接口返回账号时不带凭证原文，只标是否填齐、是否示例。

收益表按账号、日期、广告位、国家唯一。再次拉取覆盖同一行。金额用「分」的整数，币种单独存。多种币种只提示未换汇，不做加总换算。

Meta：`GET graph.facebook.com/v21.0/{app_id}/adnetworkanalytics`，指标为收益、展示、点击、请求，按国家拆。若只返回 query id，再查一次 results。

TikTok：Pangle `rt/income`，按天签名后 GET。签名是参数按键排序拼接后接 security key，再取 MD5。

分层：handler 只转协议，service 编排，repo 写 SQL，媒体 HTTP 在 `repo/rpc/adnetwork`。

## 4. 风险

凭证目前与作品墙其他开放接口一样，没有单独登录墙。密钥不要写进日志和接口响应。拉取失败只保存媒体返回的错误文案。

一次日期跨度最多 31 天。示例账号禁止走真实拉取。
