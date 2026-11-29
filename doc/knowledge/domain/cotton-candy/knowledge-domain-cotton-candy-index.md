# knowledge-domain-cotton-candy 索引

棉花糖家园动画页面领域（纯前端展示）。

子领域索引：记录 cotton-candy 子领域的关联代码、文档与资源。

## 1. 核心页面与样式

| 类型 | 文件 | 作用 |
|------|------|------|
| 页面组件 | `front_end/snow_world/.../CottonCandyHome.tsx`（Web 页已移除；现工程见 [ios_app/cotton_candy](../../../../ios_app/cotton_candy/)） | 棉花糖家园主组件（SVG 绘制：天空渐变/笑脸太阳/歪扭云/小鸟/彩虹/气球/草地/带笑花/蘑菇/蝴蝶蜜蜂/手绘房子/烟囱白烟/秋千+大尾巴橘猫/栅栏；SVG defs 注入手绘滤镜 + paper/dottedGrid 图案；浮动装饰/胶带/贴纸结构） |
| 样式文件 | `front_end/snow_world/.../CottonCandyHome.css`（Web 页已移除；现工程见 [ios_app/cotton_candy](../../../../ios_app/cotton_candy/)） | 手绘纸张质感背景、和纸胶带装饰、手绘虚线圆角外框、SVG 滤镜配合的动画系统、4 档响应式断点、暗色模式适配 |
| 全局字体引入 | [front_end/snow_world/index.html](../../../../front_end/snow_world/index.html) | `<head>` 内引入 Google Fonts CDN：Ma Shan Zheng / ZCOOL KuaiLe / Gaegu / Caveat；`lang` 改为 `zh-CN` |

## 2. 挂载与入口

| 类型 | 文件 | 作用 |
|------|------|------|
| 路由注册 | [front_end/snow_world/src/App.tsx](../../../../front_end/snow_world/src/App.tsx) | `<Route path="/cotton-candy" element={<CottonCandyHome />} />` + import |
| 导航入口 | [front_end/snow_world/src/components/Navbar.tsx](../../../../front_end/snow_world/src/components/Navbar.tsx) | 一级 Tab「🍡 棉花糖」→ Link to="/cotton-candy" + active 判断 |
| 样式入口 | `front_end/snow_world/.../CottonCandyHome.tsx`（Web 页已移除；现工程见 [ios_app/cotton_candy](../../../../ios_app/cotton_candy/)） | `import './CottonCandyHome.css'` |
| 字体入口 | [front_end/snow_world/index.html](../../../../front_end/snow_world/index.html) | `<link rel="preconnect">` + `<link href="...fonts.googleapis.com/css2?family=Ma+Shan+Zheng&family=ZCOOL+KuaiLe&family=Gaegu:wght@400;700&family=Caveat:wght@400;600;700&display=swap">` |

## 3. 动画清单

| 动画名 | 关键帧 | 作用 | 位置 |
|--------|-------|------|------|
| rainbowFlow | background-position 0% → 200% 线性 | 标题 7 色彩虹渐变文字 8s 循环流动 | CSS .title-text |
| titleWobble | rotate ±8° + translateY ±6px | 标题两侧 🍡 错峰摇摆（3s） | CSS .title-wobble |
| sunPulse | scale 1 ↔ 1.07 + 小旋转 | 手绘笑脸太阳呼吸发光（4.5s） | CSS .sun-wrap |
| cloudDrift | translateX 0 → 145vw 线性 | 3 朵手绘云飘移（46/62/80s 错峰） | CSS .cloud-1/2/3 |
| birdFly | left -10% → 110% + translateY + rotate | 2 只手绘小鸟飞（16s 错峰） | CSS .bird-1/2 |
| balloonFloat | translateY ±24px + rotate ±6° | 2 个气球 🎈 漂浮（12s 错峰） | CSS .balloon.b-1/b-2 |
| smokeRise1 / smokeRise2 | translate + scale + opacity 消散 | 烟囱 2 股白烟 SVG path（5.5s 错峰） | CSS .smoke-path-1/2 |
| flowerSway | rotate ±5° | 7 朵花错峰摇摆（4.2s） | CSS .flower-1~7 |
| butterflyFly | 多点路径 left + translateY + scaleX(±1) | 蝴蝶/蜜蜂 20s 折线穿越花园 | CSS .butterfly.b1/b2 |
| swingWhole | rotate ±15° | 秋千绳索+座板+橘猫整体摆动（3.4s） | CSS .swing-animation |
| catOnSwing | rotate ±10° + translateY | 橘猫随摆动同步晃动（3.4s） | CSS .swing-cat-svg |
| decoFloat | translateY ±14px + rotate ±6° | 8 个浮动装饰（星星♡✦糖果🍭）6s 错峰 | CSS .deco.s1/h1/sp1…c1/lp1 |
| sticker:hover | translateY -4px + rotate + scale(1.05) | 底部 3 张贴纸鼠标悬停弹跳 | CSS .sticker:hover |

