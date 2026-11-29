# 内容分发 / 变现（drama_walker）概览

## 1. 分类定位

用户端内容分发与变现。独立进程 `snow drama_walker`（`:8883`），前端 `:5174`。HTTP 前缀 `/drama_walker`。

四个子域：用户、内容、变现、增长。运营配置不在本进程，见 `domain/drama_operations/`。

作品墙**只保留一个分类入口**（slug=`drama_walker`），落地页内两项：客户端、配置后台。

## 2. 四个子域

| 子域 | 职责 |
|------|------|
| user | 设备、登录、游客、历史、收藏 |
| content | 目录、搜索、播放票据、首页/Tab 只读配置 |
| monetize | 钱包、VIP、金币解锁、用户侧结账 |
| growth | 签到/任务/激励广告、推荐 feed/event |

数据目录：`data/gldrama/` 仍为目录种子（可迁 `data/drama_walker`）。

## 3. 关联

| 类型 | 路径 |
|------|------|
| RD | `doc/rd/drama_walker/` |
| 代码 | `back_end/projects/drama_walker/`、`application/drama_walker/` |
| 前端 | `front_end/drama_walker/` |
| 后台 | `domain/drama_operations/` |
