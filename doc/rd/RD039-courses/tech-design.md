# RD039 课程书柜 - 技术设计

## 1. 说明

project key `courses`；`data/courses/state.json`（首次启动种子写入）。

## 2. 需求映射

| F | 落点 |
|---|------|
| F01–F05 | `projects/courses` + `pages/Courses` |

## 3. 架构

```
FE /courses → list/detail → FileStore progress
```

## 4. 接口协议

| Method | Path |
|--------|------|
| GET | /snow/courses/list |
| GET | /snow/courses/detail/:id |
| POST | /snow/courses/mark_lesson |
| POST | /snow/courses/set_pro |

## 11. 任务

均已完成。
