---
name: "feishu-cli"
description: "Installs, configures, and uses Feishu/Lark CLI (lark-cli) to let AI operate Feishu docs, messages, Base tables, calendar, email, approvals, minutes, etc. Invoke when user asks to install Feishu CLI, create cloud docs in Feishu, send Feishu messages, read/write Feishu Base, manage calendar/meetings, or integrate AI workflows with Feishu."
---

# Feishu CLI (飞书 CLI / Lark CLI) Skill

飞书官方开源 CLI（`@larksuite/cli`，Go + npm 分发，MIT），把飞书 15+ 业务域的能力以命令行形式开放给 AI Agent
和人类使用。安装后，AI 可以直接在你的飞书空间里**真正做事**——写文档、发消息、读多维表格、建会议、发邮件——而不是只给建议。

> 官方入口：https://www.feishu.cn/feishu-cli ｜ GitHub：https://github.com/larksuite/cli

## 1. 何时触发本 Skill

当用户（或对话历史）出现以下任一需求时，立即使用本 Skill：

- 安装 / 升级 / 卸载 / 授权飞书 CLI
- 「帮我在飞书云文档里写一篇 XXX」「把这份方案同步到飞书」
- 「发个飞书消息给 XXX」「把这个群聊纪要整理下」
- 读写飞书**多维表格（Base）**、电子表格、幻灯片、画板
- 会议 / 妙记（Minutes）：查日程、建会议、读逐字稿、抽决策和待办
- 邮件、审批、任务（Task）、OKR、考勤查询
- 跨业务域的**智能搜索**（Search）、通讯录、云空间（Drive）权限管理
- 把 AI Agent 工作流**落到飞书里**——例如写代码后自动把 release note 发飞书群、把 bug list 同步到 Base、把周报写入飞书文档

> **与 local-deployer / knowledge-aware 的关系**：本 Skill 不冲突。开发相关仍用 code skill；只是当目标产物或协作入口是「飞书」时，走本 Skill。

## 2. 安装 & 授权（一步到位式）

### 2.1 一行安装（推荐，macOS / Linux / Windows 通用）

```bash
npx @larksuite/cli@latest install
```

安装向导会同时完成：① CLI 二进制下载到本地 ② 在飞书开放平台创建一个自建应用 ③ 引导你用飞书扫码授权
（用户身份 + 应用身份双支持）。

### 2.2 升级 / 卸载

```bash
lark-cli update                     # 升级到最新版（官方每周有新能力）
lark-cli --version                  # 查看当前版本
npx @larksuite/cli@latest uninstall # 卸载
```

### 2.3 验证安装成功

```bash
lark-cli --help | head -30
lark-cli im +messages-search --query "测试"  # 搜一条消息，能正常返回即授权 OK
```

### 2.4 常见安装失败

| 现象 | 处理 |
|------|------|
| `npx: command not found` | 先装 Node.js ≥ 18，推荐 node v20 LTS |
| 扫码后一直转圈 | 确认飞书账号在目标企业；或 `lark-cli auth logout` 再重新扫码 |
| 企业管理员拦截自建应用安装 | 走企业管理员授权流程，CLI 安装时有提示 |
| 命令找不到 `lark-cli` | `export PATH="$PATH:$HOME/.lark-cli/bin"` 加到 .zshrc |

## 3. 完整能力清单（15 业务域，对照官方 2026.05 首月星破万公告 + 2026.08 Changelog）

### 3.1 IM 消息与群聊（`lark-cli im`）

| 能力 | 命令示例 | 常用场景 |
|------|---------|---------|
| 搜索消息 / 群聊 | `lark-cli im +messages-search --query "XX"` | 找历史讨论 |
| 发送消息（用户身份） | `lark-cli im +message-send --receive-id user:ou_xxx --text "..."` | AI 替你发消息 |
| 群管理：建群 / 拉人 / 踢人 / 改名 | `lark-cli im +chat-create --name "XX"` | 建群拉协作 |
| 批量查消息已读 | `lark-cli im +messages-read-status --message-id m1,m2...(≤50)` | 看谁没读周报 |
| 查一条消息的已读用户 | `lark-cli im +message-read-users --message-id m1` | 通知前确认 |
| 消息表情回应 | `lark-cli im +reaction-create` | 自动点赞 |
| 实时消息监听（事件） | `lark-cli events watch im.message.receive_v1` | 有人发立刻响应 |

