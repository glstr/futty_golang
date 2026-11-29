# RD018 互动地图 - 技术设计文档（Tech Design）

> 文档类型：**技术设计文档 (Tech Design)** —— 本文件回答「怎么做、用什么做、有哪些技术风险、如何部署上线」。  
> 前置阅读：[requirement.md](./requirement.md) v0.7。本设计不超出 PRD §2.3 IN SCOPE。  
> 关键词：**React · Canvas · localStorage · Gin · 进程内房间 · Leaflet · OSRM · 地形笔刷 · 图层 · 自由画笔**  
> 状态标签：`开发中`

---

## 1. 技术卡片（TL;DR）

| 字段 | 内容 |
|------|------|
| 对应 RD | RD018（PRD 同目录 `requirement.md`） |
| 设计文档名称 | 互动地图 技术设计 |
| 技术负责人 | 自用（开发与产品同一人） |
| 创建日期 | 2026-10-18 |
| 版本号 | v1.3 |
| 当前状态 | `开发中` |
| **涉及端** | ☑️ 后端 Go / ☑️ 前端 React+TS / ☐ 小程序 / ☐ App |
| **涉及存储** | ☐ MySQL（MVP 不做表）/ ☐ SeaweedFS / ☑️ 浏览器 localStorage / ☑️ 进程内内存房间 |
| **新增外部依赖** | 前端：复用已有 `leaflet`；真实导航路线用公开 OSRM `router.project-osrm.org`（无 Key）。后端：无新 go mod |
| **预估工期** | 前端 8 人日 + 后端 2 人日 + 联调 1 人日 = **合计 11 人日** |
| 相关 PR / MR 链接 | 开发完再补 |

---

## 2. 需求映射（WHAT → HOW）

| PRD F 编号 | 功能名称 | 本方案对应章节 | 后端落点 | 前端落点 |
|-----------|----------|----------------|----------|----------|
| F01 | 世界地图浏览 | §3.1 §6.1 | — | `pages/InteractiveMap/GameView.tsx` + `engine/mapView.ts` |
| F02 | 地标与兴趣点 | §5.1 §6.1 | — | `data/demoMap.json` + `engine/markers.ts` |
| F03 | 玩家位置与移动 | §5.2 §6.2 | — | `engine/move.ts` + `engine/state.ts` |
| F04 | 迷雾探索 | §5.3 §6.2 | — | `engine/fog.ts` |
| F05 | 主线任务标记与追踪 | §5.4 §6.2 | — | `engine/quest.ts` |
| F06 | 发现地点并进入 | §5.4 §6.2 | — | `components/PlacePanel.tsx` |
| F07 | 存档与读档 | §5.5 §6.3 | — | `engine/save.ts`（localStorage） |
| F08 | 支线任务 | §5.4 §6.2 | — | `engine/quest.ts` |
| F09 | 快速旅行 | §5.6 §6.2 | — | `engine/travel.ts` |
| F10 | 玩家路点 | §6.2 | — | `engine/waypoint.ts` |
| F11 | 地图笔记 | §6.2 | — | `engine/notes.ts` |
| F12 | 小地图 | §6.1 | — | `components/MiniMap.tsx` |
| F13 | 指南针 | §6.1 | — | `components/Compass.tsx` |
| F14 | 图层筛选 | §6.1 | — | `components/LayerToggles.tsx` |
| F15 | 追踪路径 | §5.2 §6.2 | — | `engine/path.ts` |
| F16 | 地点图鉴 | §6.1 | — | `components/AtlasPanel.tsx` |
| F17 | 条件事件标记 | §5.1 §6.2 | — | `engine/markers.ts`（`requireQuest`） |
| F18 | 多区域地图 | §5.1 §6.2 | — | `data/demoMap.json` regions + `engine/region.ts` |
| F19 | NPC 标记 | §5.1 | — | `engine/markers.ts` |
| F20 | 地点战斗 | §5.8 §6.2 | — | `engine/combat.ts` + `components/CombatModal.tsx` |
| F21 | 多人同图 | §4.1 §5.9 §6.4 | `service/imap` + `handler/imap` + `repo/imap` | `engine/multiplayer.ts` |
| F22 | 真实导航 | §4.1 §5.10 §6.5 | `GET /snow/imap/route` 代理 OSRM | `pages/InteractiveMap/RealNav.tsx` |
| F23 | 地图编辑器 | §5.11 §6.6 | 可选：`POST /snow/imap/map_save`（MVP 先前端 localStorage） | `pages/InteractiveMap/Editor.tsx` |
| F24 | 装备背包 | §5.13 §6.2 | — | `engine/inventory.ts` + `components/InventoryPanel.tsx` |
| F25 | 地形水系山脉 | §5.12 §6.6 §6.8 | — | `data/demoMap.ts` terrain + `engine/terrainDraw.ts` + Editor 笔刷 + GameView 底层绘制 |
| F26 | 大陆自动生成 | §5.15 §6.9 | — | `engine/continentGen.ts` |
| F27 | 点元素印章 | §5.15 §6.9 | — | `engine/stampDraw.ts` + Editor 印章工具 |
| F28 | 线面与文字 | §5.15 §6.9 | — | Region.polylines / polygons / labels |
| F29 | 格网与导出 | §5.15 §6.9 | — | Editor 格网 + canvas `toDataURL` 下载 PNG |
| F30 | 图层面板 | §5.15 §6.10 | — | `Editor.tsx` layerVis / layerLock + 清层 |
| F31 | 自由画笔 | §5.15 §6.10 | — | `Region.strokes` + `engine/strokeDraw.ts` + 自由画工具 |
| F32 | 画布尺寸与自动保存 | §5.15 §6.10 | — | Draft.width/height + 30s `setInterval` 写 `CUSTOM_DRAFT_KEY` |

