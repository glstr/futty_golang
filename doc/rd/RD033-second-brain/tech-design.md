# RD033 第二大脑 - 技术设计

## 3. 架构

```
SecondBrain → /snow/secondbrain/* → data/secondbrain/state.json
```

## 4. 接口

| 方法 | 路径 |
|------|------|
| GET | `/snow/secondbrain/list?q=&tag=` |
| POST | `/snow/secondbrain/create` |
| PATCH | `/snow/secondbrain/:id` |
| DELETE | `/snow/secondbrain/:id` |
| POST | `/snow/secondbrain/share/:id` |
| GET | `/snow/secondbrain/share/:token` |
