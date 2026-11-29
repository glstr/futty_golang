# AI Coding 落地目录（基线快照）

> 快照日期：2026-10-18  
> 用途：给 `ai-coding-landscape` 提供检索词和已核对过的起点。回答用户前必须再检索。  
> 数字政策：下表「快照」列里的星数、版本、下载量、分数均来自当页转述，会过期。未在当次检索中重新打开来源时，禁止当成当前事实。

agent = 模型 + harness。harness 是模型之外的运行时：循环、工具、上下文、安全控制、编排、扩展面。  
 来源：Barbaste 等，*Harness Engineering*，arXiv HTML 2609.00006，2026-07。  
 https://arxiv.org/html/2609.00006

## 0. 分层边界

| 层 | 解决的问题 | 检索词 | 不要把它说成 |
|----|------------|--------|----------------|
| 知识库 | 动手前模型能读到什么稳定上下文 | `AGENTS.md` `SKILL.md` `repo map` `codebase index` | harness 本体 |
| 流程 | 需求如何变成可验收的步骤和门禁 | `OpenSpec` `Spec Kit` `BMAD` `spec-driven` | 某一个 IDE |
| harness | 模型如何循环调用工具、被权限和沙箱约束 | `coding agent harness` `OpenCode` `Codex CLI` `OpenHands` | SWE-bench 的评分包装；被业务代码 import 的 LangChain |
| 应用方式 | 人在一天里怎么用：补全、计划、并行、后台、外接工具、确定性钩子 | `plan mode` `git worktree` `cloud agent` `issue to PR` `MCP` `hooks` | harness 的七个子系统。问「怎么用」停在本节 |
| 评测 | 怎么给 agent 打分 | `SWE-bench` `mini-swe-agent` | agent harness。评测包住 agent；agent harness 包住模型 |

2026-07 源码审计的两条缺席（11 个生产 coding harness，约四百万行）：运行时不 import LangChain / LangGraph / AutoGen 等通用 agent 框架；不用向量嵌入检索代码，而是 ripgrep、tree-sitter、glob 和自动发现的 Markdown 上下文。  
来源同上，2609.00006 摘要与 §1。

## 1. 主要思路

| 思路 | 一句话 | 开源或公开落点 | 落地 case | 来源 |
|------|--------|----------------|-----------|------|
| 渐进披露的项目知识 | 常驻短规则，任务到了再加载 Skill 全文 | Agent Skills：`SKILL.md` + `name`/`description`；共享目录 `.agents/skills/` | Cursor 文档写明从 `.agents/skills/`、`.cursor/skills/` 及 Claude/Codex 兼容目录加载；Claude Code、Codex、Copilot、Gemini CLI 文档均声明读取 SKILL.md | https://cursor.com/docs/skills ；https://www.skillsboard.sh/agent-skills-support （页面写明 2026-08-20 核对官方文档） |
| 一份仓库说明多端复用 | 根目录 `AGENTS.md` 作跨 agent 项目说明 | 无单独库，是文件约定 | 2026-10-12 对照 17 个 agent：12 个原生读 `AGENTS.md`（含 Codex CLI、Cursor、Copilot、Cline、OpenCode、Kiro 等）。Claude Code 默认读 `CLAUDE.md`，可用 `@AGENTS.md` 导入 | https://getaicodingagent.com/config/ ；https://reflex.dev/docs/ai/integrations/agents-md/ |
| 规格先于代码 | 先写 proposal/spec/plan/tasks，再让 agent 实现 | OpenSpec、GitHub Spec Kit、BMAD-METHOD | 见 §流程。Thoughtworks Radar 将 OpenSpec 描述为适合既有系统的轻量流程（Stackness 2026-10-12 转述） | https://stackness.dev/blog/spec-driven-development-tools-for-coding-agents-openspec-spec-kit-and-four-new-frameworks-compared |
| 模型与运行时拆开 | 换模型不换循环，或一个宿主驱动多个 harness | OpenCode、OpenHands、Goose、HAR、pi | 见 §harness。2609.00006：ACP 出现在 6 个系统里，OpenHands 把 Claude Code、Codex、Gemini CLI 当作可替换后端 | https://arxiv.org/html/2609.00006 |
| 验证和退出码分开 | 命令 exit 0 不等于需求被证明 | HAR 的 verify 阶段；论文中的 verify-on-stop | SteveVitali 2026-08-04 源码研究：所审 6 个开源 harness 默认都把退出码或模型自述当成成功，验证门需要使用方自己接上 | https://github.com/SteveVitali/coding-agent-harness-study |
| 按风险选交互梯度 | 补全、对话、先计划再执行、本机并行、云端后台，是不同用量，不是不同 harness | Claude Code plan mode 与 `--worktree`；GitHub Copilot Chat / CLI / cloud agent | 见 §应用方式。GitHub 官方教程把同一需求拆成计划、本机 CLI、MCP 测试、自动评审、云端 issue | https://support.claude.com/en/articles/14554000-claude-code-power-user-tips ；https://docs.github.com/en/copilot/tutorials/roll-out-at-scale/enable-developers/integrate-ai-agents |
| 确定性动作不交给模型记得 | 格式化、拦截命令、停下来跑校验，用 hooks 固定执行 | Claude Code hooks；Codex hooks | 见 §应用方式。两边文档都把 hooks 定义成生命周期上必跑的脚本或 MCP 工具 | https://code.claude.com/docs/en/hooks-guide ；https://learn.chatgpt.com/docs/hooks |

