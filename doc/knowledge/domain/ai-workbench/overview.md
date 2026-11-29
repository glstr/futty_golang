# AI 工作台（ai-workbench）概览

## 1. 分类定位

Skill 管理、AI Coding 七段门禁工作台、第二大脑/知识笔记。

本目录与 `doc/rd/ai-workbench/`、`back_end/projects/ai-workbench/` **同名对齐**（`common` 为跨分类共享）。子主题未写明的条款，继承本 overview 与 `main/` 整体规范。

## 2. 边界

- **属于本分类**：上表/关联代码中的业务能力与页面入口。
- **不属于本分类**：其他 RD 分类的业务；跨分类复用能力见 `domain/common/`。仓库级 Agent 交付门禁（CLI 真源、RD vs Scratch）见 [main/ai-delivery.md](../../main/ai-delivery.md)，本分类只描述工作台产品能力。

## 3. 关联

| 类型 | 路径 |
|------|------|
| RD | `doc/rd/ai-workbench/` |
| 代码 | `back_end/projects/ai-workbench/` |
| 作品墙 | `front_end/snow_world/src/config/wallCategories.ts` → slug=`ai-workbench` |
