# RD028 短故事笑话抓取 - 技术设计文档（Tech Design）

| 字段 | 内容 |
|------|------|
| 对应 RD | RD028 |
| 技术负责人 | 待定 |
| 创建日期 | 2026-11-18 |
| 状态 | 草稿 |
| 一句话 | 作品墙短故事/笑话：公开 API·RSS·seed 抓取 + JSON 存储 + 进度/列表/统计页 |

## 2. 需求映射

| PRD F | 功能名称 | 方案 | 落点 |
|-------|----------|------|------|
| F01 | 作品墙入口 | 卡片 → `/story-jokes` | `Profile.tsx`、`App.tsx` |
| F02 | 分类切换 | category query | `StoryJokes.tsx` |
| F03 | 列表 | `GET /snow/story_jokes/list` | handler/service |
| F04 | 立即获取 | `POST /snow/story_jokes/run`，每类 ≤10 新 key | service + rpc |
| F05 | 定期 | `PUT /snow/story_jokes/schedule` + StartScheduler | service |
| F06 | 统计 | list 响应带 stats | service Page |
| F07 | 持久化 | `data/story_jokes/state.json` | repo FileStore |

## 3. 架构

```
Profile → /story-jokes
  → handler/storyjokes → service/storyjokes → repo/storyjokes → state.json
                              └→ infra/rpc/storyjokes（joke_api / dad_joke / atom / seed）
                                  └ channels.json
```

选型：与 RD019/RD027 相同，进程内 JSON + 分钟 ticker。

## 4. 接口

| 方法 | 路径 | 作用 |
|------|------|------|
| GET | `/snow/story_jokes/list?category=` | 列表、schedule、run、stats |
| POST | `/snow/story_jokes/run` | body `{category}`；空 category 则两类各跑 |
| PUT | `/snow/story_jokes/schedule` | `{category, mode}` mode=off\|24h\|7d |

条目字段：`id,title,category,content,source_name,source_url,source_key,fetched_at`。

stats：`count`（本类条数）、`chars`（本类 content 字符合计）。

## 5. 数据

`channels.json`：渠道目录（category、name、url、fetch_kind=joke_api|dad_joke|atom|seed）。

`state.json`：`next_id`、`records[]`、`schedules`、`runs`。

每类 schedule 默认 `mode=off`。

抓取：按类取渠道，凑满 10 条**本轮新增**即停；已存在 `source_key` 跳过。

## 6. 包落点

| 层 | 路径 |
|----|------|
| handler | `back_end/projects/drama_maker/handler/storyjokes/` |
| service | `back_end/projects/drama_maker/service/storyjokes/` |
| repo | `back_end/projects/drama_maker/repo/storyjokes/` |
| rpc | `back_end/infra/rpc/storyjokes/` |
| data | `data/story_jokes/` |

## 7. MVP 渠道

- joke：`official-joke-api`（joke_api）、`icanhazdadjoke`（dad_joke）
- story：公域 Atom/RSS；另备 seed 样例保证离线可演示

## 11. 任务拆解

| 任务 | 交付物 |
|------|--------|
| T1 | RD 四件套 |
| T2 | repo + channels + rpc + service + handler + router/scheduler |
| T3 | 前端页 + API + 作品墙入口 |
| T4 | 自测与 progress/test-cases 勾选 |

## 12. 参考

- RD027 techinfo 调度与 FileStore 形态
- RD019 datacollect 统计条 UI

## 变更记录

| 日期 | 版本 | 说明 |
|------|------|------|
| 2026-11-18 | v0.1 | 初始 |
