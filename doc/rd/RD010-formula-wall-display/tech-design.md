# RD010 作品墙公式展示 - 技术设计文档（Tech Design）

> 文档类型：**技术设计文档 (Tech Design)** —— 本文件回答「怎么做、用什么做、有哪些技术风险」。
> 前置阅读：[requirement.md](./requirement.md)。范围不超过 PRD §2.3。
> 关键词：**公式解析 · AST · 敏感度 · React · MySQL · Go**
> 状态标签：`草稿`

---

## 1. 技术卡片（TL;DR）

| 字段 | 内容 |
|------|------|
| 对应 RD | RD010（PRD 同目录 `requirement.md`） |
| 设计文档名称 | 作品墙公式展示技术设计 |
| 技术负责人 | 待定 |
| 创建日期 | 2026-10-18 |
| 版本号 | v0.1 |
| 当前状态 | `草稿` |
| **涉及端** | 后端 Go / 前端 React+TS |
| **涉及存储** | MySQL。不使用 SeaweedFS、ES |
| **新增外部依赖** | 前端可选：轻量布局库（如自研分层布局优先，避免强绑 dagre）；**禁止**用 `mathjs.evaluate` / `eval` 执行用户公式。解析优先自研递归下降或引入纯解析库且关闭求值 |
| **预估工期** | 后端 3 人日 + 前端 3.5 人日 + 联调 1 人日 = **合计 7.5 人日** |
| 相关 PR | 开发完成后补 |

响应格式沿用本仓库 `CommonResponse`：`error_code`、`error_msg`、`request_id`，业务字段平级。见 `doc/knowledge/base/http-api.md`。

---

## 2. 需求映射（WHAT → HOW）

| PRD F 编号 | 功能名称 | 对应章节 | 落点 |
|-----------|---------|---------|------|
| F01 | 作品墙入口 | §6.2 | `Profile.tsx` 入口卡片；`App.tsx` 路由 `/formulas`、`/formulas/:id`、`/formulas/new`、`/formulas/:id/edit` |
| F02 | 贴入 / 新建 | §4 API-02 + §5 解析 | `POST /snow/formula/create`；前端 `FormulaEditor` |
| F03 | 关系图标展示 | §5 + §7 | 后端解析写 `relation_json`；前端 `FormulaRelationGraph` |
| F04 | 编辑 | §4 API-03 | `POST /snow/formula/update`；更新后重算 `relation_json` |
| F05 | 列表 / 详情 / 删除 | §4 API-01/04/05 | `pages/FormulaWall/` |
| F06 | 可见性 | §5.1 列 `visibility` | list 接口按身份过滤 |

---

## 3. 整体架构

### 3.1 系统分层

```
作品墙 Profile (/)
        │ 入口「公式墙」
        ▼
前端 /formulas
  ├─ 列表（公开 + 自己的）
  ├─ 新建 / 编辑（需登录）
  └─ 详情（公开只读 / 作者可编）
        │
        ▼
Gin :8882  /snow/formula/*
        │
        ├─ FormulaService：CRUD + 可见性
        └─ FormulaParser：规范化 → AST → 敏感度 → relation_json
        │
        ▼
MySQL  wall_formula
```

### 3.2 选型

| # | 选型点 | 备选 | 采用 | 理由 |
|---|--------|------|------|------|
| 1 | 解析执行位置 | 仅前端 | **后端为主、前端预览可复用同算法或调 validate 接口** | 存储的 `relation_json` 必须以服务端为准，防篡改展示 |
| 2 | 解析实现 | mathjs 求值 / eval | **递归下降纯解析 + 符号敏感度，不求值** | PRD 禁止 eval；安全 |
| 3 | 关系图渲染 | ECharts graph / React Flow | **MVP 自研 SVG 分层布局** | 依赖少、包体小；节点少（通常 ≤ 10） |
| 4 | 关系缓存 | 每次详情重算 | **落库 `relation_json`，编辑时重算** | 读路径快；公式不变无需重解析 |
| 5 | 全角规范化 | 前端做 | **前后端都做，后端为准** | 粘贴体验在前端；防绕过 |

