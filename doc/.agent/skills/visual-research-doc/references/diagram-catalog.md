# 图类型目录（visual-research-doc）

按内容选图；飞书与本地写法不同。全文只需**适量**图，对照优先用表。

## 1. 选型速查

| 内容 | Mermaid 类型 | 飞书写法 | 本地 Markdown |
|------|--------------|----------|---------------|
| 流程、步骤、门禁 | `flowchart TD` / `LR` | `<whiteboard type="mermaid">` | ` ```mermaid ` |
| 架构、模块依赖 | `flowchart` 或 C4 风格 flowchart | 同上 | 同上 |
| 请求/日志时序 | `sequenceDiagram` | 同上 | 同上 |
| 状态机 | `stateDiagram-v2` | 同上 | 同上 |
| 对象/表关系 | `erDiagram` | 同上 | 同上 |
| 多方案对照 | **表格**（非图） | GFM 表 | GFM 表 |
| 思维导图式拆解 | 优先改 flowchart 或表 | 优先 flowchart / 表 | 同上 |

## 2. 数量与进目录规则

- 短文 ≥2 张图；中长文 ≥3、建议 3～6；>8 须能辩护每张不可被表替代。
- **图题 / 表题禁止用标题语法**（`#`～`####`），以免进入飞书目录 / Markdown TOC。
- 正确：

```markdown
**图 1：一次完整实验六步**

<whiteboard type="mermaid">
flowchart TD
  A[开始] --> B{条件?}
</whiteboard>

读图：先过 SRM，再看显著性。
```

- 错误：`### 图1：一次完整实验六步`（会进目录）
- 错误：单独一节 `## 文档地图` 里用三级标题罗列每张图

## 3. 飞书片段模板

```xml
<whiteboard type="mermaid">
flowchart TD
  A[开始] --> B{条件?}
  B -->|是| C[动作]
  B -->|否| D[回退]
</whiteboard>
```

复杂图可先落到仓库临时 `./_diagram.mmd`，再：

```xml
<whiteboard type="mermaid" path="@./_diagram.mmd"></whiteboard>
```

（`@file` 必须相对 CWD；写完删除临时文件。）

## 4. 命名约定

- 图：正文内 `**图 N：短标题**`（N 全文递增）；**不是**标题块
- 表：正文内 `**表 N：短标题**`
- 读图说明 ≤ 2 句，写在图下，不重复图内已有标签

## 5. 质量底线

- 流程图必须有明确起点和终点（或循环回到监控态）
- 决策节点写出可执行条件，禁止「视情况」
- ER 图关系两端都有实体；字段只列主键与理解关系所需外键/关键属性
- 数据流图画清「谁写日志 / 谁读日志」，分配与曝光分两条线
- 与相邻表信息重复的图应删除，保留表
