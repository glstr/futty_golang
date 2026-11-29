# knowledge-domain-router 索引

路由追踪/网络工具领域。

## 文档

- [overview.md](./overview.md) - 领域总体设计（功能/边界/核心流程）

## 关联代码

- `back_end/service/nettool/trace.go` - TraceRouter 主逻辑（ICMP traceroute）
- `back_end/service/nettool/iptrans.go` - IP2Region + IsPublicIP
- `back_end/service/router/trace.go` - 任务封装与结果读取
- `back_end/repo/router/trace.go` - TraceData 仓储
- `back_end/application/httpserver/controller/handler/router/tracerouter.go` - TraceRouterHandler/GetRouterInfoHandler
- `front_end/snow_world/src/pages/TraceRouter.tsx` - 前端路由追踪 UI
- `front_end/snow_world/src/pages/TraceRouter.css` - 前端样式
- `back_end/application/httpserver/router.go` - /snow/router/trace, /snow/router/get 路由注册
