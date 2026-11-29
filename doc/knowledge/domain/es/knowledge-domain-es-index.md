# knowledge-domain-es 索引

Elasticsearch 存储领域。

## 文档

- [overview.md](./overview.md) - 领域总体设计（功能/边界/核心流程）

## 关联代码

- `rpc/es/client.go` - ESClient 接口与实现（WriteDoc/GetDoc/Search）
- `rpc/es/rpc.go` - ES Client 初始化封装
- `front_end/snow_world/src/pages/ESStorage.tsx` - 前端 Kibana 嵌入页面
- `front_end/snow_world/src/pages/ESStorage.css` - 前端 ES 存储样式
- `front_end/snow_world/src/config/api.ts` - Kibana 地址配置（VITE_KIBANA_BASE_URL）
