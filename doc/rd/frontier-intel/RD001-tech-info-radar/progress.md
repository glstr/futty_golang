# RD027 技术信息雷达 — 进度

对照 requirement.md / tech-design.md 拆成可单独验收的小需求。  
统计日：2026-11-15。完成标记只认仓库里已经落地的代码或已写完的文档。

## 总览

| 项 | 数量 |
|----|------|
| 小需求合计 | **18** |
| 已完成 | **18** |
| 未完成 | **0** |
| 完成率 | **100%**（18/18） |

标记：`[x]` 已完成，`[ ]` 未完成。

## 1. 文档骨架（4/4）

- [x] D1 创建 requirement.md、tech-design.md、progress.md、test-cases.md、index
- [x] D2 按功能写 requirement §4.2 / §7
- [x] D3 tech-design §2 / 接口 / 任务
- [x] D4 test-cases 骨架

## 2. 作品墙入口 F01（2/2）

- [x] L-F01 历史补齐勾选行

- [x] A1 Profile 卡片「技术信息」
- [x] A2 App 路由 `/tech-info`

## 3. 四块切换 F02（1/1）

- [x] L-F02 历史补齐勾选行

- [x] B1 页内 compute/network/storage/ai Tab

## 4. 列表五维 F03（2/2）

- [x] L-F03 历史补齐勾选行

- [x] C1 GET list API
- [x] C2 前端卡片展示五维与 pending

## 5. 立即获取 F04（3/3）

- [x] L-F04 历史补齐勾选行

- [x] D1 channels.json + rpc 拉取
- [x] D2 POST run 每类 ≤5 新条目
- [x] D3 前端立即获取按钮

## 6. 定期调度 F05（2/2）

- [x] L-F05 历史补齐勾选行

- [x] E1 PUT schedule + StartScheduler
- [x] E2 前端调度控件

## 7. Agent 摘要 F06（2/2）

- [x] L-F06 历史补齐勾选行

- [x] F1 pending_summary + PATCH summary
- [x] F2 tech-info-summarize Skill

## 8. 持久化 F07（1/1）

- [x] L-F07 历史补齐勾选行

- [x] G1 state.json FileStore

## 9. 科技感 UI F08（1/1）

- [x] L-F08 历史补齐勾选行

- [x] H1 TechInfo.css 深色科技风与图标

## 已完成明细

| 编号 | 完成依据 |
|------|----------|
| D1–D4 | `doc/rd/frontier-intel/RD001-tech-info-radar/` |
| A1–A2 | `Profile.tsx`、`App.tsx` |
| B1 / C2 / D3 / E2 / H1 | `pages/TechInfo/` |
| C1 / D1 / D2 / E1 / F1 / G1 | `projects/techinfo` + `infra/rpc/techinfo` + router/server |
| F2 | `doc/.agent/skills/tech-info-summarize/` |

## 建议的下一步

继续用 Skill 批量补齐剩余 pending；周末 arXiv RSS 可能为空属源站行为。