### 3.2 云文档 Docs（`lark-cli docs` / `lark-cli doc`）

| 能力 | 命令示例 |
|------|---------|
| 创建文档 + 写正文 | `lark-cli docs +create --title "XX" --content "### 正文..."` |
| 读取正文（含可见评论） | `lark-cli docs +fetch --document-token doccn_xxx --with-comments` |
| 连续替换/删除一大段 block（2026.08 新） | `lark-cli docs +update --command block_replace --start-block-id B1 --end-block-id B20 --content "新正文..."` |
| Markdown → 云文档自动排版 | 传 Markdown 文件，CLI 自动识别标题/列表/表格/代码块/图片 |
| 评论协作（读+写） | `lark-cli drive +list-comments --token doccn_xxx` |

### 3.3 幻灯片 Slides（`lark-cli slides`）

| 能力 | 说明 |
|------|------|
| 42 套官方模板 → 一键生成 PPT | `slides +create-from-template --template-token xxx` |
| 单页精确更新元素 + 自动上传本地图（2026.08 新） | `slides +update-slide --xml "<p:sp>...@./chart.png</p:sp>"`（`@本地路径` → 自动上传再回写） |
| 导入 Office PPT 再编辑 | 支持原生 / 导入的双模式 |

### 3.4 电子表格 Sheets（`lark-cli sheets` / `sheet`）

- 单元格读写、增删行列、合并拆分、查找替换、样式
- 下拉选项批量管理、批量保护范围、命名范围
- 读写 10 万行数据仍保持稳定（内部做了 token 消耗优化）

### 3.5 多维表格 Base（`lark-cli base`）——最常用

| 能力 | 命令示例（2026.08 新增强调 ↑） |
|------|---------------------------|
| 建表 / 增删字段 | `base +app-create`、`base +field-create` |
| 批量写入/更新/删除记录 | `base +records-batch-create/update/delete` |
| 增删改查：按视图过滤 | `base +records-list --view-id viwxxx --filter "status=1"` |
| **模板中心检索&新建↑** | `base +template-search --keyword "项目管理"` → `base +base-copy --template-token bltxxx` |
| **表单分享设置↑** | `base +form-share-get / update`（开/关匿名提交、登录要求、分享范围） |
| **仪表盘分享设置↑** | `base +dashboard-share-get / update`（开关数据来源显示、智能分析） |
| **按钮字段绑工作流↑** | `base +button-rule-bind / get / unbind`（工作流启停独立管理） |
| **仪表盘精确网格布局↑** | `base +dashboard-block-create --position x,y,w,h --format-number` |
| **表单复用已有字段↑** | `base +form-questions-create --reuse-field-id fldxxx` |
| Markdown/JSON 导出 | 把一张表 → 结构化 Markdown，直接给 AI 当上下文 |

### 3.6 画板 Whiteboard / 流程图（`lark-cli whiteboard`）

- 生成可编辑的架构图、流程图、时序图
- 导入 / 导出 Mermaid、PlantUML、图片 PNG/SVG

### 3.7 日历 Calendar（`lark-cli calendar`）

| 能力 | 命令示例 |
|------|---------|
| 今日 / 指定日程视图 | `calendar +agenda --start ... --end ...` |
| 跨多人查空闲时段推荐 | `calendar +free-busy --attendees user:A,user:B` |
| 建/改/删日程 | `calendar +create --summary "周会" --attendees user:A --start T0900` |
| 搜索空闲会议室 | `calendar +rooms-search --capacity 8` |
| 日程分享链接 / RSVP 回复 | `calendar +event-share`、`calendar +rsvp-reply` |

### 3.8 妙记 Minutes（`lark-cli minutes`）

