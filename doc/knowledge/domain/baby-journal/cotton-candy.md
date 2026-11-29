# 棉花糖家园（baby-journal 子主题）


> 说明：原 Web 棉花糖页已从 `front_end/snow_world` 移除；当前可运行工程为 [ios_app/cotton_candy](../../../../ios_app/cotton_candy/)。

> ⚠️ 差异标注：最后同步 2026-08-23：从纯 CSS 场景升级为 SVG + feTurbulence 手绘可爱风格，新增彩虹/气球/蘑菇/栅栏/贴纸等元素，引入 Google Fonts 4 款手写字体。

## 1. 功能说明

棉花糖家园（cotton-candy）是 Snow World 前端项目中的一个纯视觉动画页面。用户从导航栏一级 Tab「🍡 棉花糖」点击跳转后，进入 `/cotton-candy` 路由，看到一个**手绘可爱风格**的治愈系小世界：

**场景元素：**
- 天空层：手绘笑脸太阳（12 道光线+腮红+眼睛微笑）、3 朵手绘歪扭云（带手绘轮廓+描边纹理）、2 只手绘小鸟、六色手绘彩虹、2 个漂浮气球
- 地面层：手绘波浪起伏草地 + 40 根手绘草叶、7 朵带眼睛微笑的 5 瓣花（7 色循环）、10 只红白小蘑菇、粉色手绘蝴蝶 + 黄色手绘蜜蜂
- 建筑：红屋顶黄墙的手绘小房子（带虚线砖纹、发光窗、金色门把手、砖石台阶、门前花丛）、烟囱两股白烟（SVG path 动画）
- 互动：手绘木架秋千（虚线绳索摆动、粉色可爱座板），秋千上坐一只手绘大尾巴橘猫（粉耳朵内侧+胡须+腮红+微笑）
- 花园边界：手绘栅栏（20 节带钉尖顶木板）

**手绘质感装饰：**
- SVG `feTurbulence + feDisplacementMap` 定义 `#wobble` / `#wobbleStrong` 两组歪扭滤镜，作用于全部 SVG 路径 → 模拟手绘抖动
- 页面背景：多层 radial 渐变 + 45°/−45° 交叉斜纹 + 散布彩点 → 模拟素描本纸张
- 标题区：2 条粉色斜条纹和纸胶带（带虚线边缘 + ❀ 装饰）
- 场景外框：4 条彩色条纹胶带贴住四角（黄/蓝/绿/紫），场景本身歪扭圆角（30/28/32/26 px），双层手绘虚线边框
- 浮动装饰：8 个错峰浮动的星星 ✦ / 爱心 ♡ / 闪光 ✧ / 糖果 🍬 / 棒棒糖 🍭
- 标题文字：`Ma Shan Zheng` 毛笔手写体，七色彩虹渐变流动，两侧 🍡 摇摆动画，手绘波浪下划线（粉+蓝双线）
- 副标题：`Gaegu` 圆润手写体，虚线圆角胶囊背景，微旋转 −0.5°
- 底部贴纸栏：3 枚交互式手绘贴纸（歪扭圆角 + 虚线边框 + hover 弹跳缩放）：🌸 春天的小花园 / 🏠 温暖的家 / 🎀 棉花糖出品

主要作用：
- 丰富首页导航栏，增加生活气息/治愈风入口。
- 展示 **SVG + feTurbulence 手绘滤镜** 构建的高质量动画场景，不依赖位图图片资源，使用 Google Fonts 手写字体 CDN。

## 2. 外部边界

### 2.1 上游输入（进入本页面的入口）
| 入口 | 说明 |
|------|------|
| 首页导航栏 Navbar 一级 Tab「🍡 棉花糖」 | [components/Navbar.tsx](../../../../front_end/snow_world/src/components/Navbar.tsx) → `<Link to="/cotton-candy">` |
| 手动访问 URL `/cotton-candy` | React Router 路由匹配 |

### 2.2 下游调用（本页面对外部的依赖）
| 依赖 | 说明 |
|------|------|
| React + react-router-dom | Router 页面挂载、路由跳转 |
| 全局 Navbar / CatFollower / App.css | 跟随全局结构，不做改动 |
| 无后端接口 | 页面为完全纯前端渲染 |
| Google Fonts CDN | 引入 4 款手写风格字体：`Ma Shan Zheng`（毛笔中文）、`ZCOOL KuaiLe`（站酷快乐体）、`Gaegu`（韩文手写圆润体）、`Caveat`（英文花体）。见 [index.html](../../../../front_end/snow_world/index.html) `<link href="https://fonts.googleapis.com/css2?family=...">` |
| 无外部位图图片 | 所有场景元素均通过 SVG 矢量绘制 + CSS 渲染；不依赖本地或 CDN 位图资源（jpg/png/webp） |

> 边界说明：本领域**不包含**任何后端 HTTP API、不读写数据库、不调用 Gemini/ES/MQ 等外部服务。因此 base/http-api 与 base/storage-protocol 中均无对应条目。

## 3. 子领域组成

本领域只有一个子领域（棉花糖家园页面），无继续拆分。

## 4. 核心流程