---

## 4. 接口设计（HTTP API）

路径前缀 `/snow/formula/`。

### 4.1 接口总表

| 编号 | 方法 | 路径 | 登录 | 对应 F | 说明 |
|------|------|------|------|-------|------|
| API-01 | GET | `/snow/formula/list` | 可选 | F05/F06 | 未登录仅 public；登录= public ∪ 自己的 |
| API-02 | POST | `/snow/formula/create` | ✅ | F02 | 创建并解析 |
| API-03 | POST | `/snow/formula/update` | ✅ | F04 | 仅作者；重算关系 |
| API-04 | GET | `/snow/formula/detail` | 可选 | F05 | query `id`；无权限则 error |
| API-05 | POST | `/snow/formula/delete` | ✅ | F05 | 软删，仅作者 |
| API-06 | POST | `/snow/formula/preview` | ✅ | F03 | 不落库，只返回解析结果供编辑预览 |

### 4.2 关键结构

**Create/Update 请求字段：**

| 字段 | 类型 | 说明 |
|------|------|------|
| id | uint64 | 仅 update |
| title | string | |
| expression | string | 公式原文 |
| note | string | 可选 |
| output_var | string | 可选，默认 LHS |
| visibility | string | `private` \| `public` |

**Detail/List 单项 `data` 中公式对象建议字段：**

| 字段 | 说明 |
|------|------|
| id / title / expression / note / visibility | 业务字段 |
| output_var | |
| relation | `{ nodes:[{id,label}], edges:[{from,to,relation}], footnote }` |
| updated_at | |

`relation` 枚举：`same` \| `opposite` \| `complex`。

---

## 5. 数据模型

### 表 `wall_formula`

| 列名 | 类型 | 约束 | 说明 |
|------|------|-----|-----|
| id | BIGINT UNSIGNED | PK AI | |
| owner_user_id | BIGINT UNSIGNED | NOT NULL, INDEX | |
| title | VARCHAR(80) | NOT NULL | |
| expression | VARCHAR(512) | NOT NULL | 规范化后原文 |
| note | VARCHAR(500) | NULL | |
| output_var | VARCHAR(64) | NOT NULL | |
| visibility | TINYINT | NOT NULL DEFAULT 0 | 0=private 1=public |
| relation_json | JSON | NOT NULL | 解析结果 |
| created_at / updated_at | DATETIME | | |
| deleted_at | DATETIME | NULL | 软删 |

索引：

- `idx_owner_updated` (`owner_user_id`, `updated_at` DESC)
- `idx_public_updated` (`visibility`, `updated_at` DESC) —— 列表公开区

建表放入 `service/data/sqldb` 迁移或 `InitMysql` 既有模式，与项目一致。

---

## 6. 解析与敏感度算法（核心）

### 6.1 规范化

1. trim；去掉公式内 `$` 包裹（若用户从 LaTeX 粘贴）。
2. 全角映射：`×→*`，`÷→/`，`＾→^`，`（→(`，`）→)`，`＝→=`。
3. 必须恰好一个顶层 `=`；左右皆非空。

### 6.2 AST

文法（示意）：

```
expr   := term (("+"|"-") term)*
term   := power (("*"|"/") power)*
power  := unary ("^" unary)?
unary  := "-" unary | primary
primary:= NUMBER | IDENT | "(" expr ")"
```

### 6.3 对输出变量的局部敏感度

对 RHS 关于各自变量 `x` 求符号导数（规则）：

| 节点 | ∂/∂x 符号规则（简化） |
|------|----------------------|
| 常量 | 0 → 不连边 |
| 变量 x | + |
| 变量 y≠x | 0 |
| A+B | sign(A)+sign(B) 合并 |
| A-B | sign(A) 与 -sign(B) |
| A*B | 若两边均非 0：在「变量取正」约定下同号相乘得 +（PRD 脚注）；否则 complex |
| A/B | sign(A) 与 -sign(B)（除零不求值，仅结构） |
| A^n n 正常数字面量 | 同 sign(A)；n 非常量 → complex |