| 能力 | 说明 |
|------|------|
| 读逐字稿、抽决策/待办/章节/关键词 | `minutes +detail --minute-token xxx --with-summary --with-to-dos` |
| **任意音视频 → 转妙记格式** | 录音笔、Zoom、手机录制的 mp3/mp4 直接喂进去 |
| 多纪要汇总成周报 | `minutes +batch-summary` |
| 下载音视频文件 | `minutes +media-download` |

> 权限分层（2026.08 新）：读标题/关联纪要用基础权限；请求 summary/逐字稿/章节时才额外检查产物权限，避免误报无权限。

### 3.9 会议统一入口（`lark-cli skills read lark-meeting`，2026.08 新）

一个入口自动区分：
- 进行中会议 / 历史会议 / 智能纪要 / 妙记
- 根据已有 token 自动走对应命令，不用再手动判断走 calendar 还是 minutes

### 3.10 邮件 Mail（`lark-cli mail`）

- 扫描未读 → 分类摘要
- 起草回复、支持本地图片引用（`@./图.jpg` → 自动上传为附件/内嵌图）
- 带日历邀请、定时发送（周报场景）、24h 撤回
- 管理签名、别名身份发送、收信规则
- 实时监听新邮件 → 触发 AI 处理

### 3.11 审批 Approval（`lark-cli approval`，2026 新增）

| 能力 | 命令 |
|------|------|
| 发起审批实例 | `approval instances create` |
| 查询审批 | `approval approvals get / search`、`approval instances get / search` |
| 六种处理：同意 / 拒绝 / 转交 / 撤回 / 抄送 / 催办 | `approval instances approve/reject/transfer/...` |
| 加签、退回 | 对应子命令 |

> **设计亮点**：Agent 能走完整审批链路——发起→查询→处理，不用人手动开飞书填表单。

### 3.12 任务 Task / OKR / 考勤

- Task：建任务、指派、设截止、打标签、批量移动到我的列表
- OKR：查询 OKR、对齐进度、写进展（适合周报自动同步）
- 考勤：查我的出勤、剩余年假、加班时长（受企业权限控制）

### 3.13 智能搜索 Search（跨业务域）

`lark-cli search +global --query "XX"` 一次搜：
消息 / 文档 / 表格 / 多维表格 / 邮件 / 日历 / 知识库 / 云空间文件

比飞书 App 顶部搜索更适合 AI——直接返回可 machine-readable 的 token + url。

### 3.14 云空间 Drive + 知识库 Wiki

- 文件上传下载、批量移动、打标签
- 权限管理：给谁（user/chat/department）开什么权限（view/edit/admin）
- 评论：列评论、回评论、解决评论
- 知识库 Wiki：查空间列表、读节点、建节点、节点迁移

### 3.15 通讯录 Contact + 事件总线 Events

- 通讯录：搜人 / 查部门 / 查用户详情
- 事件：`lark-cli events watch <event_type>` 实时监听消息 / 文档变更 / 审批通过等 → 触发你的工作流

### 3.16 妙搭应用缓存（apps +cache-clear，2026.08 新）

清理前先 dry run 预览：
```bash
lark-cli apps +cache-clear --app-id cli_xxx --environment prod --dry-run   # 预览
lark-cli apps +cache-clear --app-id cli_xxx --environment prod --yes       # 真清
```

## 4. 基于对你的了解，推荐先从这 5 个场景开始

**用户画像（来自本项目 Trae 对话记忆）**：
- 日常工作流：写 Go 后端 + React 前端（跨栈开发）；频繁在 Trae IDE 里开发、调试、启动本地前后端、写技术文档（doc/rd/knowledge 多套）
- 文档偏好：高度结构化知识库、索引文件命名要求严格（`目录-文件名` 用 `-` 连接）；代码改动前读知识库，改完输出「知识库同步清单」等用户确认再更新
- 最近项目：`futty_golang` snow 后端 + Snow World 前端，刚刚完成：
  - RD004 本地图片元信息（local_picture_metadata 表 + get_picture_list / import_picture_metadata 接口 + Material 前端页面）
  - 并完成了 4665 张图片从 `/Users/sweetie/Pictures/pic` 导入
- 频繁做的事：写 RD 技术文档 → 写代码 → 修复 & 验证 → 同步知识库 → 重启服务 → 导入素材 → 查看素材