## 2. 知识库

| 思路 | 开源库或产品 | 落地 case | 快照中的范围 | 来源 |
|------|-------------|-----------|----------------|------|
| 常驻 Markdown 规则 | 无库。文件：`AGENTS.md`、`CLAUDE.md`、嵌套目录规则 | 多 agent 配置矩阵，核对日 2026-10-12 | 17 个 agent 的指令文件、Skills、MCP、权限、沙箱支持表 | https://getaicodingagent.com/config/ |
| 按需 Skill | 开放约定 `SKILL.md`，不是单一仓库 | skillsboard 2026-08-20 列出文档级支持：Claude Code、Claude API、Codex、Cursor、Copilot、VS Code、Gemini CLI 等 | 各客户端目录不同。Cursor 兼容 `.claude/skills` 与 `.codex/skills`；Codex 扫 `.agents/skills` | https://www.skillsboard.sh/agent-skills-support ；https://cursor.com/docs/skills |
| 符号图 repo map，塞进上下文 | Aider 内置，不是独立检索服务 | Aider 文档：按文件依赖图排序，在 token 预算内选出类和函数签名，默认 `--map-tokens` 约 1k | 只服务 Aider 对话，不提供给其他 agent 的查询 API | https://github.com/Aider-AI/aider/blob/main/aider/website/docs/repomap.md |
| 可查询的本地结构索引 | 论文中的上下文引擎（Merkle 增量、符号单元）；比较文中的 `codebase-index`、Codebase-Memory MCP | arXiv 2606.22417：结构索引相对纯检索，定位率 44.3%→84.5%，解决率 41.9%→50.4%（该文实验，不是全行业榜） | 2609.00006 同时记录：其 11 个 harness 正文路径不用 embedding 检索代码 | https://arxiv.org/html/2606.22417 ；https://arxiv.org/html/2609.00006 |
| 跨仓库代码智能 | Sourcegraph / Cody / Amp（平台，不全是开源库） | `codebase-index` 比较文把它们放在企业多仓库一侧，把本地索引放在单仓库隐私一侧 | 选型时按「代码能否离机」分开写 | https://github.com/denfry/codebase-index/blob/main/docs/COMPARISON.md |
| 本仓库已落地的知识库 | 不是外部库。`doc/` 八类文档 + `doc/.agent/skills/` | 本仓库：改代码前读 doc；Skill 经 `.cursor/skills` 与 `.trae/skills` 软链到 `doc/.agent/skills/` | 只说明本仓库，不要写成行业标准实现 | 本仓库 `doc/doc-index.md` |

