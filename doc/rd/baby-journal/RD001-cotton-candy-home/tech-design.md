# RD003 棉花糖家园 - 技术设计文档（Tech Design）

> 前置阅读：[requirement.md](./requirement.md)  
> 配套：[progress.md](./progress.md) · [test-cases.md](./test-cases.md)  
> 状态：`历史补齐`（从 requirement §7 技术方案迁出）

---

## 1. 技术卡片

| 字段 | 内容 |
|------|------|
| 对应 RD | RD003 |
| 当前状态 | 已落地 / 文档历史补齐 |

---

## 2. 需求映射

| PRD F | 功能 | 落点 |
|-------|------|------|
| F01 | Navbar「棉花糖」Tab | Navbar.tsx |
| F02 | 路由 `/cotton-candy` | App.tsx → CottonCandyHome |
| F03 | 房子绘制 | CottonCandyHome.css |
| F04 | 花园绘制 | 同上 |
| F05 | 秋千绘制 | 同上 |
| F06 | 天空氛围 | 同上 |
| F07 | 标题彩虹渐变 | 同上 |
| F08 | 响应式 / 暗色 | 媒体查询 + 暗色变量 |

---

## 3. 系统架构

```text
Navbar Tab「棉花糖」
  → React Router /cotton-candy
    → CottonCandyHome
        → 天空 + 地面 + 花园 + 房子 + 秋千（div + 伪元素 + CSS 关键帧）
```

纯前端，无后端、无 DB。

---

## 4. 技术方案说明

- 约束：纯 CSS + React，禁止外链图片；动画仅用 transform / opacity / background-position
- 模块：房子（屋顶/烟囱/冒烟/窗发光）、花园（花摇摆/草丛/蝴蝶）、秋千（绳索+座位摆动）、天空（太阳/云/鸟）
- 依赖：react、react-router-dom（已有）

---

## 5. 接口协议

本 RD **无新增 HTTP 接口**。

---

## 6. 变更记录

| 日期 | 说明 |
|------|------|
| 2026-11-14 | 历史补齐 tech-design |
