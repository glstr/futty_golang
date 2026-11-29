# RD001 《大明县令》（方案 A：一日县政）- 技术设计文档（Tech Design）

> 文档类型：**技术设计文档 (Tech Design)**。范围不超过 [requirement.md](./requirement.md) §2.3。
> 状态标签：`草稿`

---

## 1. 技术卡片（TL;DR）

| 字段 | 内容 |
|------|------|
| 对应 RD | RD001（同目录 `requirement.md`） |
| 设计文档名称 | 大明县令一日县政 技术设计 |
| 技术负责人 | 待定 |
| 创建日期 | 2026-11-29 |
| 版本号 | v0.1 |
| 当前状态 | `草稿` |
| **涉及端** | ☐ 后端 Go / ☐ 雪球 React 玩法 / ☑️ Cocos 微信小游戏 / ☑️ 作品墙删除入口 |
| **涉及存储** | ☐ MySQL / ☑️ Cocos `sys.localStorage`（微信构建时落到小游戏本地存储） |
| **新增外部依赖** | 不新增 npm / go 依赖；不接微信登录、广告、支付 SDK |
| **预估工期** | 规则与配置 1 人日 + 大堂 UI 2 人日 + 作品墙删除 0.5 人日 + 开发者工具自测 0.5 人日 |
| 相关 PR | 开发完再补 |

---

## 2. 需求映射（WHAT → HOW 对照表）

| PRD F 编号 | 功能名称 | 对应技术方案章节 | 前后端落点 |
|-----------|---------|----------------|-----------|
| F01 | 游戏日与时辰 | §5.1 状态机 | `minigame/assets/scripts/day/` |
| F02 | 行动点 | §5.2 回复计算 | `minigame/assets/scripts/day/action-points.ts` |
| F03 | 早堂公文 | §5.3 事件表 | `minigame/assets/config/events.json` + `court/morning.ts` |
| F04 | 早堂比较 | §5.3 | 同上 |
| F05 | 中堂放告 | §5.3 | `court/midday.ts` |
| F06 | 户婚纠葛 | §5.3 | `court/case-huhun.ts` |
| F07 | 日结四维 | §5.1 日结 | `day/settle.ts` |
| F08 | 页签与待办 | §6.1 UI | `minigame/assets/scripts/ui/Hall.ts` |
| F09 | 首日门禁 | §5.4 | `day/tutorial.ts` |
| F10 | 本地存档 | §5.5 | `save/local-save.ts` |
| F11 | 移除作品墙 | §6.2 | 删除 `pages/CasualGame/`、`App.tsx` 路由、`wallCategories.ts` 中 `wechat-minigame` 分类 |

---

## 3. 整体架构

### 3.1 系统分层图

```mermaid
flowchart TB
  UI[Hall UI 早堂 中堂 日结]
  Rules[纯函数规则 day court]
  Cfg[events.json]
  Save[localStorage daming-xianling-v1]
  UI --> Rules
  Rules --> Cfg
  UI --> Save
  Save --> Rules
```

读图：玩法规则不依赖 Cocos 节点，方便单测。UI 只负责展示和调用。没有 Go 服务，没有 HTTP。

### 3.2 技术选型说明

| # | 选择 | 原因 |
|---|------|------|
| 1 | 继续用现有 `minigame/`，Cocos Creator 3.3.2 | 仓库已有空工程，可发微信小游戏 |
| 2 | 规则写成不引用 `cc` 的 TypeScript | PRD R-3 要单测夹紧、顺序和选项 |
| 3 | 一份 JSON 配置承载 §5.3 数值 | 避免散落在按钮回调里 |
| 4 | 不改 `back_end/projects/wechat-minigame/` | 本 RD 无服务端 |

---

## 4. 接口设计（HTTP API）

本 RD **无新增 HTTP 接口**。进度只存在玩家本机，不经过 `/snow/`。

本地存档是唯一协议，键名 `daming-xianling-v1`。

### 4.1 存档字段

| 字段 | 类型 | 说明 |
|------|------|------|
| v | number | 固定 1 |
| dayIndex | number | 从 1 起 |
| phase | string | `morning` / `midday` / `settle` |
| ap | number | 0–8 |
| apUpdatedAt | number | 毫秒时间戳，用于离线回复 |
| dims | object | `minxin` `wanliang` `jian` `qingyu`，各 0–100 |
| jiazi | number | 家资 |
| slips | number | 状匣张数 |
| rollCalledToday | boolean | 本日是否已点卯 |
| tutorial | object | `roll` `compare` `file` `settle` 四个布尔 |

### 4.2 错误与边界

| 情况 | 行为 |
|------|------|
| 存档缺失或 JSON 损坏 | 丢弃并开新档，不抛到白屏 |
| 版本号不是 1 | 丢弃并开新档 |
| 行动点或四维超出范围 | 读档时夹紧到合法区间 |

---

## 5. 数据模型设计

无 MySQL 表。

### 5.1 阶段

`morning` 可点卯、公文、比较。过堂鼓 → `midday`。`midday` 可放告、断案。过堂鼓 → `settle`。日结 → `dayIndex+1`，`phase=morning`，`ap=8`，`apUpdatedAt=now`，`rollCalledToday=false`。

### 5.2 行动点

