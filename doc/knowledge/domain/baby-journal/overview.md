# 宝宝手账（baby-journal）概览

## 1. 分类定位

家庭私密成长记录：账号/家庭/宝宝/手账/成长/礼物/探索/备份；含棉花糖家园等子主题。

本目录与 `doc/rd/baby-journal/`、`back_end/projects/baby-journal/` **同名对齐**（`common` 为跨分类共享）。子主题未写明的条款，继承本 overview 与 `main/` 整体规范。

## 2. 边界

- **属于本分类**：上表/关联代码中的业务能力与页面入口。
- **不属于本分类**：其他 RD 分类的业务；跨分类复用能力见 `domain/common/`。

## 3. 关联

| 类型 | 路径 |
|------|------|
| RD | `doc/rd/baby-journal/` |
| 代码 | `back_end/projects/baby-journal/` |
| 作品墙 | `front_end/snow_world/src/config/wallCategories.ts` → slug=`baby-journal` |