## 4. SVG 滤镜 & 图案体系

| ID | 类型 | 参数 | 作用对象 |
|----|------|------|----------|
| `#wobble` | feTurbulence + feDisplacementMap | baseFrequency=0.02, numOctaves=3, scale=3 | 草地路径、花茎花瓣、栅栏、蝴蝶、鸟、彩虹（一般线条） |
| `#wobbleStrong` | feTurbulence + feDisplacementMap | baseFrequency=0.03, numOctaves=2, scale=5 | 云轮廓、太阳形状、房子整体、秋千整体（粗线条需要更明显歪扭） |
| `#paperTexture` | feTurbulence + feColorMatrix + feBlend | baseFrequency=0.9, opacity=0.08 | 预留备用（纸张叠加） |
| `#crayon` | feTurbulence + feDisplacementMap | baseFrequency=0.5, scale=1.5 | 预留备用（蜡笔质感） |
| `url(#paperPattern)` | SVG pattern | 100×100 纸张颗粒 | 预留备用 |
| `url(#dottedGrid)` | SVG pattern | 24×24 粉色圆点网格 | 预留备用 |
| `url(#skyGrad)` | linearGradient | 蓝 #bde3ff → 粉 #ffe0f0 → 黄 #fff5d6 | .sky-svg 渐变天空 |
| `url(#grassGrad)` | linearGradient | 浅绿 #a8e6a0 → 中绿 #7ccd7c → 深绿 #5fb85f | .ground-svg 渐变草地 |
| `url(#sunShine)` | radialGradient | 淡黄 #fff8c4 → transparent（35%/35% 起） | 太阳内部高光叠层 |

## 5. 新增场景元素对照表（基础版 → 手绘升级版）

| 元素 | 基础版（纯 CSS div） | 手绘升级版（SVG + 滤镜） |
|------|---------------------|--------------------------|
| 太阳 | 纯径向渐变圆 + 光晕 | SVG 圆形 + 12 道光线 + 眼睛 + 微笑嘴 + 腮红 |
| 云 | `::before/::after` 拼 3 圆 | 独立 SVG path，手绘闭合轮廓 + 描边阴影 + 纹理线 |
| 鸟 | emoji 🕊 / 🐦 | SVG M/Q 折线翅膀，无填充单线条 |
| 花 | 5 div 花瓣 + div 花蕊 | SVG 5 ellipse 花瓣（rotate 72°×5）+ 花茎 Q 曲线 + 叶子 + 眼睛微笑花蕊 |
| 房子 | div 拼屋顶/墙/门/窗（无虚线砖纹） | SVG 三角屋顶（描边+高光+纹理）+ 虚线砖纹墙 + 砖台阶 + 门前花丛 + 右窗画爱心 |
| 秋千猫 | emoji 🐈 | 完整橘猫 SVG：圆头+三角耳（粉内侧）+ 眼睛高光 + 粉鼻 + 胡须 + 腮红 + 大卷尾巴 |
| 花园地面 | 径向渐变 grass 点 | SVG 40 根手绘草叶（三路分叉 M 曲线） |
| 花园装饰 | — 无 | 10 只红白小蘑菇、七色 🌈 彩虹、2 只气球 🎈、手绘栅栏 20 节、手绘蝴蝶+蜜蜂 |
| 装饰层 | — 无 | 四角彩色胶带、标题胶带、浮动星星爱心糖果、底部贴纸栏、双层虚线手绘外框、纸张颗粒背景 |

## 6. 关联文档

| 文档 | 作用 |
|------|------|
| [overview.md](./overview.md) | 子领域功能、边界、核心流程（§7 响应式含 520/768/900 三档断点 + 暗色模式） |
| 上级 [knowledge-domain-index.md](../knowledge-domain-index.md) | 领域列表总入口（含 cotton-candy 条目） |
| 需求 [rd/RD003-cotton-candy-home/](../../../rd/RD003-cotton-candy-home/) | 初始需求（基础版场景） |
| 需求 rd/RD004（建议新增） | 手绘可爱风格升级需求 |
| 架构 [main/architecture-modules.md](../../main/architecture-modules.md) | 前端路由表 §6 + 外部服务依赖 §7（Google Fonts CDN） |
