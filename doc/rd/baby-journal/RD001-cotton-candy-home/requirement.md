# RD003 棉花糖家园 - 需求文档

## 1. 基本信息

| 字段 | 内容 |
|------|------|
| RD 编号 | RD003 |
| 需求名称 | 首页导航栏新增「棉花糖」Tab + 棉花糖家园动画页面 |
| 提出人 | 用户 |
| 负责人 | Agent |
| 创建日期 | 2026-08-23 |
| 预计上线 | 2026-08-23 |
| 状态 | 开发中 / 已落地 |

## 2. 背景与目标

### 2.1 需求背景

Snow World 现有导航 Tab 有：首页 / 个人主页 / 聊天 / 照片墙 / 世界地图 / 工具（下拉）/ 关于。用户希望增加一个更温馨、治愈风的入口，作为个人小世界的象征性页面，体现「家」的氛围。

### 2.2 业务目标

- 丰富主站导航，增加一个视觉化、有动效的一级 Tab。
- 用纯前端方式快速落地，不消耗后端能力与存储资源。
- 页面必须**有房子、有花园、有秋千**三大核心视觉元素，并具备流畅的循环动画。

## 3. 功能需求

### 3.1 用户故事

1. **U1**：作为访客，我希望在导航栏看到独立的「🍡 棉花糖」Tab，以便快速跳转。
2. **U2**：作为访客，我希望点击进入后看到一个治愈的小世界场景，有**房子 + 花园 + 秋千**，三个元素缺一不可。
3. **U3**：作为访客，我希望页面有动态感（云、烟、花摇、秋千摆、鸟和蝴蝶），而不是纯静态图。
4. **U4**：作为移动端用户，我希望场景在窄屏下不溢出、关键元素等比缩小。

### 3.2 功能列表

| 编号 | 功能点 | 优先级 | 说明 |
|-----|-------|-------|------|
| F01 | Navbar 新增一级 Tab「🍡 棉花糖」 | P0 | 位置：世界地图之后、工具之前；高亮逻辑与其他 Tab 一致 |
| F02 | 前端路由 `/cotton-candy` 挂载页面 | P0 | App.tsx 新增 Route，命中后渲染 CottonCandyHome |
| F03 | 房子绘制 | P0 | 含屋顶、烟囱、冒烟、墙体、门 + 门把、至少两扇窗户发光 |
| F04 | 花园绘制 | P0 | ≥8 朵花（5 色循环），≥12 草丛，带摇摆动画；至少一只蝴蝶/蜜蜂飞过 |
| F05 | 秋千绘制 | P0 | 两根支柱 + 横梁 + 两根绳索 + 粉色座板，摆动动画；可承载小猫 emoji 乘客 |
| F06 | 天空氛围 | P1 | 太阳呼吸、三朵云飘移、两只飞鸟；整体圆角场景框 + 外发光 |
| F07 | 标题彩虹渐变 | P1 | 「🍡 棉花糖家园 🍡」彩色渐变文字 |
| F08 | 响应式 / 暗色适配 | P1 | 窄屏 ≤768px 房子/秋千等比缩小；深色模式下副标题提亮 |

### 3.3 详细说明

- **实现约束**：纯 CSS + React，禁止外链图片；动画无限循环，时长错开避免卡顿感。
- **性能**：动画仅使用 transform / opacity / background-position，不触发重排。
- **无障碍**：文字可读，场景背景亮度足够，没有闪烁。
- **后端接口**：无。

## 4. 非功能需求

| 类型 | 要求 |
|------|------|
| 性能 | 首屏无大资源；60fps 可保持 |
| 兼容 | Chrome/Edge/Safari 最新版；iOS Safari |
| 安全 | 无网络请求、无第三方脚本 |
| 兼容 | 暗色模式保留可读性 |

## 5. 接口设计

无后端接口。页面不对外发起 fetch。

## 6. 数据设计

### 6.1 新增/变更表结构

无。纯前端实现，不写入/不读取 DB/ES。

### 6.2 数据迁移方案

无。

## 7. 技术方案

### 7.1 整体架构

```
Navbar Tab「🍡 棉花糖」
  → React Router /cotton-candy
    → CottonCandyHome 组件
        → 天空(sky) + 地面(ground) + 花园(garden) + 房子(house) + 秋千(swing)
          → 全部用 div + 伪元素 + CSS 关键帧绘制
```

### 7.2 核心模块

| 模块 | 实现方式 |
|------|---------|
| 房子 | 三角形屋顶（borders）、div 烟囱、smokeRise 白烟、窗户 windowGlow |
| 花园 | 花朵 5 色变量 + flowerSway 摇摆；tuft 草丛；butterflyFly 路径 |
| 秋千 | 支柱、横梁、swingRope 绳索摆动 + swingSeat 座位摆动 + catBob |
| 天空 | sunPulse 太阳 + cloudDrift 三朵云 + birdFly 两只鸟 |

### 7.3 依赖与风险

- 依赖：仅 react、react-router-dom（项目已有）。
- 风险：无。

## 8. 测试方案

| 测试项 | 测试内容 | 负责人 |
|-------|---------|-------|
| 路由跳转 | 点击 Tab 后 URL 变为 /cotton-candy，刷新仍可打开 | Agent |
| 动画播放 | 云、烟、花、秋千、蝴蝶/鸟、窗发光、彩虹文字均循环播放 | Agent |
| 三元素完整性 | 必须同时出现「房子 / 花园 / 秋千」三类元素 | Agent |
| 响应式 | 浏览器宽 ≤768px 元素等比缩小不溢出 | Agent |
| 构建检查 | `npm run build` 或至少 `npx tsc --noEmit` 无类型错误 | Agent |

## 9. 上线计划

### 9.1 发布步骤

1. 合并代码：`App.tsx`、`Navbar.tsx`、新增 `pages/CottonCandyHome.tsx` / `CottonCandyHome.css`
2. 本地运行 `npm run dev` 打开 `http://localhost:5173/cotton-candy` 验证。
3. 如需生产构建：`npm run build` + nginx 指向 dist。

### 9.2 回滚方案

- 回滚 App.tsx 中 import 与 Route 行。
- 回滚 Navbar.tsx 中新增 Tab 行。
- 可保留页面文件（不删除），避免 URL 被外部链接引用时报 404。

## 10. 附件

- 对应领域文档：[doc/knowledge/domain/baby-journal/cotton-candy.md](../../knowledge/domain/baby-journal/cotton-candy.md)
- 关联代码索引：[doc/knowledge/domain/baby-journal/knowledge-domain-baby-journal-index.md](../../knowledge/domain/baby-journal/knowledge-domain-baby-journal-index.md)
- 架构文档 §6 前端路由表：[doc/knowledge/main/architecture-modules.md](../../knowledge/main/architecture-modules.md)


## 验收（历史补齐）

| AC | 验收项 | 预期 |
|----|--------|------|
| AC-LEGACY | 需求文档可被门禁读取 | 含功能编号与本验收节 |
