# RD007 网页桌面宠物 - 技术设计文档（Tech Design）

> 文档类型：**技术设计文档 (Tech Design)**。范围以 [requirement.md](./requirement.md) §2.3 为准。
> 关键词：**React · Rive · 2D 动画 · 动画包导入 · 行为状态机 · IndexedDB**
> 状态标签：`草稿`

---

## 1. 技术卡片（TL;DR）

| 字段 | 内容 |
|------|------|
| 对应 RD | RD007（同目录 `requirement.md`） |
| 设计文档名称 | 网页桌面宠物 技术设计 |
| 技术负责人 | 待定 |
| 创建日期 | 2026-09-26 |
| 版本号 | v0.4 |
| 当前状态 | `草稿` |
| **涉及端** | 前端 React + TypeScript。无后端、无小程序、无桌面壳 |
| **涉及存储** | `localStorage` 存收起、档位、当前皮肤。导入的动画包装 IndexedDB。无 MySQL |
| **新增外部依赖** | `@rive-app/canvas`（主引擎）。可选 `@rive-app/react-canvas` 仅用于开发期试片。不引入 Live2D / Spine |
| **预估工期** | 前端 5.5 人日 + 默认小狗 Rive 制作 1～2 人日 + 联调 0.5 人日 ≈ **7～8 人日** |
| 相关 PR | 开发完再补 |

方案一句话：行为（追、躲、拖、抛）自己写；画面交给 **Rive** 播 2D 骨骼 / 网格动画。访客可以导入自己的动画包（`.riv`、Lottie JSON、或连帧包），本机保存后立刻生效。

选型结论（相对 v0.3「零依赖换图」）：

| 目标 | 怎么达到 |
|------|----------|
| 2D 效果 | 默认小狗是 Rive 文件：骨骼、形变、状态机、耳朵晃动。不是单张 SVG 翻转 |
| 自己导入定义动画 | 统一 **Pet Animation Pack**。支持 `rive` / `lottie` / `spritesheet` 三种引擎字段 |
| 不挡页面、会追会抛 | 行为层仍是自研 rAF，与动画引擎解耦 |

---

## 2. 需求映射（WHAT → HOW）

| PRD F 编号 | 功能名称 | 对应章节 | 落点 |
|-----------|---------|----------|------|
| F01 | 全站一只视口宠物 | §3、§7 | `App.tsx` 在 `Routes` 外渲染 `DesktopPet` |
| F02 | 追指针 | §4.1 | `behaviorLoop.ts` |
| F03 | 空闲打哈欠与睡觉 | §4.2 | 行为层设 `action`，动画层播对应输入 |
| F04 | 短按切换行为 | §4.3 | `snow_pet_mode` |
| F05 | 拖拽、抛出、下落 | §4.4 | 行为层物理 + 动画层 `drag`/`fall`/`land` |
| F06 | 收起与叫出 | §4.5 | `snow_pet_hidden`；收起时停掉 Rive |
| F07 | 不挡住页面 | §4.6 | Canvas 热区 `pointer-events` |
| F10 | 2D 外观与动画导入 | §5、§6 | Pack 协议 + 外观面板 + IndexedDB |
| F08 | 贴边爬 | §4.7 | MVP 不做 |
| F09 | 短句气泡 | — | 不做 |

---

## 3. 整体架构

```
App.tsx
  Navbar / Routes
  DesktopPet
        │
        ├─ BehaviorController（自研）
        │     rAF：指针、追躲、拖抛、视口碰撞
        │     产出：{ x, y, facing, action, mode }
        │
        ├─ AnimPlayer（适配层）
        │     ├─ RivePlayer     ← 默认 + 导入 .riv
        │     ├─ LottiePlayer   ← 导入 AE/Lottie JSON（第二引擎）
        │     └─ SpritePlayer   ← 导入连帧包（兜底）
        │
        ├─ StylePanel：选内置 / 导入 pack / 恢复默认
        ├─ localStorage：hidden、mode、skinId、scale
        └─ IndexedDB：导入的 pack 二进制
```

原则：

