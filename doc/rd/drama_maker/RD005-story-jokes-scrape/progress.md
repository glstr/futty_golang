# RD028 短故事笑话抓取 — 进度

对照 requirement.md / tech-design.md 拆成可单独验收的小需求。  
统计日：2026-11-18。完成标记只认仓库里已经落地的代码或已写完的文档，计划写了但没落地的不算完成。

## 总览

| 项 | 数量 |
|----|------|
| 小需求合计 | **18** |
| 已完成 | **18** |
| 未完成 | **0** |
| 完成率 | **100%**（18/18） |

标记：`[x]` 已完成，`[ ]` 未完成。

## 1. 文档骨架（5/5）

- [x] D1 创建 requirement.md
- [x] D2 创建 tech-design.md
- [x] D3 创建 progress.md
- [x] D4 创建 test-cases.md
- [x] D5 创建 rd-RD005-story-jokes-scrape-index.md

## 2. 作品墙入口 F01（2/2）

- [x] A1 Profile 卡片链到 `/story-jokes`
- [x] A2 App.tsx 注册路由

## 3. 分类切换与列表 F02 / F03（2/2）

- [x] B1 前端 Tab story / joke
- [x] B2 GET list 返回条目字段

## 4. 立即获取 F04（3/3）

- [x] C1 rpc 适配 joke_api / dad_joke / atom / seed
- [x] C2 service Run 去重写入 ≤10
- [x] C3 POST /snow/story_jokes/run

## 5. 定期调度 F05（2/2）

- [x] E1 PUT schedule + StartScheduler Tick
- [x] E2 前端定期下拉

## 6. 统计 F06（2/2）

- [x] F1 list 响应带 stats.count / stats.chars
- [x] F2 前端统计条

## 7. 持久化 F07（2/2）

- [x] G1 FileStore state.json
- [x] G2 channels.json 初始渠道

## 已完成明细

| 编号 | 完成依据 |
|------|----------|
| D1–D5 | `doc/rd/drama_maker/RD005-story-jokes-scrape/` 四件套 + 索引 |
| A1–A2 | `Profile.tsx`、`App.tsx` |
| B1–B2 | `StoryJokes.tsx`、`GET /snow/story_jokes/list` |
| C1–C3 | `infra/rpc/storyjokes`、`service/storyjokes`、handler/router |
| E1–E2 | `StartScheduler` + 前端 select |
| F1–F2 | Page.Stats + `sj-sum` |
| G1–G2 | `data/story_jokes/state.json`、`channels.json` |

## 建议的下一步

用户确认后将 RD028 登记进 `doc/rd/rd-index.md`；外网畅通时可验证 joke_api / Gutenberg 实抓。
