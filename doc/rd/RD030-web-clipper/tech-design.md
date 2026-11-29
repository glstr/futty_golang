# RD030 网页剪藏 - 技术设计

## 1. 技术卡片

| 字段 | 内容 |
|------|------|
| RD | RD030 |
| 状态 | 完成 |
| 一句话 | JSON FileStore clipper + MV3 |

## 2. 需求映射

| F | 落点 |
|---|------|
| F01 | Profile / App `/web-clipper` |
| F02–F03 | `projects/clipper` + `pages/WebClipper` |
| F04 | `front_end/extensions/web-clipper/` |

## 3. 架构

```
WebClipper / Extension → /snow/clipper/* → handler → service → data/clipper/state.json
```

## 4. 接口协议

| 方法 | 路径 |
|------|------|
| GET | `/snow/clipper/list` |
| POST | `/snow/clipper/create` |
| DELETE | `/snow/clipper/:id` |
| POST | `/snow/clipper/set_pro` body `{is_pro}` |

FreeLimit=50。

## 11. 任务

T1 文档 T2 backend T3 frontend T4 extension — 均完成。
