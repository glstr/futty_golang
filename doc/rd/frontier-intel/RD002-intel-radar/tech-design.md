# RD040 关键词情报看板 - 技术设计

## 1. 说明

project key `intel`；FileStore 模式同 storyjokes/clipper；`data/intel/state.json`。

## 2. 需求映射

| F | 落点 |
|---|------|
| F01–F05 | `projects/intel` + `pages/IntelRadar` |

## 3. 架构

```
FE → /snow/intel/* → FileStore
run → optional HN Algolia HTTP → fallback seed item
```

## 4. 接口协议

| Method | Path |
|--------|------|
| GET | /snow/intel/list |
| POST | /snow/intel/rules |
| PATCH | /snow/intel/rules/:id |
| DELETE | /snow/intel/rules/:id |
| POST | /snow/intel/run |
| POST | /snow/intel/set_pro |

## 11. 任务

均已完成。
