# RD028 个人博客 — 进度

对照 requirement.md / tech-design.md 拆成可单独验收的小需求。  
统计日：2026-11-18。完成标记只认仓库里已经落地的代码或已写完的文档。

## 总览

| 项 | 数量 |
|----|------|
| 小需求合计 | **32** |
| 已完成 | **32** |
| 未完成 | **0** |
| 完成率 | **100%**（32/32） |

标记：`[x]` 已完成，`[ ]` 未完成。

## 1. 文档骨架（4/4）

- [x] D1 创建 requirement.md、tech-design.md、progress.md、test-cases.md、index
- [x] D2 按功能写 requirement §4.2 / §7
- [x] D3 tech-design §2 / 接口 / 任务
- [x] D4 test-cases 骨架

## 2. 作品墙入口 F01（2/2）

- [x] A1 Profile 卡片「个人博客」
- [x] A2 App 路由 `/blog*`

## 3. 文章列表 F02（3/3）

- [x] B1 GET `/snow/blog/list`
- [x] B2 访客仅 published / 作者含草稿
- [x] B3 前端 BlogList

## 4. 编辑与自动保存 F03（4/4）

- [x] C1 POST `/snow/blog/save` + 表 blog_post
- [x] C2 TipTap 编辑器
- [x] C3 自动保存防抖
- [x] C4 状态条：草稿/已保存/已发布

## 5. 发布下架预览 F04（3/3）

- [x] D1 publish / unpublish API
- [x] D2 前端发布/下架按钮
- [x] D3 预览态（阅读样式）

## 6. 阅读页 F05（3/3）

- [x] E1 detail API（草稿权限）
- [x] E2 BlogRead 封面/排版/时长
- [x] E3 TOC（≥2 个 H2）

## 7. 修订历史 F06（3/3）

- [x] F1 blog_post_revision + 保留 30
- [x] F2 revisions / restore API
- [x] F3 编辑页修订抽屉

## 8. 阅读记录 F07（3/3）

- [x] G1 reading_history 表与 API
- [x] G2 阅读页上报进度
- [x] G3 `/blog/history` 页

## 9. 浏览数据 F08（3/3）

- [x] H1 view + view_daily / fingerprint
- [x] H2 stats API
- [x] H3 作者侧展示 PV/UV

## 10. 飞书对齐编辑 F09（4/4）

- [x] I1 TipTap 扩展：下划线/链接/高亮/任务/表格/图片
- [x] I2 `/` 快速插入菜单（中文名 + 拼音缩写）
- [x] I3 工具栏对齐飞书常用格式
- [x] I4 阅读页 docToHTML 渲染新格式

## 已完成明细

| 编号 | 完成依据 |
|------|----------|
| D1～D4 | `doc/rd/RD028-personal-blog/` |
| A1/A2 | `Profile.tsx`、`App.tsx` |
| B1～H3 | `back_end/projects/blog/**`、`front_end/snow_world/src/pages/Blog/**`、API 冒烟通过 |
| I1～I4 | `blogExtensions.ts`、`BlogSlashMenu.tsx`、`BlogEditor.tsx`、`blogContent.ts` |

## 建议的下一步

评审后将 RD028 登记进 `doc/rd/rd-index.md`；用户要求时再同步 knowledge domain/blog。