## 3. 流程

规格驱动的共同思路：人先确认书面规格和任务，agent 再改代码。差别是仪式重量和适用的是存量仓库还是新项目。

| 思路 | 开源库或产品 | 仓库或形态 | 落地 case | 快照（仅作检索线索） | 来源 |
|------|-------------|------------|-----------|----------------------|------|
| 存量仓库按变更记 delta | OpenSpec（Fission AI，MIT，Node CLI） | 写入 `openspec/changes/` 的 proposal、delta spec、design、tasks；归档后合并进 `openspec/specs/` | Stackness 2026-10-12：接入文档所列 38 个工具，含 Claude Code、Codex、Cursor、Copilot、Gemini CLI、OpenCode。Thoughtworks 评语是适合既有系统的轻量流程 | 文章写 v1.14.1（2026-10-06）、约 7.2 万 star。星数未在本快照打开 GitHub 复核 | https://stackness.dev/blog/spec-driven-development-tools-for-coding-agents-openspec-spec-kit-and-four-new-frameworks-compared |
| 功能级章程 + spec + plan + tasks | GitHub Spec Kit（MIT，`specify` CLI） | `.specify/memory/constitution.md`，每个功能一份 `spec.md` / `plan.md` / `tasks.md` | 同文：41 个集成，默认 Copilot。`converge` 于 2026-06 加入。Böckeler 与 Thoughtworks 案例都提到小需求上 Markdown 过重 | 文章写 v1.1.3（2026-10-09）、约 14.1 万 star。未复核 | 同上；对照表 https://github.com/ecodan/cicadas/blob/master/docs/sdd-comparison.md |
| 角色链：分析、PRD、架构、故事、评审 | BMAD-METHOD（MIT） | brief、PRD、architecture、epics、stories；多角色 agent | 同文：48 个平台，Claude Code、Codex、Cursor、Copilot 标为优先。适合规划重量不低于编码的项目 | 文章写 v6.12.2（2026-10-11）。未复核 | 同上；https://aicodingpatterns.com/en/patterns/openspec-vs-spec-kit-vs-bmad/ （2026-08-18） |
| IDE 内生成需求、设计、任务 | Kiro（AWS IDE，产品，不是通用开源库） | `requirements.md`、`design.md`、`tasks.md` | 绑在 AWS 编辑器内，作为「流程嵌进 IDE」的对照，不要和 CLI 规格库并列成同一安装方式 | 无独立 CLI 快照 | https://aicodingpatterns.com/en/patterns/openspec-vs-spec-kit-vs-bmad/ |
| 本仓库已落地的双文档流程 | `rd-workflow` Skill | `doc/rd/RD<编号>/` 下 requirement + tech-design | 本仓库新需求先 PRD 再 Tech Design。对外检索时作为内部 case，不代表行业库 | 见 skill 索引 | 本仓库 `doc/.agent/skills/rd-workflow/SKILL.md` |

默认映射（仍要按用户仓库改口）：存量增量用 OpenSpec 量级；单功能要章程和数据模型用 Spec Kit 量级；要从简报到故事拆完再用 BMAD 量级。

## 4. Harness

解剖用 2609.00006 的七个子系统：agent loop、LLM 接入、工具与动作、记忆与上下文、安全与权限、编排、扩展。最小形态是 Mini-SWE-Agent 的单 bash 循环；最大形态分落在 OpenHands、Hermes、Claude Code、Codex、Pi。

