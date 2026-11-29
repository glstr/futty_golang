# RD021 代码分包分层依赖 — 进度

对照 [requirement.md](./requirement.md) v0.1 与 [tech-design.md](./tech-design.md) v0.2 拆成可单独验收的小需求。  
统计日：2026-10-18。完成标记只认仓库里已经落地的代码或已写完的文档，计划写了但没落地的不算完成。

## 总览

| 项 | 数量 |
|----|------|
| 小需求合计 | **20** |
| 已完成 | **20** |
| 未完成 | **0** |
| 完成率 | **100%**（20/20） |

标记：`[x]` 已完成，`[ ]` 未完成。

## 1. 文档（3/3）

- [x] D1 创建 requirement.md、tech-design.md、progress.md、index
- [x] D2 按 RD005 写 requirement.md：§4.2 为 F01～F05，§7 每条 F 至少一条 AC
- [x] D3 PRD 评审通过后，把每个 F 写入 tech-design.md §2 的具体章节和文件落点

## 2. 入口与语言、工程切换 F01（3/3）

- [x] L-F01 历史补齐勾选行

- [x] A1 AC-01 从个人页进入 `/code-layers`，默认展示 Golang
- [x] A2 AC-02 在 Golang 与 TypeScript 之间切换，切回后不残留上一工程的包
- [x] A3 AC-03 snow_world 与 gldrama 分开看

## 3. 分层归属 F02（3/3）

- [x] L-F02 历史补齐勾选行

- [x] B1 AC-04 Go 包按 PRD §5.2 归层
- [x] B2 AC-05 TypeScript 包按 PRD §5.3 归层，页面私有组件不进共享组件层
- [x] B3 AC-06 对不上规则的包出现在未归层

## 4. 依赖展示 F03（4/4）

- [x] L-F03 历史补齐勾选行

- [x] C1 AC-07 handler/identity → service/identity 为允许，且能看到源文件
- [x] C2 AC-08 页面内部引用不成边；页面对 config、utils 的边为允许
- [x] C3 AC-09 gin、react 不出现在分层节点里
- [x] C4 AC-10 重新扫描有进行中状态，失败时不白屏

## 5. 违规、同层与循环 F04（4/4）

- [x] L-F04 历史补齐勾选行

- [x] D4 AC-11 utils 依赖 gin 标为违规，且能被「只看违规」筛出
- [x] D5 AC-12 service/identity → service/svcerr 为同层，不是违规
- [x] D6 AC-13 循环筛选在无环时为空状态，有环时边带「循环」
- [x] D7 AC-14 层汇总能看到层到层的边数

## 6. 单包详情 F05（2/2）

- [x] L-F05 历史补齐勾选行

- [x] E1 AC-15 打开 service/identity 能看到被谁依赖、依赖谁
- [x] E2 AC-16 单个无法解析的文件进入失败列表，其他包仍在

## 7. 回归（1/1）

- [x] R1 §7.3：个人页既有入口仍可打开，扫描不改写源文件

## 已完成明细

| 编号 | 完成依据 |
|------|----------|
| D1 | `doc/rd/data-display/RD005-code-layer-deps/` 四份文档已存在 |
| D2 | requirement.md v0.1 已写 §4.2 功能列表与 §7 验收标准 |
| D3 | tech-design.md v0.2：§2 落点、§4 接口、§6 文件表已写全 |
| A1 | `Profile.tsx` 入口 + `App.tsx` 路由 `/code-layers`；页默认 `lang=go` |
| A2 | `CodeLayer.tsx` 语言/工程切换；切回 Go 时隐藏工程段并重新请求 |
| A3 | `GET /snow/code_layer/scan?lang=ts&project=`；`TestScanWorkspace` 断言两工程分开 |
| B1 | `golang.go` 归层；`TestScanWorkspace` 覆盖 AC-04 样例包 |
| B2 | `typescript.go` 归层；断言 `入口`、Timeline、Navbar、config、utils 拆分 |
| B3 | `graph.go` 在存在未归层节点时输出「未归层」栏；相关边 `violation` |
| C1 | 工作区扫描断言 handler→service 为 `allow` 且含 `baby.go` |
| C2 | snow_world 扫描断言无自环边，Timeline→config / utils/baby-growth 为允许 |
| C3 | 扫描结果无 `gin`/`react` 节点；Navbar 外部依赖含 react 且不标违规 |
| C4 | 前端「重新扫描」按钮与 `loading` / `error` 状态 |
| D4 | utils 外部 gin `violation=true`；前端「只看违规」含外部违规行 |
| D5 | `service/identity` → `service/svcerr` 为 `same` |
| D6 | 前端 cycle 筛选空状态文案；`TestCycleFlag` 覆盖有环时 `cycle=true` |
| D7 | 响应 `summaries`；handler→service 计数 ≥ 1 |
| E1 | 边表可反查；handler→identity 与 identity→svcerr 均存在 |
| E2 | `TestBrokenGoFileDoesNotHideOtherPackage` |
| R1 | 个人页仍保留宝宝手账 / Skill / 公式墙等入口；扫描只读工作区 |

## 建议的下一步

交付门禁五阶段已通过。可在本机打开个人页 →「代码分层」做一次页面手测（AC-01/02/10/13），确认后端已启动且前端能打到 `/snow/code_layer/scan`。
