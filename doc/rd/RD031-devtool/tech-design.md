# RD031 DevTool - 技术设计

## 2. 需求映射

| F | 落点 |
|---|------|
| F01 | Profile / App `/devtool` |
| F02–F03 | `projects/devtool` |
| F04 | `scripts/devtool_md2html.sh` |

## 3. 架构

```
DevTool.tsx / CLI → /snow/devtool/* → FileStore data/devtool/state.json
```

## 4. 接口

| 方法 | 路径 |
|------|------|
| POST | `/snow/devtool/convert` `{markdown, api_key?}` |
| GET | `/snow/devtool/usage` |
| POST | `/snow/devtool/key` |

## 11. 任务

均已完成。