---

## 3. 整体架构

### 3.1 分层

```
┌─────────────────────────────────────────────────────────────┐
│ front_end/snow_world/src/pages/InteractiveMap/                │
│  Game（世界图+小地图+战斗+背包）│ Editor │ RealNav（真实导航） │
│  engine/* 纯 TS 状态机；data/demoMap.json 演示关卡            │
│  单人进度：localStorage key = snow_imap_v1                    │
└───────────────────────────┬─────────────────────────────────┘
                            │ HTTP JSON :8882
┌───────────────────────────▼─────────────────────────────────┐
│ Gin handler/imap → service/imap → repo/imap（内存）           │
│  房间：create / join / state / leave / move / defeat_enemy    │
│  路线：route 代理 OSRM（避免浏览器 CORS）                     │
└─────────────────────────────────────────────────────────────┘
```

### 3.2 选型

| # | 点 | 选 | 理由 |
|---|----|----|------|
| 1 | 虚构世界地图渲染 | Canvas 2D + 自有坐标 | 不绑真实图商；迷雾、道路、标记可控 |
| 2 | 单人存档 | localStorage | PRD 要求本机；无 MySQL 迁移成本 |
| 3 | 多人房间 | 进程内 map + 轮询 1.5s | 自用 ≤4 人；不做 WebSocket 首版 |
| 4 | 真实路线 | 后端代理 OSRM 公共实例 | 无 Key；失败时前端提示 |
| 5 | 编辑器存盘 | 先 localStorage，接口预留 | 与试玩闭环一致 |

---

## 4. 接口设计

统一响应沿用现有 `error_code` / `error_msg`（与宝宝手账一致）。

### 4.1 接口总表

| 编号 | 方法 | 路径 | F | 鉴权 | 说明 |
|------|------|------|---|------|------|
| API-I01 | POST | `/snow/imap/room/create` | F21 | 可选登录 | body：`nickname`、`map_id`；返回 `room_code`、`player_id` |
| API-I02 | POST | `/snow/imap/room/join` | F21 | 可选 | body：`room_code`、`nickname`；满员 4 人返回错误 |
| API-I03 | GET | `/snow/imap/room/state` | F21 | 可选 | query：`room_code`、`player_id`；返回玩家列表、共用敌人/主线、地面物品 |
| API-I04 | POST | `/snow/imap/room/leave` | F21 | 可选 | 房主离开则解散 |
| API-I05 | POST | `/snow/imap/room/sync` | F21 | 可选 | body：位置、defeat_enemy_id、pickup_item_id、quest_step；服务端合并共用字段 |
| API-I06 | GET | `/snow/imap/route` | F22 | 可选 | query：`from_lng` `from_lat` `to_lng` `to_lat` `mode=foot\|car`；代理 OSRM，返回 polyline 点列与 distance_m、duration_s |

