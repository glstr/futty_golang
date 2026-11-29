# knowledge-domain-debug 索引

通用调试服务领域。

## 文档

- [overview.md](./overview.md) - 领域总体设计（功能/边界/核心流程）

## 关联代码

- `back_end/service/debug/debug.go` - DebugService 接口 / serviceMap / SqlService 实现
- `back_end/application/httpserver/controller/handler/debug/debug.go` - DebugHandler
- `back_end/application/httpserver/router.go` - /snow/debug 路由注册