| 思路 | 开源库或产品 | 形态 | 落地 case | 来源 |
|------|-------------|------|-----------|------|
| 厂商旗舰运行时 | Codex CLI（OpenAI，Apache-2.0，Rust）。Claude Code 是产品，源码审计用的是流通快照，不要写成可随意复用的开源库 | 终端 agent | 2609.00006 纵向样本：一个季度内 Codex 逐字采用 Claude Code 的 hook 词表，并带会话与设置导入器。Winder.ai 2026-08-19 将其与 Claude Code 作为日常对照的一对 | https://arxiv.org/html/2609.00006 ；https://winder.ai/ai-agent-harness-comparison/ |
| 多模型、客户端/服务端分离 | OpenCode（MIT，TypeScript） | 终端 / HTTP | 2609.00006：语料中星数最高的专用 coding agent，客户端/服务端最完整。Winder.ai：经 Models.dev 接 75+ 提供方，含本地模型；并记录 2026-03 v1.2.23 之前的会话标题外发行为，之后改为留在自有提供方 | 同上两则 |
| 自托管沙箱，并能托管别的 harness | OpenHands（MIT） | 应用 + SDK，可选 Docker | 2609.00006：中 2026 起可作为宿主运行 Claude Code、Codex 或 Gemini CLI。事件溯源循环是该文中 loop 的最大形态 | https://arxiv.org/html/2609.00006 |
| 研究用最小循环 | mini-swe-agent（MIT，Python） | 约一百行量级，一个 bash 工具 | 仓库自述 SWE-bench Verified >74%。GitHub 页快照：最新 release v2.2.8（2026-03-24），最后 push 2026-04-17。分数未在本快照打开榜单复核 | https://github.com/SWE-agent/mini-swe-agent |
| 编辑格式多样化、故意单 agent | Aider | 本地 git 编辑 | 2609.00006：十三种编辑格式；编排子系统的最小形态是「故意没有子 agent」 | https://arxiv.org/html/2609.00006 |
| 协议经纪：MCP 与 ACP 双向 | Goose（Linux Foundation / Agentic AI Foundation，Apache-2.0，Rust） | 桌面 + CLI + API | SteveVitali 2026-08-04：所审 6 个项目里唯一同时以客户端和宿主实现 MCP 与 ACP，能把别的 agent 当作自己的模型来跑 | https://github.com/SteveVitali/coding-agent-harness-study ；https://winder.ai/ai-agent-harness-comparison/ |
| 可注入的最小核，拒绝内置 MCP/权限/子 agent | pi（pi-mono） | 构造套件 | SteveVitali：最干净的可注入循环，作者明确不拥有 MCP、权限、子 agent、plan mode、todos | https://github.com/SteveVitali/coding-agent-harness-study |
| 工作区隔离与确定性交验，包在现有 agent 外面 | HAR（os-factory/har） | CLI + MCP | 每个 agent 使用独立 git worktree，带 launch / verify / teardown。文档写明适配 Claude Code、Cursor、Codex 与任意 MCP agent | https://github.com/os-factory/har |
| 元 harness：编排多个厂商 harness，自己不编辑 | Omnigent（Databricks）；DeepSeek Harness（MIT，2026-08 仍为 developer preview） | 编排层 | 2609.00006 将 Omnigent 标为所知第一个 meta-harness。Winder.ai 写 DeepSeek Harness 以插件组成循环，并可把 Claude Code 或 Codex 当作子 agent | https://arxiv.org/html/2609.00006 ；https://winder.ai/ai-agent-harness-comparison/ |
| 编辑器通过 ACP 驱动外部 agent | Zed Agent（GPL-3.0-or-later） | 编辑器 | Winder.ai 2026-08-19：驱动 Claude、Codex 或 OpenCode。外部 agent 时 diff 接受界面当时仍不完整 | https://winder.ai/ai-agent-harness-comparison/ |

Winder.ai 文中还列入、本快照未逐仓库打开的对照项：Gemini CLI、Mistral Vibe、Qwen Code、Pydantic AI Harness、Hermes。回答时若用户点名，再打开对应仓库，不要沿用该文的 star 数。