因此推荐从这 5 个场景切入（立刻带来收益，学习成本最低）：

### 🎯 场景 1：把代码开发阶段的「知识库同步」结果，自动写进飞书云文档

**为什么适合你**：你现在每次改动后都走「输出知识库同步清单 → 等你确认 → 更新 doc/knowledge/... md 文件」的流程。
再加一步：**把 RD 文档、Release Note、本周 Bug 修复清单也同步到飞书云文档** —— 方便非技术同事阅读 / 评论 / @ 协作。

```bash
# 例：把 doc/rd/data-display/RD003-local-picture-metadata/requirement.md → 飞书云文档
cat doc/rd/data-display/RD003-local-picture-metadata/requirement.md | \
  lark-cli docs +create --title "RD004 本地图片元信息管理 - 技术方案" --markdown
# 返回文档链接：https://xxx.feishu.cn/docx/xxxxx
```

**进阶**：每次 `TodoWrite` 打「completed」时自动把 summary 追加到飞书周会文档。

### 🎯 场景 2：把 Base（多维表格）当「项目素材管理后台」用

**为什么适合你**：刚完成 4665 张图片导入 MySQL，但这只是给前端用的。如果再加一张「飞书多维表格」，**你就能在飞书里直接浏览、过滤、打标签、甚至让同事审核图片素材** —— 不用再写管理后台。

1. **创建 Base**：`lark-cli base +app-create --name "Snow 图片素材管理"`
2. **建字段**（和你的 MySQL 列对齐）：
   - 文件名 / 扩展名 / MIME / 大小(MB) / 宽 / 高 / MD5 / 访问链接（URL） / 目录 / 标签（多选） / 审核状态（单选：未审/通过/驳回）
3. **把 MySQL 4665 行同步进 Base**（100 行/批）：
   ```bash
   # 先从自己后端接口拉数据（或直接 SQL）
   curl -s 'http://localhost:8882/snow/get_picture_list?page_size=500&page=1' > p1.json
   # 写一个 5 行的小脚本把 json → base +records-batch-create，跑 10 次同步完 4665 条
   ```
4. **建表单**：让同事在飞书里上传新图 → 点「审核通过」按钮字段 → 按钮绑定工作流（2026.08 新能力）自动调用你后端的 `import_picture_metadata` 接口入库。

> 2026.08 更新的「模板中心搜索」「按钮字段绑工作流」「仪表盘精确网格布局」这三项就是为这个场景准备的。

### 🎯 场景 3：会议（妙记）→ 直接生成你的技术文档草稿

**为什么适合你**：如果有产品评审 / 技术方案会，**不用再人肉记纪要**。飞书开完会妙记自动生成，CLI 直接读：

```bash
# 1. 让 CLI 找最近这个会的妙记
lark-cli minutes +search --from "2026-08-20T00:00:00+08:00" --keyword "素材"
# 2. 读决策 + 待办
lark-cli minutes +detail --minute-token minxxxxx \
  --with-summary --with-to-dos --with-keywords --with-chapters
# 3. 直接把这结构化结果 → 喂给 Trae → 自动生成 RD 文档的 §1 背景 §2 需求 §3 功能列表
```

### 🎯 场景 4：开发服务的日常「通知机器人」用 IM + Mail + Calendar

**为什么适合你**：你现在每次要手动执行「启动 → 验证 → 再告诉自己 / 告诉同事好没好」。完全可以交给 CLI。

- **发版本通知**：每次 release 后用你的身份（不是机器人头像）往项目群发一条：
  ```bash
  lark-cli im +message-send \
    --receive-id chat:oc_xxxx \
    --text "✅ RD004 图片导入已完成，4665 条入库，http://127.0.0.1:5173/material 可查看" \
    --resource-card true
  ```
- **邮件带日历邀请**：每周四下午 4 点自动发周报邮件 + 把 4:00-4:30 的 review 会加到日历
- **监听消息**：有人在群里发「服务挂了」 → 自动触发 local-deployer 重启流程

### 🎯 场景 5：知识库的「跨域搜索」用 lark-cli Search，一次搞定代码 + 飞书文档

