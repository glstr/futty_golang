# RD022 A/B 实验平台 — 进度

对照 [requirement.md](./requirement.md) / [tech-design.md](./tech-design.md) 拆成可单独验收的小需求。  
统计日：2026-10-18。完成标记只认仓库里已经落地的代码或已写完的文档，计划写了但没落地的不算完成。

## 总览

| 项 | 数量 |
|----|------|
| 小需求合计 | **32** |
| 已完成 | **32** |
| 未完成 | **0** |
| 完成率 | **100%**（32/32） |

标记：`[x]` 已完成，`[ ]` 未完成。

## 1. 文档（3/3）

- [x] D1 requirement.md（§4.2 + §7）
- [x] D2 tech-design.md（§2 映射 + §11）
- [x] D3 index + progress 骨架

## 2. 实验层 F01（3/3）

- [x] L-F01 历史补齐勾选行

- [x] A1 `ab_layer` DDL + repo CRUD
- [x] A2 layer list/save/delete API
- [x] A3 层下有实验时禁止删除

## 3. 编程实验 F02 / F06 / F10（4/4）

- [x] L-F10 历史补齐勾选行

- [x] L-F06 历史补齐勾选行

- [x] L-F02 历史补齐勾选行

- [x] A4 `ab_experiment` DDL + versions/audience JSON
- [x] A5 experiment list/detail/save API
- [x] A6 status 状态机
- [x] A7 受众键值过滤（F10）

## 4. 白名单 F03（2/2）

- [x] L-F03 历史补齐勾选行

- [x] A8 `ab_whitelist` + save/list/delete API
- [x] A9 分流白名单优先

## 5. 分流与互斥 F04 / F05（4/4）

- [x] L-F05 历史补齐勾选行

- [x] L-F04 历史补齐勾选行

- [x] B1 Assign 哈希实现
- [x] B2 同层互斥单测
- [x] B3 跨层正交单测
- [x] B4 稳态分流单测

## 6. 事件与报告 F07 / F08（3/3）

- [x] L-F08 历史补齐勾选行

- [x] L-F07 历史补齐勾选行

- [x] C1 `ab_event` + track API
- [x] C2 report 聚合 API
- [x] C3 auto_expose

## 7. HTTP 挂载与种子（3/3）

- [x] C4 router 注册 `/snow/ab/*`
- [x] C5 InitSchema + `--only ab`
- [x] C6 seed default/demo_cta

## 8. 前端 F09（4/4）

- [x] L-F09 历史补齐勾选行

- [x] E1 `/ab` 页面：层 / 实验 / 白名单
- [x] E2 试分流 + 报告
- [x] E3 Navbar + App 路由
- [x] E4 报告页显著性提示文案

## 9. 验收（2/2）

- [x] F1 curl/单测覆盖 AC 主路径
- [x] F2 首页与广告页回归无破坏

## 10. 实验 SDK F11（4/4）

- [x] L-F11 历史补齐勾选行

- [x] G1 Go SDK：Assign / GetVariant
- [x] G2 Go SDK：TrackExposure / TrackMetric + httptest 单测
- [x] G3 TS SDK：`src/sdk/abtest`
- [x] G4 管理页试分流改走 TS SDK

## 已完成明细

| 编号 | 完成依据 |
|------|----------|
| D1–D3 | `doc/rd/data-display/RD006-ab-experiment-platform/` |
| A1–A9 | `back_end/repo/abtest/`、`back_end/service/abtest/`、handler |
| B1–B4 | `assign.go` + `assign_test.go` 通过 |
| C1–C6 | router、InitSchema、seed；curl seed/whitelist/assign/report |
| E1–E4 | `pages/ABTest/`、`App.tsx` `/ab`、Navbar「实验」 |
| F1 | `go test ./service/abtest` + curl 主路径 |
| F2 | `GET /snow/ad/account/list` error_code=0；Vite `/ab` 200 |
| G1–G4 | `repo/rpc/abtestsdk/`、`front_end/.../sdk/abtest/`；试分流按钮走 SDK；实机 GetVariant/Track 成功 |

## 建议的下一步

1. 业务侧（推荐/收银台）用 Go/TS SDK 接入具体实验 key。  
2. 后续可补 SDK 重试队列与显著性报告（OUT OF SCOPE）。
