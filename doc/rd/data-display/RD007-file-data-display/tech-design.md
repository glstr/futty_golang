# RD023 文件数据展示台 - 技术设计

> 对应 PRD：[requirement.md](./requirement.md)  
> 状态：`草稿`

---

## 1. 技术卡片

| 字段 | 内容 |
|------|------|
| 对应 RD | RD023 |
| 一句话方案 | multipart 上传 → Go 解析器（json/csv/xlsx）→ MySQL 元数据 + `data/data-display/{id}.json` 行存储 → 查询时内存过滤分页；前端 `/data-display` |
| 技术栈 | Go Gin、excelize、encoding/csv/json；React |
| 日期 | 2026-10-18 / v0.1 |

---

## 2. 需求映射

| F | 章节 | 落点 |
|---|------|------|
| F01 | §4.1 §5 | `service/datadisplay/parse_*.go` + `POST /snow/dd/upload` |
| F02 | §5 | 解析错误 → PayParam |
| F03 | §4.1 | upload 响应 `columns` `sample_rows` |
| F04–F05 | §4.2 | `GET /snow/dd/rows` |
| F06 | §4.2 | `GET /snow/dd/overview` |
| F07 | §4.1 | list / delete |
| F08 | §4.3 | `GET /snow/dd/export` |
| F09 | §6 | `pages/DataDisplay/` |
| F10 | §4.4 | `GET /snow/dd/chart` |

---

## 3. 架构

```text
浏览器 /data-display
   │ multipart / JSON API
   ▼
handler/datadisplay → service/datadisplay → repo/datadisplay (MySQL meta)
                              │
                              └─ data/data-display/{id}.json  (行数组)
```

---

## 4. 接口

前缀 `/snow/dd`，open 组。

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/snow/dd/upload` | multipart: `file` 必填；`name` 可选 |
| POST | `/snow/dd/seed` | 幂等样例数据集 |
| GET | `/snow/dd/list` | 数据集列表 |
| GET | `/snow/dd/detail?id=` | 元数据 + columns |
| GET | `/snow/dd/overview?id=` | 概览 |
| GET | `/snow/dd/rows?id=&page=&page_size=&q=&sort=&order=&filter_col=&filter_q=` | 分页行 |
| GET | `/snow/dd/export?id=&format=csv\|json` | 附件下载 |
| GET | `/snow/dd/chart?id=&x=&y=&type=bar\|line` | 聚合序列（同 x 求和 y） |
| POST | `/snow/dd/delete` | `{ id }` 软删并删文件 |

上传成功响应含：`id, name, format, row_count, col_count, columns, sample_rows`。

---

## 5. 数据模型

### 5.1 `dd_dataset`

| 列 | 说明 |
|----|------|
| id | BIGINT AI |
| name | VARCHAR(120) |
| source_format | json/csv/tsv/txt/xlsx |
| file_name | 原始文件名 |
| row_count / col_count | |
| columns_json | `[{key,label,type}]` type: string/number/bool/date |
| data_path | 相对 data 根的路径 |
| status / deleted_at / created_at / updated_at | 惯例 |

### 5.2 行文件

`data/data-display/{id}.json`：

```json
{ "rows": [ { "colA": "1", "colB": 2 }, ... ] }
```

值统一为 JSON 原生类型；展示层字符串化。

---

## 6. 模块落点

| 模块 | 路径 |
|------|------|
| repo | `back_end/repo/datadisplay/` |
| service | `back_end/service/datadisplay/` |
| handler | `.../handler/datadisplay/` |
| 前端 | `front_end/snow_world/src/pages/DataDisplay/` |
| 依赖 | `github.com/xuri/excelize/v2` |

---

## 7. 关键细节

- 解析统一产出 `[]string` 列名 + `[]map[string]any` 行。  
- 列 key：保留表头 trim；空表头用 `col_{i}`；重名加 `_2`。  
- 类型推断：整列可 parse float → number；true/false → bool；其余 string（日期不强制 parse）。  
- 查询：读文件 → filter → sort → slice；进程内按 id 缓存解析结果（改删清缓存）。  
- Excel：只读第一个有数据的 sheet。

---

## 8. 测试

- 单测：JSON/CSV/TSV 解析；坏 JSON；排序筛选。  
- 接口：upload → rows → export → delete。  
- UI：手测上传样例。

---

## 9–10. 部署与监控

随 snow 启 InitSchema；无独立报警。

---

## 11. 任务拆解

| 任务 | progress |
|------|----------|
| T1 DDL+repo | A* |
| T2 解析器+单测 | B* |
| T3 HTTP | C* |
| T4 前端 | E* |
| T5 自测勾选 | F* |

---

## 12. 参考

- PRD §11 市面能力对照  
- excelize 文档  

---

## 变更记录

| 日期 | 版本 | 说明 |
|------|------|------|
| 2026-10-18 | v0.1 | 初始 |
