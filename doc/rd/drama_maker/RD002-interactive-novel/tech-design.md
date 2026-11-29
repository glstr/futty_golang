# RD017 互动小说编辑与开发 - 技术设计文档（Tech Design）

> 文档类型：**技术设计文档 (Tech Design)** —— 回答「怎么做、用什么做、有哪些风险」。  
> 前置阅读：[requirement.md](./requirement.md) v0.7。范围不超过 PRD §2.3。不使用宝宝档案。剧情锁、商城、体力、气泡、专用循环块不实现。小说地图不做易制素材库/会员/真实底图，不做 RD018 战斗/迷雾/多人。  
> 关键词：**JSON 库 · 节点图 · 游玩状态 · 橙光初级字段 · 橙光高级子集 · 小说地图 · 易制地图子集**  
> 状态标签：`开发中`

---

## 1. 技术卡片（TL;DR）

| 字段 | 内容 |
|------|------|
| 对应 RD | RD017（PRD 同目录 `requirement.md`） |
| 设计文档名称 | 互动小说编辑与开发 技术设计 |
| 技术负责人 | 待定 |
| 创建日期 | 2026-10-18 |
| 版本号 | v0.5 |
| 当前状态 | `开发中` |
| **涉及端** | ☑️ 后端 Go / ☑️ 前端 React+TS / ☐ 小程序 / ☐ App |
| **涉及存储** | ☐ MySQL / ☐ SeaweedFS / ☑️ 本地 JSON 文件 `data/interactive-novel/library.json`；地图草稿另存 `localStorage` |
| **新增外部依赖** | 无。图片/音乐/音效由作者填 URL，浏览器加载与播放。地图印章程序绘制，不外链易制图标 |
| **预估工期** | 本轮补 F35～F41（小说地图）；F01～F34 已落地 |
| 相关 PR / MR | （合入后再补） |

---

## 2. 需求映射（WHAT → HOW）