**为什么适合你**：你现在读 doc/knowledge/xxx.md 前先本地搜。当文档开始大量进飞书云文档后，用 CLI 跨业务域搜一次拿到全部 token/url：

```bash
lark-cli search +global --query "RD004 本地图片 access_url" --with-params doc,sheets,base,wiki
```

返回的每个结果都有 doc token 和 url，AI 接下来可以直接 `lark-cli docs +fetch` 把正文拿进来当上下文。

## 5. 与 AI Agent 协作的典型 3 步（推荐固化为个人工作流）

```
① 你在 Trae 里说："把本次 futty_golang RD004 开发过程同步到飞书"
   ↓
② Skill（本文件）被触发，AI 自动：
   a. 读本地 doc/rd/RD004/requirement.md
   b. lark-cli docs +create → 云文档写入正文
   c. 从 MySQL /snow/get_picture_list 拿 4665 行 → lark-cli base +records-batch-create → 多维表格
   d. lark-cli im +message-send → 发群里通知同事
   ↓
③ 你拿到：一个云文档链接 + 一个多维表格链接 + 一条消息回执
```

## 6. 安全与隐私设计（给你放心用的依据）

飞书 CLI 安全层要点：
1. **双身份切换**：用户身份（发件人显示你本人） vs 应用身份（机器人），每命令都能指定
2. **权限最小化**：授权时引导你按需勾选；像妙记逐字稿这种敏感数据，**只读标题时不申请产物权限**（2026.08 更新）
3. **dry run 模式**：`apps +cache-clear --dry-run` 这类破坏性命令都有 dry run 再确认
4. **企业管理员可控**：企业后台能看到 CLI 应用做了哪些操作；不合规的自建应用可以一键停用
5. **MIT 开源可审计**：所有逻辑都在 GitHub larksuite/cli 上，代码可以自己读

## 7. 命令速查表（高频 20 条）

```bash
# ===== 安装 / 配置 =====
npx @larksuite/cli@latest install       # 全新安装
lark-cli update                          # 升级
lark-cli auth login                      # 扫码再授权

# ===== IM =====
lark-cli im +messages-search --query "素材"
lark-cli im +message-send --receive-id user:ou_xxx --text "Hello"

# ===== Docs =====
lark-cli docs +create --title "周报" --markdown < weekly.md
lark-cli docs +fetch --document-token doccn_xxx --with-comments
lark-cli docs +update --command block_replace --start-block-id B1 --end-block-id B5 --content "新段落..."

# ===== Base =====
lark-cli base +app-create --name "素材表"
lark-cli base +records-list --app-token bia_xxx --table-id tblxxx --page-size 100
lark-cli base +records-batch-create --app-token bia_xxx --table-id tblxxx --file ./rows.json
lark-cli base +template-search --keyword "项目管理"

# ===== Calendar =====
lark-cli calendar +agenda
lark-cli calendar +create --summary "评审" --start 2026-08-28T15:00:00+08:00 --attendees user:A

# ===== Minutes =====
lark-cli minutes +detail --minute-token min_xxx --with-summary --with-to-dos --with-keywords

# ===== Mail =====
lark-cli mail +list --folder inbox --unread-only
lark-cli mail +send --to a@b.com --subject "周报" --body-file ./weekly.md

# ===== Approvals =====
lark-cli approval instances search --status PENDING
lark-cli approval instances approve --instance-id xxx --comment "同意"

# ===== Search =====
lark-cli search +global --query "RD004"
```

## 8. 参考 & 链接

- 飞书 CLI 官方入口：https://www.feishu.cn/feishu-cli
- 开源仓库（MIT）：https://github.com/larksuite/cli
- 入门介绍文：https://www.feishu.cn/content/article/7623291503305083853
- 能力全集（首月 100+）：https://www.feishu.cn/content/article/7639216802341375162
- 每周更新（Changelog）：https://open.larkoffice.com/changelog?lang=zh-CN
- OpenClaw 集成指引（如以后转）：官方 docs 搜索 `set-up-lark-cli-for-ai-agents-in-openclaw_hermes`

## 2. 前置检查清单

- [ ] 读取相关知识库文档
- [ ] 确认目标路径与权限

