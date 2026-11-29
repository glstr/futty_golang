# 飞书 CLI 能力入门 & 我的上手推荐

> **文档类型**：工具入门（面向 Trae / Futty Golang 项目开发者）
> **最后更新**：2026-08-27
> **来源**：飞书官方开源 CLI（[feishu.cn/feishu-cli](https://www.feishu.cn/feishu-cli)、[GitHub larksuite/cli](https://github.com/larksuite/cli)，MIT 协议）+ 本项目 Trae 对话记忆中的用户画像
> **一键转飞书云文档**（安装 lark-cli 并授权后执行）：
> ```bash
> cat doc/knowledge/main/tools-feishu-cli-intro.md \
>   | lark-cli docs +create \
>        --title "飞书 CLI 能力入门 & 我的上手推荐" \
>        --markdown
> ```

---

## 0. TL;DR（一句话结论）

飞书 CLI = **把飞书 15+ 业务域的能力，以命令行的形式开放给 AI Agent / 你本人调用**。装上之后你在 Trae 里说一句"把本次 RD004 开发记录同步到飞书"，AI 就真的替你写完文档、建好多维表格、发消息通知同事，不再只是给建议。

---

## 1. 飞书 CLI 是什么（给未来的自己速查）

| 维度 | 说明 |
|------|------|
| **发布方** | 飞书官方，Go 语言开发，MIT 完全开源 |
| **分发形式** | npm 包 `@larksuite/cli`，一行 `npx` 安装完成；同时可执行二进制落到本地 |
| **安装即完成** | ① CLI 下载 ② 自动创建一个飞书自建应用 ③ 飞书扫码授权（用户身份 + 应用身份双支持） |
| **能力覆盖** | 15 个业务域（见 §2），每周更新（8 月更新：Base 模板中心 / 按钮绑工作流 / 已读查询 / 连续 block 编辑 / 审批完整链路…） |
| **安全设计** | 权限最小化、双身份切换、dry run 确认、企业后台可审计、MIT 开源可审计 |
| **和 Trae 的关系** | 本项目 `.trae/skills/feishu-cli/` 已创建 Skill，下一次对话你说"写飞书文档"会自动触发该 Skill 跑命令 |

---

## 2. 飞书 CLI 完整能力清单（15 业务域 + 每周更新）

> 高亮 **你最值得先用的 5 个**：**IM / Docs / Base / Minutes / Search**

### 2.1 IM 消息与群聊 `lark-cli im` — 让 AI 用你本人的身份发消息

- **搜索消息 / 群聊**：`lark-cli im +messages-search --query "素材"` — 把历史讨论直接当上下文喂给 AI
- **发送消息（用户身份！不是机器人头像）**：文字 / 图片 / 文件 / 录音 / 视频
- **群管理**：建群（群主直接是你）/ 拉人 / 踢人 / 改名 / 改群描述
- **查已读**：单条消息查谁读过；最多 50 条批量查当前用户已读状态（2026.08 新）
- **表情回应 + 实时监听**：自动点赞；有人发消息立刻触发后续动作（事件总线 Events）

### 2.2 云文档 Docs `lark-cli docs` — Markdown 直接变云文档

- **创建 + 写正文**：Markdown 文件直接喂（代码块、表格、列表、图片全识别排版）
- **读取正文 + 可见评论**：`+fetch --with-comments` 把未解决评论也带进来（2026.08 新）
- **连续 block 替换 / 删除**：一个命令改一大段（写 RD 文档改章节不再逐块改）（2026.08 新）
- **评论协作**：全量读评论 / 回评论 / 解决评论

### 2.3 幻灯片 Slides `lark-cli slides`

- 42 套官方模板一键生成 PPT
- 单页精确更新元素；XML 里写 `@./图.jpg` 会自动上传本地图片再回写页面（2026.08 新）
- 导入 Office PPT 之后仍然可编辑

### 2.4 电子表格 Sheets `lark-cli sheets`

- 单元格读写、增删行列、合并拆分、查找替换、样式
- 下拉选项批量管理、命名范围、批量保护范围
- 10 万行仍稳定（内部做了 token 消耗优化，比纯 API 省很多）

### 2.5 多维表格 Base `lark-cli base` ⭐（最值得先上手）

> Base 是飞书最像「低代码后台」的产品。对你现在做 Snow 项目来说，用它当"素材管理后台"比你自己写一个管理页省 90% 时间。

- **建表 / 增删字段 / CRUD / 批量写入 / 批量更新 / 批量删除**
- **按视图过滤查记录**：`+records-list --view-id viwxxx --filter "status=1"`
- **模板中心检索 → 一键创建副本**（2026.08 新）：搜"项目管理 / 素材库 / Bug list"直接用现成模板
- **表单分享设置**（2026.08 新）：开关匿名提交 / 登录要求 / 分享范围
- **仪表盘分享设置**（2026.08 新）：开关数据来源显示 / 智能分析
- **按钮字段绑工作流**（2026.08 新）：按钮点一下就触发你的后端 import_picture_metadata
- **仪表盘精确 12 列网格布局 + 数字格式**（2026.08 新）
- **表单复用已有字段**（2026.08 新）：避免重复建"素材审核状态"这种字段

### 2.6 画板 Whiteboard — 架构图 / 流程图

- 生成可编辑架构图、流程图、时序图
- Mermaid / PlantUML 双向转；导出 PNG / SVG

### 2.7 日历 Calendar `lark-cli calendar`

- `+agenda` 今日/指定日期日程视图
- 跨多人查空闲时段、推荐开会时间
- 建/改/删日程、邀请参会人、生成分享链接
- 搜索空闲会议室（容量、设施、层级精准匹配）
- RSVP 回复

### 2.8 妙记 Minutes `lark-cli minutes` ⭐

> 开会一小时，回头发现纪要已经写好 + 待办已经建 Task。

- 读逐字稿 → 自动抽 **决策 / 待办 / 章节 / 关键词 / 摘要**
- **任意音视频 → 转妙记格式**：录音笔 mp3、Zoom mp4、手机录的视频都能喂
- 多纪要一键汇总成周报
- 下载音视频文件
- 🔐 2026.08 新权限分层：读标题/关联纪要用基础权限；只在请求逐字稿/摘要时才检查产物读取权限（不再误报"无权限"）

### 2.9 统一会议入口 `skills read lark-meeting`（2026.08 新）

一个入口自动区分：
- 进行中会议 / 历史会议 / 智能纪要 / 妙记
- 根据已有 token 自动走对应命令，不用再手动判断走 calendar 还是 minutes

### 2.10 邮件 Mail `lark-cli mail`

- 扫描未读邮件 → 分类摘要（不再需要手动一封封翻）
- 起草回复、支持 `@./本地图.jpg` 自动上传为附件或内嵌图
- 带日历邀请、定时发送（周报/月报场景）、24h 撤回
- 管理签名、别名身份发送、收信规则
- 实时监听新邮件 → 触发 AI 处理

### 2.11 审批 Approval（2026 完整链路新增） ⭐

AI 终于能走**完整审批流程**了，不用再切飞书手动填：

- `approval instances create`：AI 直接发起一个审批实例
- 查审批定义 / 查审批实例 / 批量搜索
- **6 种处理**：同意 / 拒绝 / 转交 / 撤回 / 抄送 / 催办
- 加签、退回（对应子命令）

### 2.12 Task / OKR / 考勤

- **Task**：建任务、指派、设截止、打标签、批量移动到「我的列表」
- **OKR**：查询 OKR、对齐进度、写进展（周报自动同步）
- **考勤**：查我的出勤、剩余年假、加班时长（受企业权限控制）

### 2.13 智能搜索 Search（跨业务域）⭐

一次搜 8 大类：消息 / 文档 / 表格 / 多维表格 / 邮件 / 日历 / 知识库 / 云空间文件

> 比飞书 App 顶部搜索更适合 AI：直接返回 machine-readable 的 doc token + url，
> 后续可以继续 `lark-cli docs +fetch` 把正文拿进来当上下文。

### 2.14 云空间 Drive + 知识库 Wiki

- 文件上传下载、批量移动、打标签
- 权限管理：给谁（用户 / 群 / 部门）开什么权限（view / edit / admin）
- 评论 CRUD
- 知识库 Wiki：查空间列表 / 读节点 / 建节点 / 节点迁移

### 2.15 通讯录 Contact + 事件总线 Events

- 通讯录：搜人 / 查部门 / 查用户详情
- 事件：`events watch <event_type>` 实时监听「消息接收 / 文档变更 / 审批通过 / 新邮件…」→ 触发你的工作流
- 妙搭应用 `apps +cache-clear --dry-run` 预览确认再清（2026.08 新）

---

## 3. 基于对你的了解，推荐先从这 5 个场景开始

**你的用户画像（来自本项目 Trae 记忆）**：

- **日常工作流**：写 Go 后端 + React 前端（跨栈）；频繁在 Trae 里调试、启动本地前后端、写多套结构化技术文档（`doc/rd/` RD 文档、`doc/knowledge/` 知识库、`doc/knowledge/domain/` 领域文档）
- **文档偏好**：高度结构化知识库，索引文件命名严格遵循「目录-子路径-文件名.md」；代码改动前先读 doc/；改完必须「输出知识库同步清单 → 等你确认 → 才去更新文档」
- **最近项目核心产物**：
  - RD004 本地图片元信息：`local_picture_metadata` 表（20 列）、`GET /snow/get_picture_list`、`POST /snow/import_picture_metadata`
  - 已导入 4665 张图（其中 4659 张来自 `/Users/sweetie/Pictures/pic`）
  - 前端「素材展示」页：Vite 5173 / Material.tsx 已对接 get_picture_list 真实接口
- **你在 Trae 高频做的事**：写 RD → 写代码 → 修复验证 → 同步知识库 → 启动服务 → 导入素材 → 查看素材

### 🎯 场景 1：知识库同步结果 → 直接写进飞书云文档

**为什么适合你**：你现在的流程是「AI 输出同步清单 → 等你确认 → 更新本地 doc/knowledge/*.md」。
加一步就能让**非技术同事也能看 / 评论 / @**：AI 把同一份内容写成飞书云文档。

```bash
# 例：把 RD004 技术方案同步到飞书
cat doc/rd/RD003-local-picture-metadata/requirement.md \
  | lark-cli docs +create \
      --title "RD004 本地图片元信息管理 · 技术方案" --markdown
```

**进阶**：每次知识库条目 completed，AI 自动把 summary **追加**到周会飞书文档 block。

### 🎯 场景 2：飞书 Base 当「Snow 素材管理后台」⭐（立刻能带来收益）

**为什么适合你**：你刚把 4665 张图导入 MySQL，目前只有前端「素材展示」页一个入口，还没有**审核 / 标签 / 搜索 / 仪表盘 / 让同事上传**的能力——写一个管理页面要几天，用 Base 几分钟搞定。

#### 4 步落地

1. **建 Base**：
   ```bash
   lark-cli base +app-create --name "Snow 图片素材管理"
   ```
2. **建字段**（完全对齐你 MySQL 的 20 列）：
   - `filename` 文本、`ext` 单选、`mime_type` 文本、`size_bytes` 数字、`width` / `height` 数字、`md5` 文本、`file_path` / `file_path_abs` 长文本、`access_url` URL、`address_info` 文本、`latitude` / `longitude` 数字、`status` 单选、`mtime_ms` 日期时间、`created_at` / `updated_at` 创建时间、`remark` 长文本
   - 你可以额外加 3 个协作字段：**标签（多选）**、**审核状态（单选：未审 / 通过 / 驳回）**、**审核人（成员）**
3. **把 MySQL 4665 行同步进 Base**（100 行/批，约 47 批 1 分钟完成）：
   ```bash
   # 你后端接口直接 get_picture_list page_size=500 → base +records-batch-create
   # 脚本 10 行，下一次对话只要你说"把 4665 条同步到 Base"我就直接写
   ```
4. **按钮字段绑工作流（2026.08 新）**：在 Base 里点一下 `[重新入库]` 按钮，就自动调用 `POST /snow/import_picture_metadata` 把该条再走一次导入流程（`force_rescan=true`）

> 2026.08 刚更新的 5 条 Base 新能力（模板检索 / 表单分享 / 仪表盘分享 / 按钮绑工作流 / 精确布局），全是为这个场景设计的。

### 🎯 场景 3：会议妙记 → 直接生成 RD 文档初稿

**为什么适合你**：下一次如果有产品评审 / RD005 技术方案会，开完会 AI 不用你说就能给你一份结构化的文档初稿。

```bash
# Step 1：找最近一周包含「素材」「项目」关键词的妙记
lark-cli minutes +search \
  --from "2026-08-20T00:00:00+08:00" \
  --keyword "素材 OR Snow OR 元信息"
# Step 2：拿 minute-token 抽 决策 / 待办 / 章节 / 关键词
lark-cli minutes +detail --minute-token min_xxx \
  --with-summary --with-to-dos --with-keywords --with-chapters
# Step 3：把结果喂给 Trae，AI 直接生成 RD §1 背景 §2 需求 §3 功能列表 §4 非功能 §5 接口设计
```

### 🎯 场景 4：开发服务日常通知，用 IM + Mail + Calendar

**为什么适合你**：你现在每次"启动服务 → 导入素材 → 验证"，OK 之后要自己告诉自己或同事。让 AI 替你通知：

```bash
# 每次完成一个 RD 阶段，AI 自动发一条（你的身份，不是机器人）
lark-cli im +message-send \
  --receive-id chat:oc_xxxxxxxxxx \
  --text "✅ RD004 图片导入完成 · 4665 条入库
前端素材页：http://127.0.0.1:5173/material
后端接口：  http://localhost:8882/snow/get_picture_list
MySQL 行：  4665 (6 张 data/picture + 4659 张 /Users/sweetie/Pictures/pic)" \
  --resource-card true

# 周四下午 4 点自动：发周报邮件 + 把 review 会塞到日历里（Mail + Calendar 两条命令）
```

**进阶（事件监听）**：有人在群里发"服务挂了 / 图片不显示" → 自动触发 `local-deployer` Skill 清理端口重启 snow → 重启完成后把健康检查结果回一条消息到群里。

### 🎯 场景 5：跨域搜索（代码 + 飞书文档）一次搞定

**为什么适合你**：你现在做"知识库同步"前会先在本地 doc/knowledge/ 里搜。以后文档一部分在本地 md，一部分在飞书云文档 / Base，用一次 Search 全部拿回来：

```bash
lark-cli search +global \
  --query "RD004 access_url 静态文件路径" \
  --with-params doc,sheets,base,wiki
```

返回结果每条都带 doc token + url。AI 接下来可以直接 `lark-cli docs +fetch --document-token doccn_xxx` 把正文读进上下文，和你本地 md 合并分析。

---

## 4. 推荐上手顺序（从 0 到用起来）

| 阶段 | 时间 | 做什么 | 对应场景 |
|------|-----|--------|---------|
| Step 0 | 5 分钟 | 终端里执行 `npx @larksuite/cli@latest install` → 扫码授权（见 §5 命令直接复制） | 安装 |
| Step 1 | 10 分钟 | 场景 1：把 RD004 requirement.md → 一篇飞书云文档（§3.1 命令） | Docs 熟悉 |
| Step 2 | 30 分钟 | 场景 2：建「Snow 素材管理」Base + 同步 4665 行（下一次 Trae 对话说一句我就帮你写脚本跑） | Base 熟悉 |
| Step 3 | 10 分钟 | 场景 4：给自己发一条"测试消息"验证 IM 授权 + 发送正常 | IM 熟悉 |
| Step 4 | 下次开会后 | 场景 3：妙记 → RD 初稿 | Minutes 熟悉 |
| Step 5 | 日常 | 场景 5：Search 跨域搜，场景 4 监听 | 进阶 |

---

## 5. 高频命令速查表（可直接复制跑）

```bash
# ===== 安装 / 升级 / 授权 =====
npx @larksuite/cli@latest install          # 全新安装（自动建应用 + 扫码）
lark-cli update                               # 升级到最新（每周都有新能力）
lark-cli auth login                           # 重新扫码
lark-cli auth logout && lark-cli auth login   # 授权不对时先 logout 再扫码

# ===== IM =====
lark-cli im +messages-search --query "素材"
lark-cli im +message-send --receive-id user:ou_xxx --text "Hello from Trae"

# ===== Docs =====
lark-cli docs +create --title "RD005 素材审核后台方案" \
  --markdown < local-plan.md
lark-cli docs +fetch --document-token doccn_xxx --with-comments > local-draft.md
lark-cli docs +update --command block_replace \
  --start-block-id B1 --end-block-id B20 --content "### 新章节
  替换这一段正文..."

# ===== Base =====
lark-cli base +app-create --name "Snow 图片素材管理"
lark-cli base +records-list --app-token bia_xxx --table-id tblxxx \
  --page-size 100 --filter "status=1"
lark-cli base +records-batch-create --app-token bia_xxx --table-id tblxxx \
  --file ./picture-rows.json
lark-cli base +template-search --keyword "项目管理"

# ===== Calendar =====
lark-cli calendar +agenda
lark-cli calendar +create --summary "RD005 评审" \
  --start 2026-08-30T15:00:00+08:00 --end 2026-08-30T16:00:00+08:00 \
  --attendees user:A

# ===== Minutes =====
lark-cli minutes +search --from "2026-08-20T00:00:00+08:00" --keyword "素材"
lark-cli minutes +detail --minute-token min_xxx \
  --with-summary --with-to-dos --with-keywords --with-chapters

# ===== Mail =====
lark-cli mail +list --folder inbox --unread-only
lark-cli mail +send --to a@example.com --subject "RD004 进度周报" \
  --body-file ./weekly-report.md

# ===== Approvals =====
lark-cli approval instances search --status PENDING
lark-cli approval instances approve --instance-id xxx --comment "数据正常，同意"

# ===== Search =====
lark-cli search +global --query "RD004 access_url" --with-params doc,sheets,base,wiki
```

---

## 6. 安全与隐私设计（放心用的依据）

1. **双身份切换**：用户身份（发件人显示你本人） vs 应用身份（机器人），每命令可指定
2. **权限最小化**：授权时引导按需勾选；妙记逐字稿等敏感数据采用权限分层（2026.08 更新）
3. **dry run 双重确认**：`apps +cache-clear --dry-run`、删除类命令先预览
4. **企业管理员可控**：企业后台能看到 CLI 自建应用做了什么操作；不合规一键停用
5. **MIT 开源可审计**：所有逻辑在 [github.com/larksuite/cli](https://github.com/larksuite/cli)，可以自己读甚至自己改

---

## 7. 参考链接

| 类型 | 链接 |
|------|-----|
| 飞书 CLI 官方入口 | https://www.feishu.cn/feishu-cli |
| 开源仓库（MIT） | https://github.com/larksuite/cli |
| 安装与入门指南文 | https://www.feishu.cn/content/article/7623291503305083853 |
| 100+ 新能力清单（首月） | https://www.feishu.cn/content/article/7639216802341375162 |
| 每周更新 Changelog | https://open.larkoffice.com/changelog?lang=zh-CN |
| 本项目 feishu-cli Skill | [.trae/skills/feishu-cli/SKILL.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/.trae/skills/feishu-cli/SKILL.md) |

---

## 8. 下一步 3 件事（做完就有真实云文档）

> 这 3 步里只有 Step 1 必须你本人操作（扫码授权需要你打开飞书 App），Step 2/3 直接跟我说一句话就行。

| # | 操作 | 命令 / 对话 | 谁来做 |
|---|-----|------------|--------|
| 1 | **安装 + 扫码授权飞书 CLI**（5 分钟） | ```bash
npx @larksuite/cli@latest install
``` 然后在弹出的二维码页面打开飞书 App → 扫一扫 → 选择企业 → 授权 | 你本人（必须本人扫码） |
| 2 | 验证安装成功 | 跑：`lark-cli im +messages-search --query "测试"`；有正常 JSON 返回就 OK | 你自己或告诉我一句"验证"我来跑 |
| 3 | **把本文直接推送成飞书云文档** | 在 Trae 里说：「把 `doc/knowledge/main/tools-feishu-cli-intro.md` 推到飞书云文档，标题叫"飞书 CLI 能力入门 & 我的上手推荐"」→ 我会自动用 `lark-cli docs +create --markdown` 推上去，给你返回飞书文档 URL | AI（我） |