房间与路线不强制登录，降低试玩门槛。不做账号云存档。

### 4.2 API-I03 响应摘要

```json
{
  "error_code": 0,
  "room_code": "AB12",
  "host_id": "p1",
  "players": [{"id":"p1","nickname":"甲","place_id":"spawn","color":"#e07a7a"}],
  "defeated_enemies": ["e1"],
  "quest_step": 1,
  "ground_items": [{"id":"i1","item_key":"sword_wood","place_id":"town"}]
}
```

---

## 5. 数据模型

### 5.1 演示地图 JSON（`demoMap.json`）

```ts
type DemoMap = {
  id: string
  name: string
  width: number
  height: number
  regions: { id: string; name: string; places: Place[]; roads: Road[]; enemies: Enemy[]; items: GroundItem[]; npcs: Npc[]; quests: Quest[] }[]
}
type Place = { id: string; name: string; x: number; y: number; kind: 'landmark'|'poi'; desc: string; fastTravel?: boolean; spawn?: boolean }
type Road = { from: string; to: string }
type Enemy = { id: string; place_id: string; hp: number; atk: number; drop?: string }
type GroundItem = { id: string; place_id: string; item_key: string }
type Quest = { id: string; kind: 'main'|'side'; steps: string[] /* place ids */ }
```

### 5.2 单人存档（localStorage）

```ts
type SaveV1 = {
  v: 1
  mapId: string
  regionId: string
  placeId: string
  revealed: string[]      // place ids
  discovered: string[]
  questStep: Record<string, number>
  defeated: string[]
  waypoint?: { x: number; y: number }
  notes: { id: string; x: number; y: number; title: string; body: string }[]
  inventory: { key: string; qty: number }[]
  equipped: { weapon?: string; armor?: string }
  hp: number
}
```

### 5.3 物品表（前端常量）

| key | 类型 | 效果 |
|-----|------|------|
| sword_wood | weapon | atk +2 |
| armor_cloth | armor | hp +4 |
| potion_small | consumable | heal 5 |

### 5.4 多人房间（内存）

`repo/imap` 持有 `map[roomCode]*Room`；进程重启房间清空。TTL：无人 30 分钟后删除。

---

## 6. 前后端模块落点

### 6.1 前端目录

| 路径 | 职责 | F |
|------|------|---|
| `pages/InteractiveMap/InteractiveMap.tsx` | 入口：游戏 / 编辑器 / 真实导航 Tab | 全局 |
| `pages/InteractiveMap/GameView.tsx` | 主游戏画布与 HUD | F01～F16 F19 F20 F24 |
| `pages/InteractiveMap/Editor.tsx` | 编辑器（工具栏/撤销/属性/图层/尺寸） | F23 F25 F26～F32 |
| `pages/InteractiveMap/engine/strokeDraw.ts` | 自由画笔绘制 | F31 |
| `pages/InteractiveMap/engine/continentGen.ts` | 大陆生成 | F26 |
| `pages/InteractiveMap/engine/stampDraw.ts` | 印章/线面/文字 | F27 F28 |
| `pages/InteractiveMap/engine/terrainDraw.ts` | 地形绘制 | F25 |
| `pages/InteractiveMap/RealNav.tsx` | 真实导航 | F22 |
| `pages/InteractiveMap/engine/*.ts` | 状态机、移动、雾、战斗、背包、存档、多人轮询 | 见 §2 |
| `pages/InteractiveMap/data/demoMap.json` | 演示关卡（≥4 地标、3 POI、2 区域、主线 2 步、1 支线、1 敌人） | F02 F18 |
| `pages/InteractiveMap/InteractiveMap.css` | 布局与标记样式 | 视觉 |
| `App.tsx` | 路由 `/imap` | 入口 |
| `pages/Profile.tsx` | 作品墙卡片「互动地图」 | 入口 |
| `config/api.ts` + `api.config.ts` | imap 接口 | F21 F22 |

### 6.2 核心状态机（单人）

1. `loadDemo` → 若有存档则 `loadSave`，否则新游戏只揭开 spawn 邻接。
2. `selectNeighbor` → 校验道路 → 动画移动 → 揭雾 → 发现地点 → 若有敌人则进入战斗。
3. 战斗胜利 → 掉落进背包 → 推进任务步。
4. 任意变更 → `persist()`。