| PRD F 编号 | 功能名称 | 对应技术方案章节 | 前后端落点（精确到文件） |
|-----------|---------|----------------|--------------------------|
| F01 | 作品 | §4 API-01/02/05；§5 | `service/novel` List/Create/Delete；`NovelList.tsx` |
| F02 | 故事背景 | §5.1 字段；Save 校验 | `NovelEditor`「背景」Tab；`Validate` 标题/简介/世界观/基调 |
| F03 | 角色 | §5.1；姓名不重复 | `NovelEditor`「角色」；`Validate` |
| F04 | 剧情节点 | §5.1 Node；唯一起点 | `NovelEditor`「节点」；`Validate` starts≤1 |
| F05 | 选项与跳转 | §5.1 Choice；0～6；可汇合 | 节点「剧情文本」选项区；`Validate` 目标存在 |
| F06 | 结局 | Node.is_ending + ending_name | 节点表单；结局页文案 |
| F07 | 游玩 | §4.3 游玩顺序；§6.2 | `NovelPlay.tsx` + `NovelRead.tsx` |
| F08 | 故事线总览 | 前端边列表 | `NovelEditor`「总览」含 call 边 |
| F09 | 结构校验 | `Analyze` | 无起点 / 死路 / 不可达；跳转·分歧·返回标题·呼叫·结束子剧情（栈内）不算死路 |
| F10 | 章节 | Chapter + node.chapter_id | 「章节」Tab；游玩显示章名 |
| F11 | 数值 | Stat + choice.effects | 「数值」Tab；选项最多 3 条 effect |
| F12 | 选项条件 | choice.condition | 游玩禁用未达标按钮 |
| F13 | 背景图 | node.image_url | 图像音乐分组；游玩 mid 层 |
| F14 | 编写与游玩并存 | §6.1 | 列表双入口；试玩/玩只拉 `detail` 已保存稿；Save 不覆盖 `play_state` |
| F15 | 对白姓名 | node.speaker_id | 角色删除后 Save 清空；游玩显示姓名 |
| F16 | 场景数值 | node.effects（≤3） | 进入节点先 `applyEffects` |
| F17 | 条件分歧 | node.branch | 无选项按钮；点「继续」进入 then/else 并写原因 |
| F18 | 跳转剧情 | node.jump_id | 与结局/分歧/返回标题/呼叫互斥 |
| F19 | 返回标题 | node.return_title | `toTitle`；普通数值下次 begin 重置 |
| F20 | 图片选项 | choice.image_url | 图坏了回退文字 |
| F21 | 立绘 | portrait_l/c/r + inherit_visual | `mergeStage` 只补空位 |
| F22 | 远景前景 | far_url / fore_url | 同继承规则 |
| F23 | 音乐音效 | bgm / stop_bgm / sfx | 未写 bgm 沿用；sfx 进节点播一次 |
| F24 | 画面效果 | weather / pause_ms / flash / shake | 可关「关闭画面效果」 |
| F25 | 二周目 | stat.new_game + play.carry | begin 时普通用 initial，二周目用 carry |
| F26 | CG/曲目 | unlock_cg / unlock_bgm + play.seen | 标题旁「鉴赏」 |
| F27 | 存读档 | play.slots ≤6；API-06 | `POST /snow/novel/playstate`；删作品一并没了 |
| F28 | 分段测试 | §6.3 | `NovelPlay` 接收 `entryNodeId`；编写页「从此处试玩」先 detail 再开玩 |
| F29 | 数值设为 | Effect.op=`set` | `checkEffects` / `applyEffects` 支持 set；编辑器下拉「设为」 |
| F30 | 呼叫子剧情 | node.call_id / end_call；§6.3 栈 | 游玩 `callStack`；Analyze 含 call 边；栈深≤8 |
| F31 | 强制存档 | node.force_save | 进入节点后切到 saves 并提示 |
| F32 | 节点注释 | node.note | 仅 Editor 展示；Validate 长度≤500 |
| F33 | 查找替换 | 前端 | `NovelEditor` 节点 Tab 工具条；只改 body |
| F34 | 震动闪色 | shake_level / flash_color | CSS 变量；Validate 强度 1～9、颜色≤32 字 |
| F35 | 大陆自动生成 | §5.2 StoryMap；§6.4 | 复用 `InteractiveMap/engine/continentGen`；`NovelStoryMap`「生成大陆」；整图重置 |
| F36 | 点元素印章 | §5.2 Stamp.node_id | `NovelStoryMap` 五种印章；Save 校验挂接节点存在否则清空 |
| F37 | 线面与文字 | §5.2 polylines/polygons/labels | 同 Editor 折线/多边形/文字；Esc 结束 |
| F38 | 格网与导出 | §6.4 | grid none/square/hex；canvas→PNG；展示模式；游玩标题只读 `detail.story_map` |
| F39 | 图层面板 | §5.2 layers | 地形/印章/线面/文字/自由画笔 显隐+锁定+清层确认 |
| F40 | 自由画笔 | §5.2 strokes | 复用 `strokeDraw`；橡皮先 stroke 再 terrain |
| F41 | 画布尺寸与自动保存 | §6.4 | width/height 600～1600 步进 50；`localStorage` 键 `snow_novel_map_draft_{id}` 默认 30s |

---

## 3. 整体架构

### 3.1 分层

```
front_end/snow_world/pages/InteractiveNovel/
  NovelList / NovelEditor / NovelRead / NovelPlay / NovelStoryMap
        │ 复用 InteractiveMap/engine/{continentGen,terrainDraw,stampDraw,strokeDraw}
        │ HTTP JSON /snow/novel/*
back_end/application/httpserver/.../handler/novel  （只绑参）
        │
back_end/service/novel  （校验、Analyze、Save 保留 play_state；校验 story_map 挂接）
        │
back_end/repo/novel/store.go  （library.json 读写，含 story_map）
```

不进 MySQL、不读宝宝表。Handler 只依赖 `service/novel`，不直接 import `repo/novel`。  
小说地图与 RD018 `InteractiveMap` 游戏态隔离：不引入敌人/任务/迷雾/多人房间。

### 3.2 选型

