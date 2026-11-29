# RD019 数据收集与展示 - 技术设计

| 字段 | 内容 |
|------|------|
| 对应 RD | RD019 |
| 技术负责人 | 待定 |
| 创建日期 | 2026-10-18 |
| 状态 | 实现中 |
| 一句话 | 作品墙数据页：短剧读可署名经营与大盘包；股票读 Fin-node；商品按选定类型拉取 DummyJSON 与多平台样例包；进程内定时再收集 |

范围以 [requirement.md](./requirement.md) v0.3 为准。

## 2. 需求映射

| PRD F | 功能名称 | 方案 | 落点 |
|-------|----------|------|------|
| F01 | 作品墙入口 | 卡片链到 `/data-collect` | `Profile.tsx`、`App.tsx` |
| F02 | 三类切换 | 页内 `drama` / `stock` / `product` | `pages/DataCollect/DataCollect.tsx` |
| F03 | 手工新增 | `POST /snow/data_collect/record` | `handler/datacollect`、`service/datacollect` |
| F04 | 三类字段 | 短剧分 `app`/`market`；商品带 type/platform/price | `repo/datacollect`、`sql/data_collect.sql` |
| F05 | 列表与合计 | `GET /snow/data_collect/records?category=`，商品可带 `type=` | 同上 |
| F06 | 改删手工 | 仅 `source=manual` | `service/datacollect` |
| F07 | 再次打开仍在 | `data/data_collect/state.json` 存记录、计划、最近运行、商品类型 | `repo/datacollect/store.go` |
| F08 | 立即下载 | `POST /snow/data_collect/run` | `repo/rpc/datacollect` |
| F09 | 整理 | 按 §5.6 映射与业务键更新 | `service/datacollect` |
| F10 | 收集状态 | `data_collect_run` | repo + 页面状态区 |
| F11 | 定期收集 | 进程内每分钟扫到期类，不补跑停机期间错过的点 | `service/datacollect/service.go` `StartScheduler` |
| F12 | 短剧经营与大盘 | 读 `drama_pack.json`，拆成 app/market 行 | `data/data_collect/drama_pack.json`、rpc 适配器 |
| F13 | 指定类型多平台价 | 保存 type；并行拉 DummyJSON category + product_price_pack 过滤 | `product_price_pack.json`、rpc 适配器 |
| F14 | 再次打开仍在（AC-F14） | 与 F07 同一套 `state.json`：刷新后读回记录、商品类型、定期开关、最近运行 | `repo/datacollect/store.go`、`DataCollect.tsx` 首屏拉取 |

## 3. 架构

```
Profile → /data-collect
    → handler/datacollect → service/datacollect → repo/datacollect → data/data_collect/state.json
                                  └→ repo/rpc/datacollect
                                        ├ drama_pack.json
                                        ├ Fin-node HTTPS
                                        ├ DummyJSON category HTTPS
                                        └ product_price_pack.json
```

本版不接 MySQL，进程重启后仍能从 `state.json` 读回。`sql/data_collect.sql` 只作为以后迁表的字段草案。短剧与商品样例包另有只读接口，页面列表本身已带署名。

## 4. 接口

| 方法 | 路径 | 作用 |
|------|------|------|
| GET | `/snow/data_collect/records?category=&type=` | 列表、合计、计划、最近运行；商品建议带 type |
| POST | `/snow/data_collect/record` | 手工新增 |
| PATCH | `/snow/data_collect/record/:id` | 改手工 |
| DELETE | `/snow/data_collect/record/:id` | 删手工 |
| POST | `/snow/data_collect/run` | 立即收集；商品 body 必须带 type |
| PUT | `/snow/data_collect/schedule` | 定期开关与间隔；商品可附带默认 type |
| GET | `/snow/data_collect/open/drama_pack.json` | 短剧公开包 |
| GET | `/snow/data_collect/open/product_price_pack.json` | 商品多平台样例包 |
| GET | `/snow/data_collect/product_types` | 返回固定类型列表 |

## 5. 数据

运行时文件 `data/data_collect/state.json`：

| 字段 | 作用 |
|------|------|
| `records[]` | `category`、`kind`、`source`、`source_key`、`occurred_at`、`payload` |
| `schedules` | 每类：`mode`（off / 1h / 24h）、`product_type`、`next_run_at` |
| `runs` | 每类最近一次：是否成功、新增/更新/丢弃、说明 |

`payload` 按类存放经营、大盘、日线或价格字段。合计在 service 按 payload 计算。缺指标保持空，不计入平均或买卖合计。

`sql/data_collect.sql` 的三张表与上述字段对应，本版不执行。

## 6. 文件

| 路径 | 作用 |
|------|------|
| `data/data_collect/drama_pack.json` | 短剧 App 经营 + 大盘 + sources |
| `data/data_collect/product_price_pack.json` | 多平台样例价 |
| `data/data_collect/state.json` | 运行时记录、计划、最近运行 |
| `sql/data_collect.sql` | 以后迁 MySQL 的表草案，本版不执行 |
| `back_end/repo/rpc/datacollect/` | 四个适配器 |
| `back_end/repo/datacollect/` | 仓储 |
| `back_end/service/datacollect/` | 校验、整理、合计、调度 |
| `back_end/application/httpserver/controller/handler/datacollect/` | HTTP |
| `front_end/snow_world/src/pages/DataCollect/` | 页面 |

## 7. 风险

短剧包是快照，不是实时后台。更新数字时改 JSON，并改包内 `period` 与 `sources`。真实平台比价以后新增适配器，接口与字段保持不变。

## 8. 测试

自测覆盖：短剧 app/market 映射、缺指标不进平均、商品未选 type 拒绝收集、多平台同 type 写入、业务键更新、失败不删旧数据。外网股票与 DummyJSON 用可替换 HTTP。

## 9. 发布

随 snow / snow_world 发布两个数据包。记录写在 `data/data_collect/state.json`，不需要先建表。`StartHttpServer` 里启动每分钟调度。

## 10. 监控

失败原因写入 `state.json` 的 `runs`，页面展示最近一次说明。

## 11. 任务

| 编号 | 任务 | 交付物 |
|------|------|--------|
| T1 | JSON 状态与迁表草案 | `repo/datacollect/store.go`、`sql/data_collect.sql` |
| T2 | 两个公开数据包 | `data/data_collect/*.json` |
| T3 | 下载适配器与整理 | `repo/rpc/datacollect`、`service/datacollect` |
| T4 | HTTP 与定时器 | handler、router、`StartScheduler` |
| T5 | 数据页 | `DataCollect`、Profile 入口 |
| T6 | 自测 | 短剧映射、商品类型、失败不删旧行 |

## 12. 参考

[requirement.md](./requirement.md)

## 变更记录

| 日期 | 说明 |
|------|------|
| 2026-10-18 | 初稿：三类公开 JSON |
| 2026-10-18 | 短剧改为经营/大盘包；商品改为类型 + 多平台适配器 |
| 2026-10-18 | 运行时改为 `state.json`；SQL 仅作迁表草案 |
| 2026-10-18 | §2 补 F14（AC-F14 与 F07 同落点） |