### 6.3 存档

- Key：`snow_imap_v1`
- 「重新开始」：删 key 并 `newGame()`
- 不与宝宝手账、其他功能共享命名空间

### 6.4 多人

- 创建/加入后本地 `player_id` 进 sessionStorage
- 每 1.5s `GET state`；本地移动结束 `POST sync`
- 合并策略：`defeated_enemies` 取并集；`quest_step` 取 max；地面物品以服务端为准

### 6.5 真实导航

- 前端 Leaflet + 点选起终点
- `GET /snow/imap/route` → 服务端请求 `https://router.project-osrm.org/route/v1/{profile}/{coords}?overview=full&geometries=geojson`
- 超时 8s；失败返回可读中文错误

### 6.6 编辑器（F23）

- 布局：左工具栏 + 中画布（SVG）+ 右侧属性/列表
- 工具枚举：`select` | `place_landmark` | `place_poi` | `road` | `enemy` | `terrain_*`
- 拖拽平移画布与工具点击分离：`pointerdown` 记录；移动超过 4px 视为 pan，不触发放置
- 撤销栈：`history: Draft[]`，上限 30；Ctrl/Cmd+Z / Shift+Z
- 校验：恰好 1 个 spawn 才能保存；硬拦无 spawn
- 保存：`localStorage` key `snow_imap_custom_draft`（完整 `DemoMap` JSON，含 terrain）
- 试玩当前图：写入 `sessionStorage` key `snow_imap_play_map`，切到 GameView 读该 key；「试玩内置测试地图」则删该 key 并用 `DEMO_MAP`

### 6.8 地形（F25）

```ts
type TerrainKind = 'plain' | 'forest' | 'water' | 'river' | 'mountain' | 'hills'
type TerrainFeature =
  | { id: string; kind: Exclude<TerrainKind,'river'>; shape: 'blob'; x: number; y: number; r: number }
  | { id: string; kind: 'river'; shape: 'path'; points: {x:number;y:number}[]; width: number }
```

- 挂在 `Region.terrain: TerrainFeature[]`
- 绘制：`engine/terrainDraw.ts` 的 `paintTerrain(ctx, features)`；先 blob 再 path；颜色见实现常量
- 游戏图层：`layers.terrain` 默认 true
- 演示图 `DEMO_MAP` 预置 valley/highland 若干 blob/path

### 6.9 对齐易制地图（F26～F29）

数据挂在 `Region`：`stamps`、`labels`、`polylines`、`polygons`、`grid: none|square|hex`。

| 能力 | 做法 |
|------|------|
| 生成大陆 | `generateContinent()` 用随机椭圆陆地 + 河 + 山 + 城池印章，并写入出生点与道路 |
| 印章 | 五种程序绘制，禁止外链易制图标；侧栏翻转/缩放/复制/锁定；`+/-` 改放置缩放 |
| 橡皮擦 | 先命中 `strokes`，再命中地形 blob / 河流 |
| 导出 | 离屏 canvas 画地形、笔触、格网、印章、文字，触发下载 |
| 展示 | 隐藏左右栏，只留画布 |

不做：账号同步、会员、真实地图截取、多图幅拼接。

### 6.10 图层 / 自由画 / 尺寸（F30～F32）

```ts
type FreeStroke = { id: string; points: {x:number;y:number}[]; color: string; width: number }
// Region.strokes: FreeStroke[]

type LayerKey = 'terrain' | 'stamps' | 'vectors' | 'labels' | 'places' | 'strokes'
type LayerState = Record<LayerKey, { visible: boolean; locked: boolean }>

type Draft = {
  name: string
  region: Region
  width: number   // 600～1600
  height: number
  layers: LayerState
  autoSave: boolean
}
```

- 显隐：绘制与命中检测都尊重 `visible`；锁定层跳过 select/drag/delete。
- 清层：二次确认后清空对应数组（地点层同时清 roads/enemies）。
- 自由画：`pointer` 模式 `stroke`，松手写入一段 `FreeStroke`；`paintStrokes(ctx, strokes)`。
- 自动保存：`autoSave===true` 时每 30s `localStorage.setItem(CUSTOM_DRAFT_KEY, JSON.stringify(draft))`；手动「保存」仍保留。
- `clientToMap` / viewBox 使用 `draft.width/height`，不再写死 `DEMO_MAP` 尺寸。

