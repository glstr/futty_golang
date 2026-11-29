# RD021 代码分包分层依赖 - 技术设计文档（Tech Design）

> 文档类型：**技术设计文档 (Tech Design)** —— 本文件回答「怎么做、用什么做、有哪些技术风险、如何部署上线」。  
> 前置阅读：[requirement.md](./requirement.md)。范围不得超过 PRD §2.3。  
> 关键词：**Golang · TypeScript · 分包 · 分层 · 依赖**  
> 状态标签：`草稿`

归层、允许、同层、违规、循环以 PRD §5 为准。本文件只写怎么扫、怎么返回、落在哪些文件。

---

## 1. 技术卡片（TL;DR）

| 字段 | 内容 |
|------|------|
| 对应 RD | RD021（PRD 同目录 `requirement.md`） |
| 设计文档名称 | 代码分包分层依赖 技术设计 |
| 技术负责人 | 待定 |
| 创建日期 | 2026-10-18 |
| 版本号 | v0.3 |
| 当前状态 | `已实现` |
| **涉及端** | ☑️ 后端 Go / ☑️ 前端 React+TS / ☐ 小程序 / ☐ App / ☐ 纯脚本 |
| **涉及存储** | 不新增表，不把扫描结果落库。每次请求读当前工作区文件 |
| **新增外部依赖** | 无。Go 用标准库 `go/parser`；TypeScript 用自写导入提取，不新增 npm 包 |
| **预估工期** | 后端 1 人日 + 前端 0.5 人日 + 自测 0.5 人日 |
| 相关 PR / MR 链接 | 开发完再补 |

---

## 2. 需求映射（WHAT → HOW 对照表）

| PRD F 编号 | 功能名称 | 对应技术方案章节 | 前后端落点（精确到文件） |
|-----------|---------|----------------|--------------------------|
| F01 | 入口与语言、工程切换 | §4 查询参数 `lang` / `project`；§6.2 路由与个人页入口 | 前端：`front_end/snow_world/src/pages/Profile.tsx`、`App.tsx`、`pages/CodeLayer/CodeLayer.tsx`；后端：`GET /snow/code_layer/scan` |
| F02 | 分层归属 | §7.1 归层函数与 §4 的 `layers` | 后端：`back_end/service/codelayer/golang.go`、`typescript.go`；前端：同页分层分栏 |
| F03 | 依赖展示 | §4 的 `edges`、`summaries`；重新扫描即再请求一次 | 后端：`back_end/service/codelayer/graph.go`；前端：依赖表、层汇总、重新扫描按钮 |
| F04 | 违规、同层与循环 | §7.2 关系判定与强连通分量 | 后端：`graph.go` 的 `relation`、`cycle`；前端：筛选按钮 |
| F05 | 单包详情 | §4 节点上的 `externals`，边上的 `files`；失败在 `failures` | 后端：扫描时按文件收集；前端：点包后的详情区 |

---

## 3. 整体架构

浏览器打开 `/code-layers`，向本机 snow 要一次扫描结果。服务只读仓库里的 `back_end/` 或某个前端 `src/`，在内存里归层、合边、找环，返回 JSON。不写文件，不进 MySQL。

### 3.1 系统分层图

```
作品墙个人页 → /code-layers
        │  GET /snow/code_layer/scan?lang=&project=
        ▼
handler/codelayer     只转查询参数和 JSON
        ▼
service/codelayer     读文件、归层、合边、标违规和环
        ▼
工作区文件            back_end/**/*.go（不含 _test.go）
                      front_end/snow_world/src 或 content_hub/src 的 .ts/.tsx
```

依赖方向按现有分包：handler 调 service，service 读文件时用 `utils.FindProjectRoot`。不新建 repo，不让 handler 读盘。

### 3.2 技术选型说明

| 选择 | 理由 |
|------|------|
| 一次 GET 返回整图 | 筛选和点包都在浏览器完成，重新扫描就是再请求。本仓库 Go 与单个前端的体量可以一次返回 |
| `go/parser` 且 `ImportsOnly` | 语法错误的文件进 `failures`，不把半截 import 算进边 |
| TypeScript 先去注释再提取 import / export from | 不引入解析器依赖。样式和图片的 import 丢掉 |
| 不落库 | PRD 要求结果对应当前工作区，历史快照不在范围内 |

---

## 4. 接口设计（HTTP API）

