# RD012 AI 短剧制作台 - 技术设计文档（Tech Design）

> 文档类型：**技术设计文档 (Tech Design)**  
> 前置阅读：[requirement.md](./requirement.md)  
> 关键词：**drama-studio · 状态机 · Provider · 任务队列 · Gin · React**  
> 状态标签：`草稿`

---

## 1. 技术卡片（TL;DR）

| 字段 | 内容 |
|------|------|
| 对应 RD | RD012 |
| 设计文档名称 | AI 短剧制作台技术设计 |
| 技术负责人 | 待定 |
| 创建日期 | 2026-10-18 |
| 版本号 | v0.1 |
| 当前状态 | `草稿`（PRD 评审通过后补齐接口字段级细则） |
| **涉及端** | ☑️ 后端 Go / ☑️ 前端 React+TS |
| **涉及存储** | ☑️ MySQL（推荐）或 MVP 过渡 `data/drama_studio/*.json` / ☑️ 本地或对象存储放媒体 |
| **新增外部依赖** | 可选：视频厂商 SDK/HTTP；LLM OpenAI 兼容客户端；P1 ffmpeg |
| **预估工期** | 后端 4～5 人日 + 前端 4～5 人日 + 联调 2 = **合计约 10～12 人日**（含 Mock 闭环） |

---

## 2. 需求映射（WHAT → HOW）

| PRD F | 功能名称 | 方案章节 | 落点（拟定） |
|-------|---------|----------|-------------|
| F01 | 入口与项目列表 | §3 §5 | `pages/DramaStudio/`；`/snow/drama/project/*` |
| F02 | 全流程看板 | §4 状态机 | 前端 StageBar；后端 `project.stage` + 聚合查询 |
| F03 | 剧本工程 | §6 Provider-LLM | `service/drama` + LLM adapter |
| F04 | 资产库 | §5 表结构 | `drama_asset`；上传复用 media/SeaweedFS 或本地 |
| F05 | 镜头队列 | §4 §5 | `drama_shot` / `drama_job` |
| F06 | 视频生成编排 | §6 Provider-Video | Worker 派发 `GenerateShot` |
| F07 | 流程管控 | §4 | API：retry/cancel/skip/pause |
| F08 | 配音字幕合成 | §6 | TTS adapter + export pack |
| F09 | 质检关卡 | §4 | `checklist_json` 校验 |
| F10 | Provider/Mock | §6 §7 | 配置表或 conf；`MockVideoProvider` |
| F11 | 成本面板 | §6 计价 | job 表累加 `cost_estimate` |
| F12 | 推送 GlstrWorld | §8 | 调用 contenthub catalog 写入或共享 API |
| F13 | 比片 | 后续 | 同 shot 多 job |

---

## 3. 整体架构

```text
┌─────────────────────────────────────────────────────────┐
│ front_end/snow_world/src/pages/DramaStudio              │
│  List / Board / Script / Assets / EpisodeQueue / Settings│
└───────────────────────────┬─────────────────────────────┘
                            │ /snow/drama/*
┌───────────────────────────▼─────────────────────────────┐
│ application/httpserver  handler/drama                   │
│ service/drama  项目·剧本·资产·镜头·任务状态机              │
│ service/drama/provider  LLM / Video / TTS / Mock         │
│ worker（进程内 goroutine 或独立 command）消费队列          │
└───────────────┬─────────────────────────┬───────────────┘
                │                         │
        MySQL drama_*              data/drama_studio/media
                │
        外部：可灵 / 即梦 / Vidu / LLM API
```

**原则：**

1. **页面只编排，不直连厂商**（Key 不出前端）。  
2. **状态机在服务端**，前端轮询（MVP）或 SSE（P1）。  
3. **Provider 接口稳定**，厂商差异关在 adapter 内。

---

## 4. 状态机

### 4.1 项目阶段 `project.stage`

枚举：`ideate | script | assets | storyboard | render | voice | compose | qa | done`

推进规则见 PRD §5.2；后端提供 `POST .../advance`（校验前置）与 `POST .../stage`（管理员纠偏，写审计日志）。

### 4.2 任务 `job.status`

`pending | queued | running | success | failed | cancelled | skipped`

队列控制：`project.queue_paused` bool；Worker 拉任务前检查。

### 4.3 管控 API（逻辑）

| 动作 | 行为 |
|------|------|
| retry | failed → pending，attempts++，清空 last_error |
| cancel | queued/running → cancelled（running 需协作取消 context） |
| skip | → skipped，不阻塞阶段聚合（可配置） |
| pause/resume | 翻转 `queue_paused` |
| change_provider | 更新 shot.provider，再 retry |

---

## 5. 数据模型（草案）

> MVP 若赶工可用 JSON 文件仓；正式推荐 MySQL。下表按 MySQL 描述。

### 5.1 `drama_project`

