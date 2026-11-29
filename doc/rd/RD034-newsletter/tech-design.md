# RD034 Newsletter - 技术设计

## 3. 架构

```
Newsletter.tsx → /snow/newsletter/* → data/newsletter/state.json
RSS 返回 application/rss+xml
```

## 4. 接口

| 方法 | 路径 |
|------|------|
| GET | `/snow/newsletter/list` |
| GET | `/snow/newsletter/detail?id=` |
| POST | `/snow/newsletter/save` |
| POST | `/snow/newsletter/publish` |
| POST | `/snow/newsletter/subscribe` |
| GET | `/snow/newsletter/rss.xml` |