```
用户点击 Navbar「🍡 棉花糖」
  → React Router 命中 /cotton-candy
  → 挂载 CottonCandyHome 组件
      ① 注入 SVG <defs>：#wobble / #wobbleStrong 手绘滤镜 + paperPattern + dottedGrid 图案
      ② 渲染浮动装饰层：8 个星星♡✦糖果🍭（decoFloat 6s 错峰浮动）
      ③ 渲染标题：
         - 两侧粉色条纹胶带 + ❀
         - 标题：左右 🍡（titleWobble 摇摆）+ 彩虹渐变流动文字（rainbowFlow 8s）
         - 手绘波浪下划线（粉+蓝双线）
         - 副标题：Gaegu 手写体 + 虚线胶囊背景
      ④ 渲染场景 scene（歪扭圆角外框 + 双层虚线内框 + 四角彩色胶带 + 纸张颗粒感）：
        sky 层：
          - SVG 渐变天空（蓝→粉→黄，手绘波浪下边缘）
          - 手绘笑脸太阳（sunPulse 呼吸缩放 + drop-shadow 暖光晕）
          - 3 朵手绘云（cloudDrift 46/62/80s 错峰飘移，SVG 轮廓+描边）
          - 2 只手绘小鸟（birdFly，SVG 折线翅膀）
          - 六色手绘彩虹（SVG path 并列描边）
          - 2 个气球🎈（balloonFloat 12s 漂浮）
        ground 层：
          - SVG 渐变草地（手绘波浪上边缘 + 40 根手绘草叶）
          - 7 朵带眼睛微笑花（flowerSway ±5° 摇摆，7 色）
          - 10 只红白小蘑菇（散布尺寸/旋转差异）
          - 粉色蝴蝶 + 黄色蜜蜂（butterflyFly 20s 折线，SVG 翅膀）
          house 子层：
            - 红屋顶（手绘三角+白色描边+虚线纹理）
            - 烟囱 + 两股白烟（smokeRise1/smokeRise2 SVG path 动画）
            - 黄墙（虚线砖纹）+ 棕门（半圆顶+金色门把手）
            - 左右发光窗（十字窗格 + 反光 + 右侧窗画爱心）
            - 砖石台阶 + 门前花丛
          swing 子层：
            - 手绘歪扭木架（加固拉杆 + 地面阴影）
            - 秋千整体（swingWhole ±15° 摆动）
              - 虚线双绳索 + 粉色手绘座板（虚线装饰线）
              - 大尾巴橘猫（catOnSwing ±10° 随摆晃动，粉耳朵+胡须+腮红）
          fence 子层：20 节手绘栅栏（尖顶+钉帽）
        外框：双层手绘虚线 doodle-svg 描边
      ⑤ 底部贴纸栏：3 枚交互式贴纸（hover 弹跳缩放）
  → CSS 动画无限循环播放
  → 用户可自由切换到其他 tab（Navbar 正常）
```

## 5. 数据模型

本页面无数据模型，无 props / 无 state 驱动。仅使用组件内 `Array.from({ length: N }).map` 循环生成：
- 太阳 12 道光线
- 7 朵花 / 10 只蘑菇
- 40 根草地草叶
- 20 节栅栏

## 6. 页面与路由

| 路由 | 页面组件 | 文件 | Navbar 入口 |
|------|---------|------|-------------|
| `/cotton-candy` | CottonCandyHome | `front_end/snow_world/.../CottonCandyHome.tsx`（Web 页已移除；现工程见 [ios_app/cotton_candy](../../../../ios_app/cotton_candy/)） | 一级 Tab「🍡 棉花糖」|

## 7. 样式与响应式

- **核心样式文件**：`front_end/snow_world/.../CottonCandyHome.css`（Web 页已移除；现工程见 [ios_app/cotton_candy](../../../../ios_app/cotton_candy/)）
- **字体引入文件**：[index.html](../../../../front_end/snow_world/index.html)（Google Fonts：Ma Shan Zheng / ZCOOL KuaiLe / Gaegu / Caveat）
- **手绘滤镜体系**：`#wobble`（scale=3）/ `#wobbleStrong`（scale=5）由组件内联 `<defs>` 注入
- **页面背景**：多层 radial-gradient + 交叉斜纹 + 散布彩点，模拟素描本纸张
- **字体栈**：
  - 标题主字：`Ma Shan Zheng` → `ZCOOL KuaiLe` → fallback
  - 副标题/贴纸：`Gaegu` → `Caveat` → fallback
  - 全局兜底：`PingFang SC`
- **响应式断点**：
  - `≥ 901px`：默认尺寸
  - `≤ 900px`：房子×0.75，秋千×0.75，彩虹缩小，胶带边缘内收
  - `≤ 768px`：房子×0.62，秋千×0.62，场景高 560px，云/花/胶带缩小，贴纸间距压缩
  - `≤ 520px`：房子×0.5，秋千×0.5，太阳 84px，场景高 480px，彩虹×0.5
- **暗色适配**：`prefers-color-scheme: dark` 下
  - 页面背景切换为暗紫褐 + 低饱和散点
  - 副标题胶囊改为半透明深色底 + 亮字
  - scene 内页纸底色保持 `#f0e8dc` 奶白（保证手绘元素对比）

## 8. 错误处理 / 降级

本页面不涉及异步加载、接口调用、权限等，因此无错误态。若 React Router 命中则直接渲染。
- Google Fonts 加载失败 → 由 `font-family` 栈自动 fallback 到系统字体（PingFang SC），不影响布局
- SVG filter 不支持的极老浏览器 → SVG 元素直接退化为直线描边显示，不缺失可见元素

## 9. 与其他领域的关系

| 领域 | 关系 |
|------|------|
| material（素材展示） | 同属前端展示类页面，不同路由，互不依赖 |
| es（ES 存储） | 同属前端展示，本领域无 iframe；两者通过 Navbar 并列 |
| main/architecture-modules | 其前端路由表含 `/cotton-candy`；§7 端口与外部服务含 Google Fonts CDN 条目 |
| rd/baby-journal/RD001-cotton-candy-home | 初始需求（场景基础版） |
| rd/RD004（建议新增） | 手绘可爱风格升级 |
