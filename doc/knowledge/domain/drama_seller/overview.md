# 分销（drama_seller）概览

## 1. 分类定位

分销能力占位分类；后端空壳进程 `snow drama_seller`（:8885，仅 health）。暂无业务领域包。

本目录与 `doc/rd/drama_seller/`、`back_end/projects/drama_seller/` **同名对齐**（`common` 为跨分类共享）。子主题未写明的条款，继承本 overview 与 `main/` 整体规范。

## 2. 边界

- **属于本分类**：上表/关联代码中的业务能力与页面入口。
- **不属于本分类**：其他 RD 分类的业务；跨分类复用能力见 `domain/common/`。

## 3. 关联

| 类型 | 路径 |
|------|------|
| RD | `doc/rd/drama_seller/` |
| 代码 | `back_end/projects/drama_seller/` |
| 作品墙 | `front_end/snow_world/src/config/wallCategories.ts` → slug=`drama_seller` |
