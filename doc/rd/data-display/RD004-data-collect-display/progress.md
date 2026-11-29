# RD019 数据收集与展示 — 进度

对照 [requirement.md](./requirement.md) v0.3 / [tech-design.md](./tech-design.md)。  
统计日：2026-10-18。完成标记只认仓库里已经落地的代码或已写完的文档。

## 总览

| 项 | 数量 |
|----|------|
| 小需求合计 | **28** |
| 已完成 | **28** |
| 未完成 | **0** |
| 完成率 | **100%**（28/28） |

标记：`[x]` 已完成，`[ ]` 未完成。

## 1. 文档与交付门禁（3/3）

- [x] D1 requirement.md / tech-design.md / index / workflow.env
- [x] D2 tech-design §2 覆盖 F01～F14
- [x] D3 五阶段交付门禁通过（`./scripts/delivery_workflow.sh next`）

## 2. 作品墙入口与页面壳 F01 / F02（3/3）

- [x] L-F02 历史补齐勾选行

- [x] L-F01 历史补齐勾选行

- [x] A1 Profile「数据收集」入口 → `/data-collect`
- [x] A2 App 路由挂载 `DataCollect`
- [x] A3 页内短剧 / 股票 / 商品切换，表单与列表不串类

## 3. 手工 CRUD 与字段 F03 / F04 / F06（4/4）

- [x] L-F06 历史补齐勾选行

- [x] L-F04 历史补齐勾选行

- [x] L-F03 历史补齐勾选行

- [x] B1 `POST /snow/data_collect/record` 手工新增与校验
- [x] B2 三类 payload 字段（短剧 app/market、股票、商品）
- [x] B3 `PATCH` / `DELETE` 仅 `source=manual`
- [x] B4 前端手工表单、修改与删除

## 4. 列表合计与持久化 F05 / F07 / F14（3/3）

- [x] L-F14 历史补齐勾选行

- [x] L-F07 历史补齐勾选行

- [x] L-F05 历史补齐勾选行

- [x] C1 `GET /snow/data_collect/records` 列表 + 合计
- [x] C2 `data/data_collect/state.json` 存记录、计划、最近运行、商品类型
- [x] C3 刷新后记录、类型、定期开关、最近状态仍在（AC-F14）

## 5. 下载整理与状态 F08 / F09 / F10（4/4）

- [x] L-F10 历史补齐勾选行

- [x] L-F09 历史补齐勾选行

- [x] L-F08 历史补齐勾选行

- [x] E1 `POST /snow/data_collect/run` 立即收集
- [x] E2 四适配器：drama_pack / Fin-node / DummyJSON / product_price_pack
- [x] E3 业务键更新、非法行丢弃
- [x] E4 最近一次运行状态写入并展示；失败不删旧记录

## 6. 定期收集 F11（2/2）

- [x] L-F11 历史补齐勾选行

- [x] F1 `PUT /snow/data_collect/schedule`（off / 1h / 24h）
- [x] F2 `StartScheduler` 每分钟扫到期类，不补跑停机错过

## 7. 短剧经营与大盘 F12（3/3）

- [x] L-F12 历史补齐勾选行

- [x] G1 `data/data_collect/drama_pack.json` + 公开包接口
- [x] G2 整理为 app / market 行；缺指标显示来源未提供
- [x] G3 页面署名与 sources 链接

## 8. 商品类型多平台价 F13（3/3）

- [x] L-F13 历史补齐勾选行

- [x] H1 固定类型列表；未选类型不可收集
- [x] H2 DummyJSON + 样例包按 type 写入多平台价
- [x] H3 换类型后列表与合计只看当前类型

## 9. 自测与上线就绪 T6（3/3）

- [x] I1 `go test ./service/datacollect/`（短剧映射、商品类型、失败不删旧、定期 tick）
- [x] I2 `sql/data_collect.sql` 迁表草案已落盘（本版不执行）
- [x] I3 release 检查：数据包、路由、入口、delivery-workflow 校验

## 已完成明细

| 编号 | 完成依据 |
|------|----------|
| D1–D3 | `doc/rd/data-display/RD004-data-collect-display/` 文档与 workflow.env；门禁五阶段通过 |
| A1–A3 | `Profile.tsx`、`App.tsx`、`pages/DataCollect/` |
| B1–B4 | `handler/datacollect`、`service/datacollect`、前端表单 |
| C1–C3 | `store.go`、`state.json`、页面首屏拉取 |
| E1–E4 | `repo/rpc/datacollect`、`service.Run` / `collect` |
| F1–F2 | `SetSchedule`、`StartScheduler`（`server.go`） |
| G1–G3 | `drama_pack.json`、OpenDrama、页面 sources |
| H1–H3 | 前端类型下拉、`pullProduct`、Page 按 type 过滤 |
| I1–I3 | `service_test.go`、`sql/data_collect.sql`、workflow.env release |

## 建议的下一步

本版代码与门禁已齐。若要正式上线，可按 PRD §7.1 在浏览器里点一遍验收项并勾 AC 通过标记；需要迁 MySQL 时再执行 `sql/data_collect.sql`。
