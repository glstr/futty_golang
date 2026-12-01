# 可视化映射与名词解释（illustrated-doc）

按内容选型；本地用 Mermaid 代码块，飞书用 whiteboard（见 visual-research-doc）。

## 1. 选型速查

| 内容 | 呈现 | Mermaid / 形式 |
|------|------|----------------|
| 流程、步骤、门禁 | 流程图 | `flowchart TD` / `LR` |
| 系统/模块/分层架构 | 架构图 | `flowchart`（subgraph 分层） |
| 对象/实体关系 | 对象关系图 | `erDiagram` 或 `classDiagram` |
| 请求协作时序（可选） | 时序图 | `sequenceDiagram`（仅当流程不足以表达多方交互） |
| 功能对比、数据对比 | **表格** | GFM 表，不用图 |
| 状态生命周期（可选） | 状态图 | `stateDiagram-v2`（仅当状态迁移是核心） |

## 2. 四种必画模板（精简）

### 2.1 流程图

```mermaid
flowchart TD
  Start([开始]) --> Step1[步骤1]
  Step1 --> Gate{条件?}
  Gate -->|是| Ok[成功路径]
  Gate -->|否| Fail[失败/回退]
  Ok --> End([结束])
  Fail --> End
```

要求：有起止；菱形写可执行条件；失败分支不省略。

### 2.2 架构图

```mermaid
flowchart TB
  subgraph Client
    App[客户端]
  end
  subgraph Server
    API[API 层]
    Svc[服务层]
    Repo[仓储层]
  end
  Ext[[外部系统]]
  App --> API --> Svc --> Repo
  Svc -.-> Ext
```

要求：边界清晰；依赖有方向；外部系统与内部区分。

### 2.3 对象关系图

```mermaid
erDiagram
  ORDER ||--|{ ORDER_ITEM : contains
  USER ||--o{ ORDER : places
  ORDER {
    bigint id PK
    bigint user_id FK
  }
```

要求：关系两端命名稳定；字段只列主键/外键/理解关系所需属性。

### 2.4 对照表

```markdown
**表 1：功能对照**

| 维度 | 方案 A | 方案 B |
|------|--------|--------|
| 能力 | … | … |
| 限制 | … | … |
```

或数据字段对照：`字段 | 含义 | 类型 | 必填 | 备注`。

## 3. 图题 / 表题

正确写法：

- 图题：`**图 1：支付回调主流程**`（加粗段落，不是标题）
- 其下接 Mermaid 代码块（`flowchart` / `erDiagram` 等）
- 图下读图说明 ≤ 2 句
- 表题：`**表 2：回调字段与查询接口对照**`，再接 GFM 表

禁止：`### 图 1：…`（会进目录）。

## 4. 名词解释

优先独立一节：

```markdown
## 名词解释

| 名词 | 英文 / 缩写 | 定义 |
|------|-------------|------|
| 幂等键 | Idempotency Key | 客户端生成的唯一键，服务端用其保证同一请求只生效一次 |
| Webhook | Webhook | 对方系统在事件发生时主动 HTTP 回调本系统的通知机制 |
```

规则：
- 定义一句话，不循环用未解释词
- 全文首次出现可用「Webhook（对方主动回调通知）」；仍建议汇总进表
- 读者已知的常识（如 HTTP、JSON）可不收录，除非本文赋予特殊含义
