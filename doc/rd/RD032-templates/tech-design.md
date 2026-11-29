# RD032 模板商店 - 技术设计

## 3. 架构

```
Templates.tsx → /snow/templates/* → catalog in service + files under data/templates/
```

## 4. 接口

| 方法 | 路径 |
|------|------|
| GET | `/snow/templates/list` |
| GET | `/snow/templates/detail/:id` |
| POST | `/snow/templates/unlock` `{id, full_pack}` |
| GET | `/snow/templates/download/:id` |
