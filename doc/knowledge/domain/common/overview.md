# 跨分类共享（common）概览

## 1. 分类定位

跨业务分类复用的能力：chat/LLM、路由/网络工具、视频、文件、cmd、debug 等。代码落 `back_end/projects/common/` 与 `infra/`。

本目录与 `doc/rd/common/`、`back_end/projects/common/` **同名对齐**（`common` 为跨分类共享）。子主题未写明的条款，继承本 overview 与 `main/` 整体规范。

## 2. 边界

- **属于本分类**：上表/关联代码中的业务能力与页面入口。
- **不属于本分类**：其他 RD 分类的业务；跨分类复用能力见 `domain/common/`。

## 3. 关联

| 类型 | 路径 |
|------|------|
| RD | `doc/rd/common/` |
| 代码 | `back_end/projects/common/` |
| 作品墙 | `front_end/snow_world/src/config/wallCategories.ts` → slug=`common` |