SteveVitali 对 opencode、goose、OpenHands、pi-mono、mini-swe-agent、cline 的共同缺口（钉在 2026-08-04 的 commit，作者声明可能已过期）：默认本地路径没有操作系统级隔离；没有机制区分「命令退出码为 0」和「需求已被证明」。

## 5. 应用方式

这一层描述用法，不描述运行时内部结构。回答「成熟应用模式 / 怎么用 / 优缺点」时，按下面每个模式写四段。优点和缺点只采用这里或当次检索能指回的句子。最后一行「适用边界」不是厂商结论。

核对日期：2026-10-18。与更早教程的冲突：GitHub 云端会话文档写明会话默认不开 PR；接入教程写的是把 issue 指派给 Copilot 后开 PR，且不能自己合并。两个入口都要写，禁止合成一句。

### 5.1 编辑器内分档：Ask / Plan / Agent

- 代表：VS Code。Ask 只读；Plan 先出实现计划；Agent 改代码并自验。Copilot 的 Plan、Autopilot 是模式，不是额外内置角色。云端目标可选 Copilot、Claude、Codex。
- 怎么用：在同一套界面切换角色，不换 harness。云端会话另选 Cloud，工具、MCP 和模型在云端服务里配。
- 优点：Ask 只用只读工具，不能改文件、不能跑会改状态的命令。切换角色不改变 harness。
- 缺点：云端会话不能沿用本机 VS Code 的工具配置。Copilot harness 上的 Plan 与 Autopilot 容易和 Ask / Agent 角色搞混，文档专门写了它们不是内置角色。
- 来源：https://code.visualstudio.com/docs/agents/run/agent-harnesses
- 适用边界：一两处改动不必进入 Plan。这是任务规模判断，不是该页原句。

### 5.2 计划先行

- 代表：Claude Code plan mode（Shift+Tab）；Copilot cloud agent 的 research / plan / iterate。
- 怎么用：Claude 先把计划写完，再切到自动接受编辑；偏了就回到 plan mode，不在执行中途硬改。可以让第二个会话以资深工程师身份审计划。Copilot 云端先出计划，认可后再实现，看 diff，满意才点创建 PR。
- 优点：官方把力气放在计划上，是为了实现能一次做完。人在改代码前能改意图。
- 缺点：GitHub.com 上的云端会话默认不开 PR，提示里写明才开。Azure Boards、Jira、Linear 等集成只支持直接开 PR，没有这套研究、计划、迭代。
- 来源：https://support.claude.com/en/articles/14554000-claude-code-power-user-tips ；https://docs.github.com/en/copilot/how-tos/copilot-on-github/use-copilot-agents/research-plan-iterate
- 适用边界：小改动用计划模式仪式偏重。来源没写这句话。

### 5.3 本机 worktree 并行

- 代表：`claude --worktree`；子 agent frontmatter `isolation: worktree`；`/batch`。
- 怎么用：每个会话一个 git worktree。桌面端在 Code 页勾选 worktree。`/batch` 先问清迁移范围，再拆给多个隔离 agent，各自测试并开 PR。非 git 用 `WorktreeCreate` / `WorktreeRemove` hooks。
- 优点：官方把 3 到 5 个并行会话称作主要提速方式。每个 agent 测完自己的改动再开 PR，互不共用一个工作区。
- 缺点：会话一多就要自己命名、别名和通知，否则会迷失，这是同一篇官方技巧里的操作要求。SteveVitali 2026-08-04 源码研究：所审开源 harness 的默认本地路径没有操作系统级隔离，作者声明可能已过期。多 agent 改同一处代码会冲突，这是 Macroscope 文的风险描述，该文同时在推广自家平台。
- 来源：https://support.claude.com/en/articles/14554000-claude-code-power-user-tips ；https://github.com/SteveVitali/coding-agent-harness-study ；https://macroscope.com/content/how-to-run-coding-agents-in-parallel-in-the-cloud
- 适用边界：只适合互不重叠的批量改动。