1. **行为与动画分开。** Rive 不管宠物在屏幕上跑到哪，只负责「这一刻长什么样」。
2. **一种动作名，三种播法。** `walk` 对 Rive 是状态机输入，对 Lottie 是播某段 JSON，对连帧是切图。
3. **不经过 Gin。** 导入文件不上传服务器。

和现有 `CatFollower`：删除。默认形象不再用乌龟 SVG。

---

## 4. 行为与物理

与 v0.3 相同的追 / 躲 / 空闲 / 短按 / 拖抛 / 收起 / 触屏 / 减少动态，见下方要点。动画侧只接收 `action` 与 `facing`。

### 4.1 追与躲

- 速度约 220 px/s；距指针 < 28 px 进入 `stand`。
- 移动中 `action = walk`，停下 `stand`。
- 朝左时：优先把 Rive 状态机里的 `facing`（Number，-1/1）设成 -1；没有该输入时，外层容器 `scaleX(-1)`。

### 4.2 空闲

静止约 4 秒 → `yawn` 1.5 秒 → `sleep`。指针再动则回到追 / 躲。

### 4.3 短按换档

`chase → flee → rest → chase`，写入 `snow_pet_mode`。

### 4.4 拖拽、抛出、下落

拖 `drag`，空中 `fall`，落地 `land`（约 180 ms）再 `stand`。物理参数与 v0.3 相同：重力 1800 px/s²，碰边反弹衰减。

### 4.5 收起

隐藏时 `AnimPlayer.destroy()`，释放 WASM / Canvas。叫出再加载当前 pack。

### 4.6 事件与层级

```css
.desktop-pet { position: fixed; z-index: 40; pointer-events: none; }
.desktop-pet__hit canvas,
.desktop-pet__toggle { pointer-events: auto; }
```

热区默认 128×128（Rive 画布），缩放 0.6～1.6 时夹在 80～200 px。

### 4.7～4.8

贴边爬不做。触屏不追躲。`prefers-reduced-motion: reduce` 时行为停住，动画播一帧 `stand` 或停在当前帧。

---

## 5. 2D 动画引擎选型

### 5.1 为什么主引擎用 Rive

| 候选项 | 2D 能力 | 导入自定义 | 许可与成本 | 结论 |
|--------|---------|------------|------------|------|
| **Rive** | 骨骼、网格、混合、状态机、运行时输入 | 访客导入自己的 `.riv` | 运行时 **MIT**。团队导出默认小狗需 **Cadet**（约 $9/月起）。已导出的文件不回连订阅 | **采用为主引擎** |
| Lottie | 矢量时间轴，2D 很强，缺骨骼交互状态机 | 导入 `.json` | 运行时 **MIT**，无导出订阅 | **第二引擎**，适合 AE 工作流 |
| 连帧 / 精灵图 | 弱 2D（切帧） | 导入图 + manifest | 无库 | **兜底**，保证不会「完全播不了」 |
| Inochi2D | 接近 Live2D 的网格形变 | 导入模型 | BSD。网页 WASM 工具链仍重 | 本版不做；许可干净，成熟后再评 |
| Live2D | 看板娘级 2D | 导入 `.moc3` 易落入「扩展性应用」 | 专有 Core + 发布许可 | **不采用**（§9） |
| Spine | 工业级 2D 骨骼 | 需 Spine 工程 | 运行时**不是**开源，分发要 Editor 许可证 | **不采用** |

Rive 负责「看起来是 2D 角色」；自研行为负责「在网页里生活」。两者用动作名对齐。

### 5.2 默认小狗（内置 pack）

路径：`front_end/snow_world/public/pets/puppy/puppy.riv`

编辑器内约定（做资源的人必须遵守）：

| 项 | 约定值 |
|----|--------|
| Artboard | `Pet` |
| State Machine | `PetSM` |
| Trigger 输入 | `stand` `walk` `yawn` `sleep` `drag` `fall` `land`（也可用一个 `action` 枚举 Number，见下） |
| 推荐 Number 输入 | `action`：0 stand / 1 walk / 2 yawn / 3 sleep / 4 drag / 5 fall / 6 land |
| 推荐 Number 输入 | `facing`：1 右，-1 左 |
| 推荐 Boolean | `awake`：睡觉时 false |

