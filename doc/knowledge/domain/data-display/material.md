# 素材展示（data-display 子主题）

## 1. 子领域名称

素材展示 (Material Display)

## 2. 功能说明

提供设计素材的展示、搜索、管理能力，支持前端 4 列卡片式布局展示，后端接口返回素材列表数据。

- 素材列表查询：分页/全量返回素材卡片数据
- 素材搜索：前端基于标题、描述、作者、日期的关键词过滤
- 素材结构：图片、标题、描述、作者、发布日期
- 前后端联调：Material 页面对接 Golang 后端 `/snow/get_material_list` 接口

## 3. 外部边界

### 3.1 上游依赖

| 依赖项 | 提供方 | 说明 |
|-------|-------|------|
| 素材存储 | service/material.go (当前 Mock) | 未来可接入 MySQL 或 ES |

### 3.2 下游调用方

| 调用方 | 调用内容 | 说明 |
|-------|---------|------|
| 前端 Material 页面 | 拉取素材列表 | React TSX 组件调用 |

## 4. 核心流程

1. 用户进入 /tools/material 路由
2. 前端 useEffect 触发 `/snow/get_material_list` 请求
3. 后端 handler 调用 service.GetMaterialService() 获取列表
4. 返回 CommonResponse 包裹的 material_list
5. 前端 useMemo 根据搜索关键词过滤
6. CSS Grid 4 列响应式展示卡片

## 5. 数据模型

MaterialInfo 结构：

| 字段 | 类型 | 说明 |
|------|------|------|
| Id | int64 | 素材 ID |
| ImageUrl | string | 素材图片 URL |
| Title | string | 素材标题 |
| Description | string | 素材描述 |
| Author | string | 作者 |
| Date | string | 发布日期 YYYY-MM-DD |

## 6. 接口列表

| 接口名称 | 方法 | 路径 | 说明 |
|---------|------|------|------|
| GetMaterialList | GET | /snow/get_material_list | 获取素材列表 |
