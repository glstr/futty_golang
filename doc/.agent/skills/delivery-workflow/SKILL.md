---
name: "delivery-workflow"
description: "按需求文档、技术文档、执行方案、代码、代码评审、自动化测试、部署就绪的顺序做门禁，每次只推进下一阶段。Invoke when 用户要求从需求做到上线、检查某个 RD 能否进入下一阶段，或落地交付工作流。"
---

# 交付工作流

把一个需求从文档做到部署就绪检查。前一阶段没过，就不做后一阶段。自动化测试必须真正执行命令。代码评审需要 `cr.json` approved 或 `cr=` 退出 0（存量可 `cr_skip=1`）。

和 `rd-workflow` 的边界：开新需求目录、写 PRD 和 Tech Design 骨架，仍走 `rd-workflow`。本 Skill 从已有需求目录开始，检查七阶段并只做下一阶段。

和 `local-deployer` 的边界：只有 `workflow.env` 的部署命令是启动或查看本地服务时，才按 `local-deployer` 执行。部署段默认是**就绪检查**，不是公网生产发布。

门禁真相源：TypeScript CLI（`scripts/delivery_workflow/`）。禁止用页面或 Go 静态评估冒充「完整通过」。

## 1. 作用与触发时机

| 场景 | 是否走本 Skill |
|------|----------------|
| 从需求做到部署就绪、补齐交付门禁、看某个 RD 下一阶段 | 是 |
| 只开一个新的需求目录 | 否，走 rd-workflow |
| 只启动本地服务 | 否，走 local-deployer |
| 只检索 AI Coding 资料、不改仓库 | 否，走 ai-coding-landscape |

## 2. 前置检查清单

- [ ] 需求目录在 `doc/rd/RD<NNN>-<名>/`，里面已有或即将写 `requirement.md`
- [ ] 执行前先跑：`npx --yes tsx scripts/delivery_workflow/src/cli.ts next <需求目录>`
- [ ] 只改下一动作点名的那一阶段

## 3. 执行流程

1. 若用户还没有需求目录，先按 [rd-workflow](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/.agent/skills/rd-workflow/SKILL.md) 写 `requirement.md`，功能用 F 编号，每条有验收。不要先写代码。
2. 跑 CLI 的 `next`（见下方命令）。stdout 为 JSON；看 `next_action` 与 `stages`。
3. 下一阶段是**需求文档**：只改 `requirement.md`。
4. 下一阶段是**技术文档**：只改 `tech-design.md`，点名需求里的每个功能编号。
5. 下一阶段是**执行方案**：写/改 `progress.md`，按每个 F 分组，组内有 `- [ ]` / `- [x]` 任务行（允许全未勾）。
6. 下一阶段是**代码**：先确认需求与技术文档已覆盖本批 F；再在同目录 `workflow.env` 用重复的 `code=` 写下路径并实现。路径相对仓库根。禁止文档未改就开始写新功能代码。
7. 下一阶段是**代码评审**：维护 `cr.json`（`status` 仅 `approved` 通过）或配置 `cr=`；新 RD 不要用 `cr_skip=1`。
8. 下一阶段是**自动化测试**：写 `test=`，命令要检查行为，退出码 0 才算过。然后执行 `next`，让 CLI 自己跑这条命令。
9. 下一阶段是**部署**：写 `release=` 就绪检查。不要写公网生产发布。业务需求若要确认本地服务，把 `release=` 写成启动脚本的状态检查，并按 [local-deployer](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/.agent/skills/local-deployer/SKILL.md) 处理。
10. 七阶段都显示通过后停止。**代码与测试通过之后**再按 rd-workflow §3.5 更新该需求的 `progress.md`（不要在写文档阶段就把条目勾成完成）。
11. 若本次就是在改本工作流，用 CLI `self-test` 作为自测。样例需求在 [RD026](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/rd/RD026-ai-coding-workbench/requirement.md)。

命令：

```bash
npx --yes tsx scripts/delivery_workflow/src/cli.ts status doc/rd/RD026-ai-coding-workbench
npx --yes tsx scripts/delivery_workflow/src/cli.ts next doc/rd/RD026-ai-coding-workbench
npx --yes tsx scripts/delivery_workflow/src/cli.ts self-test
```

`workflow.env` 示例：

```
code=scripts/delivery_workflow/src/cli.ts
test=npx --yes tsx scripts/delivery_workflow/src/cli.ts self-test
release=test -f scripts/delivery_workflow/src/cli.ts
```

同目录可放 `cr.json`：`{"status":"approved","note":"manual"}`。

## 4. 常见失败

| 现象 | 处理 |
|------|------|
| 技术文档未覆盖某个 F 编号 | 把该编号写进 `tech-design.md`，不要从需求里删掉来凑通过 |
| 执行方案未通过 | 在 progress 按 F 分组并加任务勾选行 |
| CR 未通过 | 改 `cr.json` status 为 approved，或修好 `cr=` |
| 自测退出非 0 | 看命令输出，修实现或修测试，再跑 `next` |
| 代码未过但自测命令被执行了 | 这是 CLI 缺陷，先跑 `self-test` |
| 部署命令想发布生产 | 不要写。部署检查只确认就绪条件 |