实现上优先写 Number `action`（一次赋值切状态，避免七个 Trigger 漏接）。若导入的第三方 `.riv` 只有 Trigger，适配层按名字 `fire()`。

团队需要 Cadet（或以上）才能把默认小狗 Export for runtime。运行时包 `@rive-app/canvas`（或体积允许时的 `canvas-lite`）是 MIT，装进仓库不收费。

### 5.3 运行时接入

用命令式 API，挂在行为循环旁边，避免 React 每帧重渲染：

```ts
// 伪代码
import { Rive, Fit, Layout, RuntimeLoader } from '@rive-app/canvas'

const rive = new Rive({
  src: urlOrArrayBuffer,
  canvas,
  autoplay: true,
  stateMachines: 'PetSM',
  layout: new Layout({ fit: Fit.Contain }),
  onLoad: () => {
    rive.resizeDrawingSurfaceToCanvas()
    // 缓存 stateMachineInputs('PetSM')
  },
})

function setAction(action: PetAction) {
  const input = inputs.find(i => i.name === 'action')
  if (input) input.value = ACTION_CODE[action]
  else inputs.find(i => i.name === action)?.fire()
}
```

依赖选择：

| 包 | 用途 |
|----|------|
| `@rive-app/canvas` | 正式依赖。Canvas 渲染，覆盖本站目标浏览器 |
| `@rive-app/canvas-lite` | 若默认小狗不用 Text / Audio / Layout 高级特性，可换成它减包体 |
| `@rive-app/webgl2` | 默认不采用；除非出现 Canvas 性能不够 |
| `@rive-app/react-canvas` | 不进生产路径。行为在 rAF 里，不适合每帧走 Hook |

Lottie 第二引擎用 `lottie-web`（MIT），按需动态 `import()`，只有用户导入了 Lottie pack 才加载。

---

## 6. 动画包（导入协议）

访客「自己定义动画」= 制作或拿到一个 **Pet Animation Pack**，在外观面板里导入。文件只存本机。

### 6.1 包形态

两种交付方式，解析后得到同一结构：

1. **单文件**：`*.riv` → 自动包成 `{ engine: 'rive', entry: file }`
2. **ZIP**：内含 `pet.pack.json` + 资源文件

`pet.pack.json`：

```json
{
  "id": "my-dog",
  "name": "我的小狗",
  "engine": "rive",
  "version": 1,
  "hit": 128,
  "rive": {
    "file": "pet.riv",
    "artboard": "Pet",
    "stateMachine": "PetSM",
    "actionInput": "action",
    "facingInput": "facing",
    "actionMap": {
      "stand": 0,
      "walk": 1,
      "yawn": 2,
      "sleep": 3,
      "drag": 4,
      "fall": 5,
      "land": 6
    }
  }
}
```

Lottie 包：

```json
{
  "id": "ae-dog",
  "name": "AE 小狗",
  "engine": "lottie",
  "version": 1,
  "hit": 128,
  "lottie": {
    "stand": "stand.json",
    "walk": "walk.json",
    "yawn": "yawn.json",
    "sleep": "sleep.json",
    "drag": "drag.json",
    "fall": "fall.json",
    "land": "land.json"
  }
}
```

连帧包：

```json
{
  "id": "pixel-dog",
  "name": "像素狗",
  "engine": "spritesheet",
  "version": 1,
  "hit": 96,
  "sprites": {
    "stand": { "file": "stand.png", "frames": 1, "fps": 1 },
    "walk": { "file": "walk.png", "frames": 4, "fps": 8 }
  }
}
```

缺的动作：回落到 `stand`；再缺则用内置默认小狗。

### 6.2 校验与限额

| 规则 | 值 |
|------|-----|
| 允许扩展名 | `.riv`、`.zip`、`.json`（单段 Lottie，仅作某一个动作的快速替换时另见面板） |
| ZIP 解压后合计 | ≤ 12 MB |
| 单个 `.riv` | ≤ 8 MB |
| 单个 Lottie JSON | ≤ 2 MB |
| ZIP 内文件数 | ≤ 64 |
| `engine` | 仅 `rive` \| `lottie` \| `spritesheet` |
| 路径 | 禁止 `..`，全部相对包根目录 |

校验失败：面板提示原因，不写入 IndexedDB。