| # | 点 | 选择 | 理由 |
|---|----|------|------|
| 1 | 存储 | 单文件 JSON | 作品体量小、本站私用；免 schema 迁移 |
| 2 | 图音素材 | 外链 URL | 不做素材库/上传；与「不做商城」一致 |
| 3 | 游玩进度 | 嵌在同一 Novel.play_state | 删作品即清档；Save 正文时合并保留 |
| 4 | 试玩数据源 | 始终 `GET detail` | 落实 F14：未保存草稿不进游玩 |
| 5 | 子剧情返回 | 前端内存 `callStack` | 不进存档字段也可；读档不恢复栈（重新从档点走） |
| 6 | 小说地图 | `Novel.story_map` + 本机草稿 | 与作品同存同删；草稿不进「玩」直至作品 Save |
| 7 | 制图引擎 | 抽复用 InteractiveMap engine | 大陆生成/印章/笔触已有；小说侧裁掉战斗相关 |

---

## 4. 接口设计

统一响应沿用现有 `error_code` / `error_msg` / `request_id`（与宝宝等接口一致，不另起 `code` 字段）。

| 编号 | 方法 | 路径 | F | 说明 |
|------|------|------|---|------|
| API-01 | GET | `/snow/novel/list` | F01 | 摘要列表 |
| API-02 | POST | `/snow/novel/create` | F01 | body:`{title}` |
| API-03 | GET | `/snow/novel/detail?id=` | F02～F41 | 全文 + issues + play_state + story_map |
| API-04 | POST | `/snow/novel/save` | F02～F41 | 整篇正文含 story_map；**保留**原 play_state |
| API-05 | POST | `/snow/novel/delete` | F01 | `{id,confirm:true}`；删作品后前端应清该 id 的地图草稿键 |
| API-06 | POST | `/snow/novel/playstate` | F25～F27 | `{id,play_state}`；slots≤6 |

Save 失败时返回中文 `error_msg`（如「选项还指向已删除节点」），前端 toast。无新接口；F28/F33/F35～F41 制图交互纯前端；服务端只存 `story_map` 并校验挂接。

---

## 5. 数据模型

### 5.1 节点（既有，同 v0.4）

`data/interactive-novel/library.json` 节点增量字段：

```json
{
  "nodes": [{
    "note": "",
    "call_id": "",
    "end_call": false,
    "force_save": false,
    "shake_level": 3,
    "flash_color": "",
    "effects": [{"stat_id":"s1","op":"set","value":10}]
  }]
}
```

互斥：`is_ending` / `return_title` / `jump_id` / `branch` / `call_id` 至多开一种。有 `branch` 或 `call_id` 时 `choices` 必须为空。

`end_call`：标记「结束子剧情」。栈非空时弹栈；栈空且无其它出口则仍为死路（除非同时是结局——结局优先展示结局，栈非空时结局也弹栈回呼叫点）。

### 5.2 小说地图 StoryMap（F35～F41）

挂在 `Novel.story_map`（可空；空表示尚未制图）。类型落在 `repo/novel`：

```json
{
  "story_map": {
    "width": 900,
    "height": 560,
    "grid": "none",
    "layers": {
      "terrain": {"visible": true, "locked": false},
      "stamps": {"visible": true, "locked": false},
      "vectors": {"visible": true, "locked": false},
      "labels": {"visible": true, "locked": false},
      "strokes": {"visible": true, "locked": false}
    },
    "terrain": [{"id":"t1","kind":"plain","shape":"blob","x":200,"y":200,"r":80}],
    "stamps": [{"id":"s1","kind":"city","x":220,"y":280,"scale":1,"flip_x":false,"locked":false,"node_id":"n1"}],
    "polylines": [],
    "polygons": [],
    "labels": [{"id":"l1","text":"北境","x":100,"y":80,"size":16,"locked":false}],
    "strokes": []
  }
}
```

| 规则 | 说明 |
|------|------|
| 尺寸 | `width`/`height` ∈ [600,1600]，且为 50 的倍数；非法时 Save 纠正为默认 900×560 或拒绝并提示 |
| 印章 kind | 仅 `city` / `peak` / `tree` / `monster` / `mark`；程序绘制 |
| `node_id` | 可空；非空时必须是本作品已有节点 id，否则 Save 清空该字段并在 issues 或 toast 提示「地图印章挂接已清空」 |
| 层键 | 仅五层：terrain / stamps / vectors / labels / strokes（vectors=折线+多边形） |
| 生成大陆 | 前端调用 `generateContinent(w,h)` 后**整图重置**为返回的 terrain+stamps，清空 labels/polylines/polygons/strokes（对齐 PRD §5.9） |
| 不存 | places / enemies / quests / roads（RD018 字段不进 story_map） |