### 5.4 云端后台

- 代表：GitHub Copilot cloud agent。IDE agent mode 改本机；云端 agent 在 GitHub Actions 环境里跑。
- 怎么用：从 issue 或 GitHub.com 对话进入。仓库可配自定义指令、MCP、自定义 agent、hooks、Skills。GitHub MCP 和 Playwright MCP 对云端 agent 和代码评审默认开启。指派 issue 的教程路径会开 PR。主动开会话的路径默认不开 PR。
- 优点：不占用本机工作区。默认就能接仓库和浏览器。自定义指令、MCP、hooks、Skills 都写在仓库里，换人还在。
- 缺点：教程写明云端 agent 不能自己合并。会话文档写明默认不开 PR。云端 hooks 只跑仓库 `.github/hooks/` 里的 bash，沙箱非交互、网络受限、任务结束即销毁，且只有一部分事件会触发。把评审建议交给云端 agent 改代码，官方标为 public preview。
- 来源：https://docs.github.com/copilot/concepts/agents/coding-agent/about-coding-agent ；https://docs.github.com/en/copilot/how-tos/copilot-on-github/use-copilot-agents/research-plan-iterate ；https://docs.github.com/en/copilot/tutorials/roll-out-at-scale/enable-developers/integrate-ai-agents ；https://docs.github.com/en/copilot/reference/hooks-reference
- 落地 case：AWS Builder 文用 AgentCore 驱动 Claude Code，看板标签触发，先跑验证命令再按子任务开 PR，文中点名 PR 23、29、37。https://builder.aws.com/content/3D3N36mItBxfGxSpbKdxPvG5NFN/github-issues-to-prs-with-agentcore
- 适用边界：任务边界清楚、验收命令现成时才交给云端。来源没把这句话写成硬条件。

### 5.5 MCP 外接

- 代表：MCP 开放标准。客户端包括 Claude Code、Cursor、Copilot、Continue、Goose。
- 怎么用：把工单、监控、数据库、浏览器接进同一次编码，不要把这些数据贴进对话。GitHub 教程的路径是 Playwright MCP 写场景并在浏览器里跑，GitHub MCP 开 PR。
- 优点：Claude 文档的例子包括从 Jira 实现功能、查 Sentry、按 Figma 改模板、查 PostgreSQL。Copilot 仓库级 MCP 同时作用于云端 agent 和 code review。
- 缺点：教程里的浏览器操作在执行前会向人要授权。公开仓库有 push protection，挡住密钥进入 AI 回复和经 MCP 发出的写操作。
- 来源：https://modelcontextprotocol.io/docs/2026-07-28/getting-started/intro ；https://code.claude.com/docs/en/mcp ；https://docs.github.com/en/copilot/tutorials/roll-out-at-scale/enable-developers/integrate-ai-agents ；https://docs.github.com/copilot/concepts/agents/coding-agent/about-coding-agent
- 适用边界：没有现成服务器时，先不要为了接一个只读页面专门建 MCP。

### 5.6 Hooks

- 代表：Claude Code hooks；Copilot hooks（CLI 与云端）；Codex hooks。
- 怎么用：在生命周期固定点跑命令。Claude 文档中的常见点：`SessionStart` 注入上下文，`PreToolUse` 记录命令，`PostToolUse` 在写入后格式化，`Stop` 做确定性检查，`PostCompact` 在压缩后把关键指令塞回去。判断类规则用 prompt 或 agent hook，不写成必跑命令。
- 优点：文档把 hooks 定义成确定执行，不依赖模型记得要格式化或拦截。
- 缺点：Copilot 云端只认 bash 或 command，配置只来自仓库 `.github/hooks/*.json`，沙箱随任务销毁。Codex 文档要求非托管 hook 先被信任才运行。项目级 hook 在不受信任的项目里不加载。
- 来源：https://code.claude.com/docs/en/hooks-guide ；https://support.claude.com/en/articles/14554000-claude-code-power-user-tips ；https://docs.github.com/en/copilot/reference/hooks-reference ；https://learn.chatgpt.com/docs/hooks
- 适用边界：会随需求变化的业务规则不要写进 hook。