### 6.7 后端目录

| 路径 | 职责 |
|------|------|
| `back_end/repo/imap/room.go` | 内存房间 CRUD、TTL |
| `back_end/service/imap/service.go` | 房间业务 + OSRM 客户端 |
| `back_end/application/httpserver/controller/handler/imap/handler.go` | HTTP |
| `back_end/application/httpserver/router.go` | 注册 `/snow/imap/*` |

---

## 7. 关键细节与风险

### 7.1 迷雾

- 以地点为单元：`revealed` 集合。到达地点 → 该地点 + 所有相邻地点加入 revealed。
- 未 revealed 的 POI 不绘制；地标只画剪影不给详情。

### 7.2 战斗数值

```
atk = 3 + weapon.atk
maxHp = 10 + armor.hp
```

防守：伤害 `max(1, floor(enemyAtk/2))`。

### 7.3 风险

| 风险 | 应对 |
|------|------|
| OSRM 公共实例不稳定 | 失败提示；不阻塞游戏主线 |
| 内存房间重启丢失 | PRD 接受；文档写明 |
| Canvas 性能 | 演示图 ≤40 地点；分层脏矩形可选 |

### 7.4 性能目标

- 演示图首屏可点 ≤ 2s
- 房间 state 接口 p95 ≤ 100ms（本机）

---

## 8. 测试

| 类型 | 内容 |
|------|------|
| Go | `repo/imap` 房间满员、房主离开；`service/imap` route 参数校验 |
| 前端 | `engine` 纯函数单测：邻居移动、揭雾、战斗结算、背包满 |
| 手工 | PRD AC-MVP-01～10；P1 战斗/背包/房间抽测 |

---

## 9. 部署

- 前端随 `snow_world` 构建；入口在作品墙卡片「互动地图」
- 后端无新表、无迁移
- 回滚：去掉作品墙卡片即可

---

## 10. 监控

- 服务端打日志：`room_create` / `room_join_full` / `route_fail`
- 前端 console 仅开发态

---

## 11. 任务拆解

| 任务 | 人日 | F |
|------|------|---|
| 演示地图 + Canvas 浏览 + 图例 | 1 | F01 F02 |
| 移动、迷雾、发现、主线、存档 | 2 | F03～F07 |
| 支线、传送、路点、笔记、小地图、指南针、图层、路径、图鉴 | 2 | F08～F16 |
| 条件标记、双区域、NPC | 1 | F17～F19 |
| 战斗 + 背包 | 1.5 | F20 F24 |
| 多人房间后端+轮询 | 1.5 | F21 |
| 真实导航代理+页面 | 1 | F22 |
| 编辑器交互重做 + 撤销/属性 | 1.5 | F23 |
| 地形数据 + 笔刷 + 游戏层绘制 | 1 | F25 |
| 大陆生成、印章、线面文字、格网导出 | 2 | F26～F29 |
| 图层面板、自由画笔、画布尺寸与自动保存 | 1.5 | F30～F32 |

---

## 12. 链接

- PRD：[requirement.md](./requirement.md)
- 进度：[progress.md](./progress.md)
- OSRM 公共路由：`https://router.project-osrm.org`

---

## 变更记录

| 日期 | 版本 | 修改人 | 变更内容 |
|------|------|--------|----------|
| 2026-10-18 | v1.0 | 自用 | 覆盖 PRD F01～F24：Canvas 世界图、localStorage 存档、内存房间、OSRM 代理、编辑器与装备背包落点。 |
| 2026-10-18 | v1.1 | 自用 | 对齐 PRD v0.5：F23 编辑器交互落点；新增 F25 地形模型与绘制。 |
| 2026-10-18 | v1.2 | 自用 | 对齐 PRD v0.6：易制地图制图流程落在本地编辑器（生成/印章/标注/格网/导出）。 |
| 2026-10-18 | v1.3 | 自用 | 对齐 PRD v0.7：F30 图层、F31 自由画笔 `strokes`、F32 Draft 宽高与 30s 自动保存。 |