---

## 6. 前端设计

### 6.1 路由

| 路径 | 组件 | 说明 |
|------|------|------|
| `/novels` | NovelList | 新建 / 编写 / 玩 / 删除 |
| `/novels/:id` | NovelEditor | 编写；含「地图」Tab；试玩 / 分段试玩再拉 detail |
| `/novels/:id/play` | NovelRead → NovelPlay | 只读已保存稿，`live` 写回 playstate；标题旁「故事地图」 |

入口：作品墙 `Profile` → 互动小说。

### 6.2 编辑页分组（对齐橙光初级）

节点表单四块：`剧情文本` / `图像音乐` / `画面效果` / `作品流程`。  
作品流程增加：呼叫子剧情、结束子剧情、强制存档。剧情文本增加注释。画面效果增加震动强度与闪烁色。顶部工具：查找替换、从此处试玩。  
作品级 Tab 增加 **地图**：嵌入 `NovelStoryMap`（可 dirty，随作品 Save 一并提交 `story_map`）。

### 6.3 游玩顺序

`enter` → 场景数值（含 set）→ 立绘/背景继承 → BGM/SFX → 天气停顿闪震 → 若 `force_save` 先开存档屏 → 正文 → 分歧/跳转/呼叫/结束子剧情/选项/结局。

呼叫：点「进入支线」→ `callStack.push(callerId)` → enter(call_id)。  
结束：`end_call` 或（`is_ending` 且栈非空）→ pop → enter(caller) 并写 reason，不展示结局名。栈深将超过 8 时拒绝并提示。

分段测试：`NovelPlay({ entryNodeId })` 跳过标题，用 `freshStats` 直接 `enter(entryNodeId)`。

### 6.4 小说地图 UI（F35～F41）

| 能力 | 落点 |
|------|------|
| 组件 | `front_end/snow_world/src/pages/InteractiveNovel/NovelStoryMap.tsx`（+ 少量 CSS） |
| 引擎复用 | `../InteractiveMap/engine/continentGen.ts`、`terrainDraw.ts`、`stampDraw.ts`、`strokeDraw.ts`；类型可本地定义 `StoryMap` 或从 demoMap 抽子集，**不**挂 GameView / 房间 API |
| F35 | 工具条「生成大陆」→ confirm → 整图重置 |
| F36 | 五种印章工具；选中后属性面板：缩放、翻转、锁定、复制、删除、挂接节点下拉（本作品 nodes） |
| F37 | 折线 / 多边形 / 文字；Esc 结束折线与多边形；文字可改 text/size |
| F38 | 格网切换；「导出 PNG」对 canvas `toBlob` 下载；「展示」隐藏工具栏只留画布与退出 |
| F39 | 侧栏五层 visible/locked；清层 confirm |
| F40 | 自由画：颜色+线宽；橡皮 hit-test：先 strokes 再 terrain |
| F41 | 宽高输入（步进 50）；自动保存开关默认开，`setInterval` 30s 写 `localStorage['snow_novel_map_draft_'+novelId]`；打开编辑地图时：若草稿比 detail 新则可提示恢复（本版：优先草稿进编辑器，**玩**仍只用 detail） |
| 只读 | `NovelPlay` 标题态：有 `story_map` 时显示「故事地图」→ 同组件 `readOnly`，无工具栏 |

未点作品「保存」时，独立「玩」与试玩不得读 localStorage 草稿（对齐 F14 / AC-P1-28/29）。

---

## 7. 后端关键实现

- `Validate`：字段长度、唯一起点、选项目标、互斥模式、图片选项非双空、解锁 CG/曲目前置素材、`set` 取值、`shake_level`、`call_id` 存在、`note`≤500；`story_map` 宽高范围与步进、印章 kind、清空非法 `node_id`。
- `Analyze`：BFS 自起点，含 choices / jump / branch / call 边；`end_call` 单独不算作出边。地图挂接不参与图可达性。
- `Save`：`n.Play = old.Play` 后再 Upsert；写入完整 `story_map`（可为 null）。
- Handler 绑参类型使用 `service/novel` 导出的文档别名，禁止 handler→repo。

---

## 8. 安全与隔离