### 4.1 接口总表

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/snow/code_layer/scan` | 扫描一种语言。挂在现有 `/snow` 的 OptionalLogin 组，与 Skill 列表一样不强制登录 |

查询参数：

| 参数 | 取值 | 缺省 |
|------|------|------|
| `lang` | `go` 或 `ts` | `go` |
| `project` | `lang=ts` 时 `snow_world` 或 `content_hub`；`lang=go` 时忽略 | `snow_world` |

非法 `lang` 或 `project` 返回 `error_code=400`。找不到目录时不报 500，返回空的 `layers` / `edges`。

响应与现有接口一样包在 `error_code`、`error_msg`、`request_id` 外，并带上下列字段。切片为空时是 `[]`，不是 `null`。

| 字段 | 含义 |
|------|------|
| `lang` / `project` | 实际扫描的语言和工程 |
| `layers[]` | 按 PRD 从上到下。`id` 与 `title` 用中文层名（actions、application、handler、service、repo 保持英文层名）。`nodes[]`：`id`、`name`、`layer`、`out_count`、`in_count`、`violation_count`、`externals[]` |
| `edges[]` | 内部依赖，同一对包一条。`from`、`to`、`relation`（`allow` / `same` / `violation`）、`cycle`、`file_count`、`files[]`（相对仓库根的路径） |
| `summaries[]` | `from_layer`、`to_layer`、`count`，只数内部边 |
| `failures[]` | `path`、`reason`。单个文件失败不影响其他包 |

`externals[]`：`import`、`kind`（Go 的 `std` / `third`；TypeScript 裸导入记为 `third`）、`violation`。只有 Go 里 PRD §5.2 禁止的 gin 把 `violation` 设为 true。

`out_count` / `in_count` 只数内部边。`violation_count` = 作为源的违规内部边 + 违规外部依赖条数。

### 4.2 不新增的接口

点包、筛选、搜索都不另开接口。重新扫描调用同一个 GET。

---

## 5. 数据模型设计

无新表，无 SQL。扫描结果只存在本次 HTTP 响应里。

---

## 6. 前后端模块落点（精确到文件）

### 6.1 后端

| 路径 | 动作 |
|------|------|
| `back_end/service/codelayer/golang.go` | 扫描 `back_end` 非测试 Go 文件，用 `go/parser` 取 import，按 PRD §5.2 归层 |
| `back_end/service/codelayer/typescript.go` | 扫描两个前端 `src` 之一，提取 import，按 PRD §5.3 归节点 |
| `back_end/service/codelayer/graph.go` | 合边、判定关系、强连通分量标环、计数、按层输出 |
| `back_end/service/codelayer/scan.go` | `Scan` / `ScanRoot` 入口与参数校验 |
| `back_end/service/codelayer/scan_test.go` | 规则、夹具、对当前仓库的样例断言 |
| `back_end/application/httpserver/controller/handler/codelayer/scan.go` | 绑查询参数，调 service，写 JSON |
| `back_end/application/httpserver/router.go` | 注册 `GET /snow/code_layer/scan` |

### 6.2 前端

| 路径 | 动作 |
|------|------|
| `front_end/snow_world/src/pages/Profile.tsx` | 个人页增加「代码分层」入口，链到 `/code-layers` |
| `front_end/snow_world/src/App.tsx` | 注册该路由 |
| `front_end/snow_world/src/pages/CodeLayer/CodeLayer.tsx` | 语言与工程切换、分栏、依赖表、层汇总、筛选、详情、重新扫描 |
| `front_end/snow_world/src/pages/CodeLayer/CodeLayer.css` | 1280 宽分栏与表并列；375 宽表在分栏下方，横向滚动只发生在表容器内 |
| `front_end/snow_world/src/config/api.config.ts` | `codeLayerScanEndpoint` |
| `front_end/snow_world/src/config/api.ts` | `codeLayerAPI.scan` |

---

## 7. 关键技术细节与风险

### 7.1 归层

Go 节点 id 是相对 `back_end/` 的目录路径，根上的 `main.go` 节点 id 为 `main`。匹配顺序与 PRD §5.2 的表一致，所以 `application/.../controller/handler/...` 先落到 handler，而不会被 `application` 前缀吞掉。`httpserver` 与 `contenthub` 在同一张 Go 图里。

TypeScript 节点按文件相对 `src/` 的路径归并：`pages/<目录>` 整棵子树一个节点；`components/Navbar.tsx` 这种单文件是 `components/Navbar`；`utils` 根上的文件合成节点 `utils`，子目录另算。`main.tsx` 与 `App.tsx` 合成节点 `入口`。

### 7.2 边

内部边把多文件合成一条。Go 的内部 import 以模块前缀 `github.com/glstr/futty_golang/back_end` 识别。其余是外部依赖，不生成层内节点。

关系判定：

1. 任一方是未归层 → `violation`
2. 目标是横切，源也是横切 → `same`；源是其他已归层 → `allow`
3. 源是横切且目标不是横切 → `violation`
4. PRD 的显式禁止（handler→repo、旁路→handler 等）→ `violation`
5. TypeScript 的配置与工具互相依赖 → `violation`
6. 源序号小于目标序号 → `allow`；相等 → `same`；大于 → `violation`

gin 只在 Go 的外部依赖上判断。入口、application、handler、旁路可以依赖 `github.com/gin-gonic/gin`，其余层标违规。

环：内部图的强连通分量大小大于 1 时，分量内部的边 `cycle=true`，`relation` 仍保留上一步的结果。

TypeScript 去掉块注释和行注释后再取 `import` / `export ... from` / `import()`。`.css`、图片、字体、`.json` 不计入。相对路径落在本节点内不成边。`import type` 计入。裸包名是外部依赖。`@/` 若出现，按 `src` 根解析。

### 7.3 技术风险

| # | 风险 | 应对 |
|---|------|------|
| 1 | TypeScript 正则提不到极端写法 | 单测覆盖多行 import、`import type`、注释里的假 import、未闭合字符串。提不到的文件进 `failures`，不让整次扫描失败 |
| 2 | 扫描读到仓库外路径 | 只走 `back_end` 与两个 `src` 根，跳过 `vendor`、`node_modules`、`.git`。相对 import 跳出 `src` 时标未归层违规，不跟去任意磁盘 |
| 3 | 响应把源码正文带出去 | `files` 只给路径，不给文件内容。日志只记方法名、耗时和边数量 |

---

## 8. 测试方案（技术视角）

| 测试 | 覆盖的 AC |
|------|-----------|
| `scan_test.go` 关系表 | 允许、同层、违规、横切依赖 gin 的判定 |
| 临时目录里的坏 Go 文件 | AC-16：失败列表有路径，另一个包仍在 |
| 临时目录里的互相 import | 环上 `cycle=true` |
| 对当前仓库 `Scan("go")` | AC-04、AC-07、AC-11、AC-12、AC-14、AC-15 |
| 对当前仓库 `Scan("ts", ...)` | AC-03、AC-05、AC-08、AC-09 |
| 页面手测 | AC-01、AC-02、AC-06、AC-10、AC-13 与 §7.3 |

不新增 npm 测试依赖。Go 测试命令：`go test ./service/codelayer/`（在 `back_end` 模块内）。

---

## 9. 部署 & 发布方案

沿用现有 snow 进程与 snow_world 前端，不新增端口和配置项。发布时重新编译后端并刷新前端。页面只读，回滚时去掉个人页入口和路由即可，无数据迁移。

---

## 10. 监控 & 报警（运维视角）

不接第三方统计。handler 打一条 Notice：方法名、耗时、内部边数量。不记录源码正文和 import 列表。

---

## 11. 任务拆解 & 工期估算

| 任务 | 对应进度 | 交付物 | 人日 | 状态 |
|------|----------|--------|------|------|
| D1 | D1 | 四份文档目录 | 已完成 | 已完成 |
| D2 | D2 | requirement.md v0.1 | 已完成 | 已完成 |
| D3 | D3 | 本文件 §2 落点与 §4 接口 | 0.5 | 已完成 |
| A1 | A1 | 个人页入口与 `/code-layers` | 0.2 | 已完成 |
| A2 | A2 | 语言切换 | 0.1 | 已完成 |
| A3 | A3 | 两个前端工程分开 | 0.1 | 已完成 |
| B1 | B1 | Go 归层 | 0.3 | 已完成 |
| B2 | B2 | TypeScript 归层 | 0.3 | 已完成 |
| B3 | B3 | 未归层 | 0.1 | 已完成 |
| C1 | C1 | 允许边与源文件 | 0.2 | 已完成 |
| C2 | C2 | 页面内部不成边 | 0.1 | 已完成 |
| C3 | C3 | 外部依赖不进分栏 | 0.1 | 已完成 |
| C4 | C4 | 重新扫描与失败提示 | 0.2 | 已完成 |
| D4 | D4 | utils 依赖 gin | 0.1 | 已完成 |
| D5 | D5 | 同层 | 0.1 | 已完成 |
| D6 | D6 | 循环筛选 | 0.2 | 已完成 |
| D7 | D7 | 层汇总 | 0.1 | 已完成 |
| E1 | E1 | 单包被依赖 | 0.2 | 已完成 |
| E2 | E2 | 单文件失败 | 0.2 | 已完成 |
| R1 | R1 | 个人页旧入口仍在，扫描不写文件 | 0.1 | 已完成 |

合计约 2 人日，含自测。

---

## 12. 参考 & 链接

### 12.1 本项目内链

| 文档 | 说明 |
|------|------|
| [requirement.md](./requirement.md) | 产品规则以这里为准 |
| [progress.md](./progress.md) | 勾选项与 §11 对齐 |
| `back_end/service/skill/skill.go` | 同样是 service 读工作区、handler 只转协议 |

### 12.2 外部链接

无。

---

## 变更记录

| 日期 | 版本 | 修改人 | 变更说明 |
|------|------|--------|----------|
| 2026-10-18 | v0.1 | 待定 | 初稿：§2 覆盖 F01～F05，方案章节待 PRD 评审后填写 |
| 2026-10-18 | v0.2 | 待定 | 补全方案：一次 GET 扫描、标准库解析 Go、自写提取 TypeScript、无新表无新依赖，落点写到文件 |
| 2026-10-18 | v0.3 | 待定 | §11 任务全部标为已完成；与 progress 20/20 对齐 |
