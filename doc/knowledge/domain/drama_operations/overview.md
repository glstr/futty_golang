# 配置后台（drama_operations）概览

## 1. 分类定位

drama_walker 的运营配置后台：商品与付费模板、广告账号/收益、用户画像与人群、页面展示模板。独立进程 `snow drama_operations`（`:8886`），前端 `:5175`。

写配置在本分类；用户端读取同一 service 包（分进程挂路由）。

## 2. 四个配置面

| 子域 | 职责 |
|------|------|
| product | 商品 CRUD、付费墙模板、支付 webhook |
| ad | 广告网络账号与收益 |
| portrait | 用户/人群标签与 segment |
| page | 首页模块、Tab、SKU/活动/任务运营配置 |

## 3. 关联

| 类型 | 路径 |
|------|------|
| RD | `doc/rd/drama_operations/` |
| 代码 | `back_end/projects/drama_operations/`、`application/drama_operations/` |
| 前端 | `front_end/drama_operations/` |
| 用户端 | `domain/drama_walker/` |