| 列 | 类型 | 说明 |
|----|------|------|
| id | BIGINT PK | |
| owner_user_id | BIGINT | 登录用户 |
| title | VARCHAR(128) | |
| genre | VARCHAR(64) | 题材 |
| episode_count | INT | |
| seconds_per_ep | INT | 默认 60～90 |
| stage | VARCHAR(32) | |
| queue_paused | TINYINT | |
| checklist_json | JSON | 质检勾选 |
| cost_estimate | DECIMAL | 累计 |
| created_at / updated_at | DATETIME | |

### 5.2 `drama_episode` / `drama_shot` / `drama_asset` / `drama_job`

- episode：project_id, ep_no, title, script_text, status  
- shot：episode_id, shot_no, duration_sec, prompt, ref_asset_ids, provider, status, result_url  
- asset：project_id, kind(character/scene), name, file_url, meta_json  
- job：shot_id, kind(video/tts/compose/llm), provider, status, attempts, request_json, response_json, cost_estimate, error_msg, started_at, finished_at  

---

## 6. Provider 抽象

```go
type LLMProvider interface {
    GenerateScript(ctx, Spec) (ScriptBundle, error)
}

type VideoProvider interface {
    Name() string
    GenerateShot(ctx, ShotRequest) (ShotResult, error) // 同步或返回外部 task_id
    Poll(ctx, externalID) (ShotResult, error)          // 若异步
}

type TTSProvider interface {
    Synthesize(ctx, lines) (AudioResult, error)
}
```

**MockVideoProvider**：写一条短彩色 mp4 或返回公共样例 URL，延迟 1～3s，用于 AC-MVP-05。

**配置**：环境变量 / `snow.conf` 段 `[drama]`：`mock=true`、各厂商 key、默认并发、单价表。

---

## 7. HTTP API（草案前缀 `/snow/drama`）

| 方法 | 路径 | 说明 |
|------|------|------|
| GET/POST | `/project/list` `/project/create` | 项目 |
| GET/POST | `/project/detail` `/project/update` | 含 stage、cost |
| POST | `/project/queue/pause` `/resume` | 管控 |
| POST | `/script/generate` `/script/save` | LLM |
| GET/POST | `/asset/list` `/asset/upload` | 资产 |
| GET/POST | `/shot/list` `/shot/upsert` `/shot/action` | action=retry\|cancel\|skip\|change_provider |
| POST | `/episode/storyboard` | 从剧本拆镜 |
| POST | `/compose/run` | 合成/导出包 |
| POST | `/qa/submit` | 提交质检勾选 |
| GET | `/job/list` | 任务日志 |
| GET/POST | `/provider/config` | 设置（鉴权） |

统一响应：`error_code` / `error_msg` / `request_id`（与现网一致）。

---

## 8. 前端落点

| 路径 | 说明 |
|------|------|
| `front_end/snow_world/src/pages/DramaStudio/` | 页面模块 |
| `Profile.tsx` | 作品墙入口卡片 |
| `App.tsx` | 路由注册 |
| `config/api.ts` | dramaAPI |

**Board UI：** 顶部 Stage 条（可点击已解锁阶段）+ 右侧成本/暂停开关 + 中部集列表 + 底部最近失败任务。

**EpisodeQueue：** 表格（镜号、prompt 摘要、状态徽章、Provider、耗时、操作按钮）+ 抽屉看 job 日志。

---

## 9. Worker

- MVP：`service/drama` 内 `StartWorker(ctx)`，httpserver 启动时可选开启（conf `drama.worker=true`）。  
- 拉 `job` where status=queued order by id limit N；更新 running；调 Provider；写回 shot。  
- 限流：全局 semaphore = conf concurrency。

---

## 10. 与 GlstrWorld（RD011）

- P1：`PushToCatalog` 将合成结果登记为 `type=video` 条目（调 contenthub 内部 service 或共享 DB）。  
- 生产与消费进程可分离：制作台走 `:8882`，消费走 `:8883`。

---

## 11. 测试计划

| 编号 | 用例 | 期望 |
|------|------|------|
| T1 | Mock 全流程 | 无 Key 到达 stage=done |
| T2 | 渲染中 pause | 不再出现新的 running |
| T3 | 失败 retry | attempts+1 且成功或再次失败有 error_msg |
| T4 | 质检缺项 | qa/submit 400 |
| T5 | 换 Provider | shot.provider 更新且新 job 使用新名 |

---

## 12. 里程碑与风险

| 风险 | 缓解 |
|------|------|
| 厂商异步任务复杂 | 先 Mock + 同步假实现，再接 Poll |
| Worker 与多实例 | MVP 单实例；表加 `locked_by` 防双消费 |
| 大文件 | 结果只存 URL；本地模式限大小 |

---

## 13. 变更记录

| 日期 | 版本 | 说明 |
|------|------|------|
| 2026-10-18 | v0.1 | 初稿：状态机 + Provider + API/表草案 |
