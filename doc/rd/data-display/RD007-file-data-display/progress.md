# RD023 文件数据展示台 — 进度

对照 requirement.md / tech-design.md。统计日：2026-10-18。

## 总览

| 项 | 数量 |
|----|------|
| 小需求合计 | **24** |
| 已完成 | **24** |
| 未完成 | **0** |
| 完成率 | **100%**（24/24） |

## 1. 文档（3/3）

- [x] D1 requirement.md
- [x] D2 tech-design.md
- [x] D3 index + progress

## 2. 存储与 repo F07（3/3）

- [x] A1 `dd_dataset` DDL
- [x] A2 repo CRUD + 软删
- [x] A3 InitSchema / `--only dd`

## 3. 解析 F01–F03（5/5）

- [x] B1 JSON 解析
- [x] B2 CSV/TXT/TSV 解析
- [x] B3 Excel 解析
- [x] B4 限额与错误文案
- [x] B5 解析单测

## 4. 查询导出图表 F04–F06 F08 F10（5/5）

- [x] C1 rows 分页搜索筛选排序
- [x] C2 overview
- [x] C3 export csv/json
- [x] C4 chart 聚合
- [x] C5 seed 样例

## 5. HTTP F01–F10（3/3）

- [x] C6 handler + router `/snow/dd/*`
- [x] C7 upload multipart
- [x] C8 delete

## 6. 前端 F09（4/4）

- [x] E1 上传与列表
- [x] E2 表格浏览
- [x] E3 导出与概览/图
- [x] E4 Navbar + App 路由

## 7. 验收（1/1）

- [x] F1 curl + 回归

## 已完成明细

| 编号 | 完成依据 |
|------|----------|
| D1–D3 | `doc/rd/data-display/RD007-file-data-display/` |
| A1–A3 | `repo/datadisplay`、InitSchema、`--only dd` |
| B1–B5 | `parse.go` + `parse_test.go`；curl csv/tsv/xlsx/坏 JSON |
| C1–C8 | `/snow/dd/*`；seed/rows/overview/chart/export |
| E1–E4 | `pages/DataDisplay/`、`/data-display`、Navbar「数据台」 |
| F1 | 广告接口 error_code=0；前端路由 200 |

## 建议的下一步

1. 确认是否登记 `doc/rd/rd-index.md`（含 RD022/RD023）。  
2. 需要时再加更大文件流式解析或登录鉴权。


## 历史补齐：按 F 分组门禁任务

> 以下分组仅用于七段「执行方案」门禁；勾选状态不代表新开业务需求。

## 门禁分组 F02（1/1）

- [x] L-F02 历史交付物已在仓库，门禁分组补齐

## 门禁分组 F05（1/1）

- [x] L-F05 历史交付物已在仓库，门禁分组补齐