合并规则：`+` 与 `+` → `same`；`+` 与 `-` → 冲突则 `complex`；仅 `-` → `opposite`。

只对 **直接出现在 RHS 且对输出敏感度非 0** 的变量连到 `output_var`。MVP 不做多层中间变量展开图（整棵 RHS 压成「自变量 → 输出」星型）；P1 可加中间节点。

### 6.4 安全

- 禁止把 `expression` 交给 `eval`、`vm.Script`、`Function(`。
- 长度硬限 512；AST 节点数硬限（如 128），超出返回参数错误。
- 日志只打 request_id + 截断后的 expression 前 64 字符。

---

## 7. 前后端落点

### 7.1 后端

| 路径 | 动作 | 职责 |
|------|------|------|
| `service/formula.go` | 新增 | CRUD + 可见性过滤 |
| `service/formula_parser.go` | 新增 | 规范化 / AST / 敏感度 |
| `service/formula_parser_test.go` | 新增 | 覆盖 PRD §5.3 表格用例 |
| `httpserver/controller/handler/formula.go` | 新增 | Handler 模板同 chat/material |
| `httpserver/router.go` | 修改 | 注册 `/snow/formula/*` |
| `service/data/sqldb/...` | 修改 | 建表 |

### 7.2 前端

| 路径 | 动作 | 职责 |
|------|------|------|
| `pages/Profile.tsx` | 修改 | 入口卡片 |
| `pages/FormulaWall/` | 新增 | List / Detail / Editor |
| `components/FormulaRelationGraph.tsx` | 新增 | SVG 关系图 |
| `config/api.ts` | 修改 | 路径常量 |
| `App.tsx` | 修改 | 路由；建议 `React.lazy` |
| `components/Navbar.tsx` | 视需要 | 一般不新增一级 Tab，入口放作品墙即可 |

---

## 8. 风险与测试

### 8.1 风险

| # | 风险 | 应对 |
|---|------|------|
| T-1 | 敏感度规则被质疑 | 单测锁定 PRD 用例；UI 脚注 |
| T-2 | 恶意超长嵌套括号 | 节点数 / 深度限制 |
| T-3 | 前端包体变大 | 自研 SVG，不引入 React Flow |
| T-4 | 列表带全量 relation_json 过大 | list 可只返回 `var_count`/`edge_count`，详情再带全图 |

### 8.2 必测用例（Go）

与 PRD AC-MVP-03/04 对齐：

- `F = m * a` → two `same`
- `v = s / t` → s `same`, t `opposite`
- `y = a - b` → a `same`, b `opposite`
- `y = a + b` → both `same`
- 残缺 `m*` → error
- 全角 `Ｆ＝ｍ×ａ`（若支持标识全角则另议；MVP 可要求变量为 ASCII，全角运算符转换即可）

### 8.3 前端

- 未登录新建按钮跳转登录。
- private 公式直链对他人不可见。

---

## 9. 任务拆解（摘要）

| 编号 | 任务 | 人日 |
|------|------|------|
| T-BE-01 | 表 + Parser + 单测 | 2 |
| T-BE-02 | CRUD Handler + 路由 + 可见性 | 1 |
| T-FE-01 | Profile 入口 + 路由 + 列表详情 | 1.5 |
| T-FE-02 | Editor + preview + 关系图组件 | 2 |
| T-INT | 联调 + AC | 1 |
| | **合计** | **7.5** |

---

## 10. 参考

- PRD：[requirement.md](./requirement.md)
- HTTP 约定：`doc/knowledge/base/http-api.md`
- 入口参考：RD006 Profile 卡片模式

---

## 变更记录

| 日期 | 版本 | 修改人 | 变更内容 |
|------|------|--------|----------|
| 2026-10-18 | v0.1 | Agent | 初稿：表、API、解析敏感度、前后端落点 |


## 历史补齐：需求映射

| F | 说明 |
|---|------|
| F07 | 历史补齐映射；实现落点见 workflow.env / 代码目录 |
| F08 | 历史补齐映射；实现落点见 workflow.env / 代码目录 |
| F09 | 历史补齐映射；实现落点见 workflow.env / 代码目录 |