**不接受**：`.moc3` / Live2D 模型、Spine `.skel`、可执行脚本、HTML。

### 6.3 外观面板能力

1. 使用内置 `puppy`（Rive）。
2. 导入 `.riv` 或 `.zip` pack。
3. 调整显示缩放 0.6～1.6。
4. （可选增强）对当前 pack 的某个动作，单独替换成一段 Lottie 或一张连帧——写入该 pack 的覆盖层，不改原文件。
5. 恢复默认：删导入数据，回到 `puppy.riv`。
6. 导出当前 pack 元数据说明（给制作者看的动作名表），不包含他人版权素材。

面板打开时暂停追击。

### 6.4 制作者怎么「定义动画」

| 引擎 | 怎么做 |
|------|--------|
| Rive | 在 [Rive Editor](https://rive.app) 按 §5.2 建 Artboard 与 `PetSM`，付费档 Export `.riv`，本站导入 |
| Lottie | AE + Bodymovin，每个动作导出 JSON，打进 ZIP + `pet.pack.json` |
| 连帧 | 横向 sprite sheet + `pet.pack.json` |

站内不提供骨骼编辑器。定义动画在外部工具完成，本站只负责校验、存储、播放。

---

## 7. 数据

无 MySQL、无新 HTTP 接口。

| 键 | 值 |
|----|-----|
| `snow_pet_hidden` | `'1'` 或不存在 |
| `snow_pet_mode` | `chase` \| `flee` \| `rest` |
| `snow_pet_skin` | `builtin:puppy` 或 `import:<id>` |
| `snow_pet_scale` | `0.6`～`1.6` |

IndexedDB 库 `snow_pet`：

| 仓库 | 键 | 值 |
|------|-----|-----|
| `packs` | pack id | `{ meta: PetPackMeta, blobs: Record<path, Blob> }` |
| `active` | `'current'` | `{ packId }` |

加载顺序：`active` → `packs` → 拼 Object URL 或把 `.riv` 的 ArrayBuffer 交给 Rive → 失败则内置 `puppy.riv`。

---

## 8. 文件落点

| 路径 | 动作 |
|------|------|
| `front_end/snow_world/src/components/pet/DesktopPet.tsx` | 组装行为 + 动画 + 面板 |
| `front_end/snow_world/src/components/pet/behaviorLoop.ts` | 追躲拖抛 |
| `front_end/snow_world/src/components/pet/anim/AnimPlayer.ts` | 按 engine 分发 |
| `front_end/snow_world/src/components/pet/anim/RivePlayer.ts` | Rive 命令式封装 |
| `front_end/snow_world/src/components/pet/anim/LottiePlayer.ts` | 动态加载 lottie-web |
| `front_end/snow_world/src/components/pet/anim/SpritePlayer.ts` | 连帧兜底 |
| `front_end/snow_world/src/components/pet/pack/parsePack.ts` | ZIP / riv / JSON 解析与校验 |
| `front_end/snow_world/src/components/pet/pack/packStore.ts` | IndexedDB |
| `front_end/snow_world/src/components/pet/DesktopPetStyle.tsx` | 外观与导入 |
| `front_end/snow_world/src/components/pet/DesktopPet.css` | 定位、热区 |
| `front_end/snow_world/public/pets/puppy/puppy.riv` | 默认 2D 小狗 |
| `front_end/snow_world/public/pets/puppy/pet.pack.json` | 内置 pack 描述（可选，代码内也可写死） |
| `front_end/snow_world/package.json` | 增加 `@rive-app/canvas`；`lottie-web` 建议也写入依赖以便动态 import 解析稳定 |
| `front_end/snow_world/src/App.tsx` | 挂载 |
| `CatFollower.*` | 删除 |

不改 `router.go`、MySQL、`api.ts`。

---

## 9. Live2D（维持不采用）

完整利弊仍见历史调研结论，本版不变：

- 不安装 Cubism Core / Framework / `pixi-live2d-display`。
- 不接受访客导入 `.moc3`（易触及扩展性应用与专有再分发条款）。
- 若未来只播**站方自制**且已签发布许可的模型，可另开需求加 `Live2dPlayer`，挂在同一 `AnimPlayer` 接口上。

---

## 10. 其他库（相对本版的位置）

| 库 | 本版角色 |
|----|----------|
| Rive 运行时 | **主依赖** |
| lottie-web | 第二引擎，随 Lottie pack 使用 |
| PixiJS / Phaser | 不引入 |
| Inochi2D | 不引入；网页成熟后可作第三引擎候选 |
| DragonBones | 不引入 |
| Spine | 不引入 |
| GSAP | 不引入；位移自研 |

---

## 11. 风险与约束

| 风险 | 应对 |
|------|------|
| 默认小狗无法免费 Export | 项目侧开 Cadet；或首版用 Lottie 内置包顶上，Rive 文件后补。文档不假装免费档能出正式 `.riv` |
| 导入恶意 ZIP | 只解白名单扩展名、限大小与文件数、禁止 `..`；不 `eval` |
| Rive 包体增大首屏 | `canvas-lite` 评估；宠物组件 `requestIdleCallback` / 空闲后再 `new Rive`；收起不加载 |
| 第三方 `.riv` 没有 `PetSM` | 校验 `pet.pack.json`；缺失时尝试第一个 state machine，并对不上的动作回落 `stand`，面板提示「动作未映射」 |
| 用户以为能在网页里绑骨 | FAQ：动画在 Rive / AE 里做，本站只导入 |
| WebGL / Canvas 与弹层 | `z-index: 40`；减少动态时停 tick |
| 配额 | IndexedDB 12 MB 上限；超出拒绝导入 |

性能：行为 rAF 与 Rive 自有 tick 并存。坐标仍只写 DOM/`transform`，不 `setState`。用作品墙滚动做一次性能抽样。

---

## 12. 测试

手工对齐 PRD §7，并增加：

| 编号 | 步骤 | 期望 |
|------|------|------|
| AC-TECH-01 | 默认小狗加载 | Canvas 可见，走、睡、抛时动画切换，不是静图翻转而已 |
| AC-TECH-02 | 导入符合约定的 `.riv` | 刷新后仍是该形象，追抛仍可用 |
| AC-TECH-03 | 导入 Lottie ZIP | 各动作切换对应 JSON；缺的动作回落 stand |
| AC-TECH-04 | 导入超限 ZIP | 拒绝并提示，不写入 |
| AC-TECH-05 | 恢复默认 | 回到 `puppy.riv`，导入项清除 |
| AC-TECH-06 | 收起再叫出 | Rive 实例释放后再创建，无泄漏到多次 Canvas |

纯函数单测：`parsePack` 路径穿越、大小、engine 枚举、`actionMap` 缺键回落。

---

## 13. 发布与回滚

- 前端发版；无服务端开关。
- 依赖 Cadet 仅影响**制作**默认 `.riv`，不影响已进仓库的文件播放。
- 回滚：去掉 `<DesktopPet />`，卸载 `@rive-app/canvas`。访客 IndexedDB 可残留，无读则无影响。

---

## 14. 任务

| 任务 | 人日 |
|------|------|
| BehaviorController（追躲拖抛收起） | 1.5 |
| AnimPlayer 接口 + RivePlayer | 1.5 |
| LottiePlayer + SpritePlayer 兜底 | 1 |
| pack 协议、ZIP 解析、校验、IndexedDB | 1.5 |
| 外观面板导入 / 恢复 / 缩放 | 1 |
| 默认小狗 Rive 制作（含 Cadet 导出） | 1～2 |
| 挂到 App、删 CatFollower、AC 走查 | 0.5 |
| 合计 | **约 7～8** |

---

## 15. 变更记录

| 日期 | 版本 | 修改人 | 变更说明 |
|------|------|--------|----------|
| 2026-09-26 | v0.1 | 待定 | 零依赖视口宠物初稿 |
| 2026-09-26 | v0.2 | 待定 | 默认小狗；换图自定义；Live2D 评估 |
| 2026-09-26 | v0.3 | 待定 | 补开源库调研，仍零依赖 |
| 2026-09-26 | v0.4 | 待定 | **重设计**：Rive 做 2D 主引擎；Pet Animation Pack 支持导入 rive / lottie / spritesheet；行为与动画解耦 |
