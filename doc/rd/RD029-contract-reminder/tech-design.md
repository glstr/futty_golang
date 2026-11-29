# RD029 合同到期提醒 - 技术设计

## 1. 技术卡片

| 字段 | 内容 |
|------|------|
| RD | RD029 |
| 技术负责人 | 待定 |
| 日期 | 2026-11-18 |
| 状态 | 草稿 |
| 一句话 | JSON FileStore 合同 Micro-SaaS + 作品墙页 |

## 2. 需求映射

| F | 落点 |
|---|------|
| F01 | `Profile.tsx`、`App.tsx` `/micro-saas` |
| F02–F06 | `projects/contract` + `pages/Contract` |

## 3. 架构

```
作品墙 → Contract.tsx → /snow/contract/* → handler → service → FileStore(data/contract/state.json)
```

选型：与 story-jokes 同构 JSON，不做 MySQL。

## 4. 接口协议

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/snow/contract/workspace` | 工作区 + 额度 |
| GET | `/snow/contract/list?remind_days=30` | 合同列表 + 提醒子集 |
| POST | `/snow/contract/create` | 新建 |
| PATCH | `/snow/contract/:id` | 更新 |
| DELETE | `/snow/contract/:id` | 删除 |
| GET | `/snow/contract/export` | CSV 文本 |
| POST | `/snow/contract/import` | body `{csv:string}` |

免费上限常量 `FreeLimit=20`。超量返回业务错误文案含「升级 Pro」。

## 5–10. 方案要点

- 模型：`Contract{id,title,counterparty,due_date,status,tags,note,created_at,updated_at}`
- Workspace 固定 `default`，名称可配置字段。
- CSV 头：`title,counterparty,due_date,status,tags,note`

## 11. 任务

| T | 交付 |
|---|------|
| T1 | RD 四件套 |
| T2 | repo/service/handler |
| T3 | 前端页 + API + 作品墙 |

## 12. 参考

RD028 story-jokes FileStore 模式。
