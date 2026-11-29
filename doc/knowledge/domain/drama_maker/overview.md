# 内容制作（drama_maker）概览

## 1. 分类定位

内容生产侧：短剧制作台、互动小说/地图、内容后台、短故事笑话抓取。独立进程 `snow drama_maker`（:8884）。

本目录与 `doc/rd/drama_maker/`、`back_end/projects/drama_maker/` **同名对齐**（`common` 为跨分类共享）。子主题未写明的条款，继承本 overview 与 `main/` 整体规范。

## 2. 边界

- **属于本分类**：上表/关联代码中的业务能力与页面入口。
- **不属于本分类**：其他 RD 分类的业务；跨分类复用能力见 `domain/common/`。

## 3. 关联

| 类型 | 路径 |
|------|------|
| RD | `doc/rd/drama_maker/` |
| 代码 | `back_end/projects/drama_maker/` |
| 作品墙 | `front_end/snow_world/src/config/wallCategories.ts` → slug=`drama_maker` |
