# RD026 AI Coding 全流程工作台 — 进度

对照 requirement.md / tech-design.md 拆成可单独验收的小需求。  
统计日：2026-11-14。完成标记只认仓库里已经落地的代码或已写完的文档。

## 总览

| 项 | 数量 |
|----|------|
| 小需求合计 | **28** |
| 已完成 | **28** |
| 未完成 | **0** |
| 完成率 | **100%**（28/28） |

标记：`[x]` 已完成，`[ ]` 未完成。

## 1. 文档骨架（3/3）

- [x] D1 创建 requirement.md、tech-design.md、progress.md、index、workflow.env
- [x] D2 requirement §4.2 F01～F12 + §7 AC1～AC9
- [x] D3 tech-design §2 覆盖全部 F；废止 RD013/RD016 并更新 rd-index

## 2. 七段顺序门禁 F01（1/1）

- [x] C0 七段顺序与 blocked 语义在 CLI 中生效

## 3. 需求文档门禁 F02（1/1）

- [x] C2a requirement 缺验收/缺 F 时失败

## 4. 技术文档门禁 F03（1/1）

- [x] C2b tech 未覆盖全部 F 时失败

## 5. 执行方案门禁 F04（1/1）

- [x] C2c progress 按 F 分组含任务勾选

## 6. 代码门禁 F05（1/1）

- [x] C2d code= 路径存在性检查

## 7. 代码评审门禁 F06（2/2）

- [x] C2e cr.json approved / cr= / cr_skip
- [x] C6 本 RD 维护 cr.json

## 8. 自动化测试门禁 F07（1/1）

- [x] C2f test= 真实执行

## 9. 部署就绪门禁 F08（1/1）

- [x] C2g release= 就绪检查文案

## 10. 交互工作台 F09（4/4）

- [x] W1 七段流程条与文案
- [x] W2 `?id=` 深链与默认选中 RD026
- [x] W3 跑门禁改 POST gate/run + 证据区
- [x] W4 部署相关无「一键生产」

## 11. 项目管理页 F10（4/4）

- [x] P1 新建 AICodingProjects 页面与路由
- [x] P2 列表 + 七列看板（拖拽仅筛选）
- [x] P3 统计对接 stats
- [x] P4 下钻到 `/ai-coding?id=`

## 12. 查询与门禁 API F11（5/5）

- [x] B1 Go 静态评估对齐七段
- [x] B2 GET list / detail 返回七段 workflow
- [x] B3 GET /snow/delivery/projects/stats
- [x] B4 POST /snow/delivery/gate/run 调用 TS CLI
- [x] B5 单测改指 RD026

## 13. 流程 CLI 与 Skill F12（5/5）

- [x] C1 TypeScript CLI 工程（package.json / tsconfig / cli 入口）
- [x] C3 status / next 命令与退出码
- [x] C4 self-test 覆盖关键失败与全通过
- [x] C5 删除 delivery_workflow.sh
- [x] S1 更新 delivery-workflow Skill

## 已完成明细

| 编号 | 完成依据 |
|------|----------|
| D1～D3 | `doc/rd/ai-workbench/RD002-ai-coding-workbench/` |
| C0～C2g / C1 / C3～C5 | `scripts/delivery_workflow/`；`self-test` 通过；已删 `delivery_workflow.sh` |
| C6 | `cr.json` status=approved |
| S1 | `doc/.agent/skills/delivery-workflow/SKILL.md` |
| B1～B5 | `back_end/projects/ai-workbench/`；`go test ./back_end/projects/ai-workbench/...` |
| W1～W4 | `AICodingWorkflow.tsx` + css |
| P1～P4 | `AICodingProjects/` + `App.tsx` 路由 |

## 建议的下一步

重启后端后打开 `/ai-coding` 与 `/ai-coding/projects` 做一次手工回归（AC2/AC3/AC6）。