| 项 | 做法 |
|----|------|
| 宝宝数据 | 零读写 |
| XSS | 正文当文本渲染，不用 `dangerouslySetInnerHTML`；闪烁色只进 CSS 变量并限制长度；地图文字注记同样文本绘制到 canvas |
| 删除 | 作品/节点二次确认；被引用节点禁止删（含 call 引用）；清地图层二次确认 |
| 鉴权 | 本版开放接口（与作品墙其它草稿能力一致）；后续若要登录再挂中间件 |
| RD018 | 小说地图不调用互动地图房间/战斗接口 |

---

## 9. 风险

| 风险 | 应对 |
|------|------|
| 外链图音失效 | 游玩坏图回退文案；音播放失败忽略 |
| JSON 并发写 | Store 进程内 mutex；单机足够 |
| 编辑页误用草稿试玩 | 试玩/分段强制 detail；AC-MVP-11 / AC-P1-14 |
| 子剧情假循环撑爆栈 | 上限 8；文档禁止手动跳回替代 end_call |
| 地图草稿与已保存稿混淆 | 玩/试玩只读 detail；AC-P1-28/29 |
| story_map 体积过大 | 单作品一图；不做位图底图，仅矢量/blob 描述 |

---

## 10. 测试

| 用例 | 位置 |
|------|------|
| 两条结局 + 死路/不可达 | `service/novel/novel_test.go` |
| 重名角色 / 坏目标拒绝 | 同上 |
| 分歧不算死路、图片选项、Save 保留存档 | 同上 |
| 呼叫边可达、set 校验、互斥 | 同上 |
| 被引用节点删除提示 | 前端删除逻辑 + 保存校验文案 |
| story_map 非法 node_id 被清空 | `novel_test.go` Save/Validate |
| 宽高越界拒绝或纠正 | 同上 |

自测命令：`cd back_end && go test ./service/novel/ -count=1`

---

## 11. 任务拆解

| 任务 | 交付物 | 对应 progress |
|------|--------|----------------|
| T1 数据与接口 | store + 6 个 /snow/novel/* | A～R 组后端 |
| T2 编辑器 | NovelEditor 四块分组 + 引用删除 | 节点/选项/橙光字段 |
| T3 游玩 | NovelPlay 数值/分歧/存档/鉴赏 | F07/F14/F15～F27 |
| T4 试玩只读已保存 | Editor 试玩 detail | R3 / AC-MVP-11 |
| T5 单测 | novel_test.go | 交付门禁 test= |
| T6 高级子集 | call/set/force_save/note/分段/查找替换/闪震 | F28～F34 分组 |
| T7 StoryMap 模型与校验 | `repo/novel` StoryMap + Validate node_id/尺寸 | F35～F41 后端 |
| T8 NovelStoryMap 编辑器 | 大陆/印章/线面文字/格网导出/图层/画笔/尺寸/草稿 | F35～F41 编写 |
| T9 游玩只读地图 | NovelPlay 标题「故事地图」readOnly | AC-P1-29 |

---

## 12. 参考链接

| 资料 | 链接 |
|------|------|
| PRD | [requirement.md](./requirement.md) |
| 橙光初级制作菜单 | https://www.66rpg.com/t_114/S6OKWDGr432.shtml |
| 橙光高级制作菜单 | https://www.66rpg.com/course/details/t_92/216.shtml |
| 易制地图 | https://www.makeamap.cn/ |
| 易制图层管理 | https://www.makeamap.cn/_book/3-di-tu-hui-zhi/36-tu-ceng-guan-li.html |
| 进度 | [progress.md](./progress.md) |

| 日期 | 版本 | 修改人 | 变更说明 |
|------|------|--------|----------|
| 2026-10-18 | v0.1 | 待定 | 首版覆盖 F01～F14 |
| 2026-10-18 | v0.2 | 待定 | 补 F15～F27 字段与 play_state |
| 2026-10-18 | v0.3 | 待定 | 按 RD005 补齐章节；试玩只读已保存；handler 不依赖 repo；节点编辑四块分组 |
| 2026-10-18 | v0.4 | 待定 | F28～F34：分段测试、set、呼叫子剧情、强制存档、注释、查找替换、闪震细项 |
| 2026-10-18 | v0.5 | 待定 | F35～F41：Novel.story_map、复用 InteractiveMap engine、本机草稿与游玩只读 |