### 5.7 自动评审

- 代表：GitHub Copilot code review。本机提交前还有 Copilot CLI 的 security-review，见接入教程。
- 怎么用：仓库打开自动评审，或对人审之前的 PR 先跑一遍。建议可以点选应用。也可以把建议交给云端 agent，在原分支上再开一个带修复的 PR。
- 优点：评审读取整个仓库上下文，不只有 diff。建议可以几次点击就应用。官方把它放在同事评审之前。
- 缺点：GitHub Actions 不可用时仍会出评审，但没有全仓库上下文和转交云端 agent 这些增强。转交云端 agent 处于 public preview。教程写明云端 agent 不能自己合并。
- 来源：https://docs.github.com/en/copilot/concepts/agent-capabilities/agent-powered-workflows-and-operations/code-review ；https://docs.github.com/en/copilot/tutorials/roll-out-at-scale/enable-developers/integrate-ai-agents
- 适用边界：自动评审不代替人批准合并。

### 5.8 对照案例，不是第 8 种必选模式

Ivy Tendril 把一条 issue 收成固定流水：收件、起草计划、人批计划、在 worktree 执行、验证、人批 diff、再开 PR。人只在计划和 diff 两处出手。写报告时标成产品案例。https://ivy.app/blog/from-github-issue-to-pull-request-with-ivy-tendril

默认映射：小改动留在 Ask 或单次对话；跨多文件用 5.2；互不重叠的批量改动用 5.3；边界清楚的 issue 用 5.4，人批准合并。5.5 接已有系统，5.6 固定格式化和校验，5.7 放在人审之前。

## 6. 评测

| 思路 | 库或榜 | 落地 case | 来源 |
|------|--------|-----------|------|
| 用真实 GitHub issue 测能否修对 | SWE-bench；mini-swe-agent 自带榜单向的运行方式 | mini-swe-agent README 用 SWE-bench Verified 作能力声明 | https://github.com/SWE-agent/mini-swe-agent |
| 源码解剖，明确不打榜 | 2609.00006 | 11 个系统按七个子系统比较，论文声明不排名 | https://arxiv.org/html/2609.00006 |
| 固定模型、只换索引 | 2606.22417 | 用来说明结构索引的收益，不能拿去比 Claude Code 和 Codex 的产品分 | https://arxiv.org/html/2606.22417 |

## 7. 检索时的默认问题

| 用户说法 | 先查 | 报告里必须出现的对比 |
|----------|------|----------------------|
| 知识库怎么做 | §2 | 常驻 Markdown、按需 Skill、符号图、可查询索引。写明 2026-07 审计结论：主流 harness 不用 embedding 扫代码 |
| 流程怎么做 | §3 | OpenSpec、Spec Kit、BMAD 的仪式重量。Kiro 标成 IDE 产品 |
| harness 怎么做 | §4 + §6 的边界段 | 七个子系统里用户关心的那几个；最小循环（mini-swe-agent）对产品级运行时；若问隔离，写上 HAR 与 SteveVitali 的共同缺口 |
| 成熟应用模式 / 怎么用 / 优缺点 / 云端 / 并行 / MCP | §5 | 按 5.1 到 5.7 写怎么用、优点、缺点、来源。云端写清「指派 issue 会开 PR」和「主动开会话默认不开 PR」。不要把 5.8 写成必选模式 |
| 全部主流方式 | §1 到 §5 | 四层各至少 3 行，再给一条默认建议，不要输出单一冠军 |