`applyRegen(now)`：`gain = floor((now - apUpdatedAt) / 30min)`，`ap = min(8, ap + gain)`，并把 `apUpdatedAt` 前移 `gain` 个 30 分钟，避免重复加。日结不走这段，直接设为 8。

### 5.3 事件

配置列出 PRD §5.3 每一行的 `deltas`。应用函数：先检查阶段、教程锁、行动点，再改四维（夹紧 0–100）、家资、状匣、行动点。户婚在 `tutorial.settle === false` 时拒绝。

### 5.4 教程

`nextRequired()` 按 roll → compare → file → settle 返回第一件未完成项。完成日结时四个标记都为 true 之后，不再强制。

### 5.5 存档读写

`load()` / `save(state)` 包一层 try/catch。每次成功变更后立刻 `save`。

---

## 6. 前后端模块落点（精确到文件）

### 6.1 小游戏

| 路径 | 职责 |
|------|------|
| `minigame/assets/config/events.json` | PRD §5.3 数值 |
| `minigame/assets/scripts/day/*.ts` | 日、行动点、日结、教程 |
| `minigame/assets/scripts/court/*.ts` | 公文、比较、放告、户婚 |
| `minigame/assets/scripts/save/local-save.ts` | 键 `daming-xianling-v1` |
| `minigame/assets/scripts/ui/Hall.ts` | 页签、待办、按钮 |
| `minigame/assets/scene/main.scene` | 入口改为大堂，不再只显示 HelloWorld |

规则单测放在 `minigame/assets/scripts/**/*.test.ts`，用仓库已有的测试运行方式执行；若工程还没有测试脚本，实现时补一个不启动 Creator 的 `node`/`tsx` 运行入口。

### 6.2 作品墙删除

| 路径 | 动作 |
|------|------|
| `front_end/snow_world/src/pages/CasualGame/` | 删除目录 |
| `front_end/snow_world/src/App.tsx` | 去掉 `/casual-game` |
| `front_end/snow_world/src/config/wallCategories.ts` | 去掉 `slug === wechat-minigame` 的分类 |

不改其他分类的条目。

---

## 7. 关键技术细节与风险

### 7.1 时间

回复用设备本地时钟的时间差，不使用 UTC 日期切日。游戏日只由日结推进，与现实日期无关。

### 7.2 不接广告 SDK

按钮层不要预留可点击的广告位。后续 RD 再加。

### 7.3 技术风险

| # | 风险 | 应对 |
|---|------|------|
| T-1 | Creator 3.3.2 的测试运行器不能直接跑 ts | 规则文件不 import `cc`，用独立 runner |
| T-2 | 微信存储与浏览器预览键行为不同 | 验收以开发者工具为准；读写都走 Cocos `sys.localStorage` |
| T-3 | 删路由后旧链接 | `/casual-game` 落入现有未匹配路由即可，不保留游戏组件 |

---

## 8. 测试方案（技术视角）

### 8.1 规则单测

覆盖：夹紧、严比方向、驳回、放告、户婚三选项都有负面变化、首日拒绝断案和跳步、过堂鼓不改行动点、30 分钟回复与上限、坏档重置。

### 8.2 开发者工具

按 test-cases.md 走首日，杀进程重进。

### 8.3 作品墙

确认分类列表不再含「微信小游戏」，其他分类首页仍可打开。

---

## 9. 部署 & 发布方案

### 9.1 环境

本机 Cocos Creator 3.3.2；微信开发者工具；AppID 用测试号或游客能打开的占位，不上架。

### 9.2 发布步骤

1. Creator 构建微信小游戏到 `minigame/build/wechatgame`（该目录已 gitignore）。
2. 开发者工具打开该目录。
3. 不上传体验版。

### 9.3 回滚

玩法都在 `minigame/` 新脚本中。回滚即还原这些文件，并恢复作品墙分类与 `/casual-game`（仅当决定放弃本 RD 时）。

---

## 10. 监控 & 报警

无服务端，无报警。

---

## 11. 任务拆解 & 工期估算

与 progress.md 编号一致。

| 编号 | 任务 | 交付物 |
|------|------|--------|
| A1 A2 | 日序号与过堂鼓 | `day` 状态机 |
| B1 B2 B3 | 行动点消耗、回复、日结重置 | `action-points.ts` |
| C1 D1 E1 | 公文、比较、放告 | 配置 + court |
| F1 | 户婚与首日锁定 | `case-huhun.ts` |
| G1 G2 | 日结写档与次日 | `settle.ts` |
| H1 H2 | 页签与待办 | `Hall.ts` |
| I1 | 首日顺序 | `tutorial.ts` |
| J1 | 存档 | `local-save.ts` |
| K1 | 删除作品墙入口 | 前端三处 |
| T1 | 规则单测 | 测试文件通过 |

---

## 12. 参考 & 链接

### 12.1 本项目内链

- [requirement.md](./requirement.md)
- [progress.md](./progress.md)
- [test-cases.md](./test-cases.md)
- `minigame/README.md`

### 12.2 外部

- https://m17ztitv4v8.feishu.cn/wiki/VwrSwEU86iCYDnkjQa4cc2mknJf

---

## 变更记录

| 日期 | 版本 | 修改人 | 变更说明 |
|------|------|--------|----------|
| 2026-11-29 | v0.1 | 待定 | 初稿：Cocos 本地一日县政，无 HTTP |
