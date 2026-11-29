# knowledge-domain-cmd 索引

命令执行服务领域。

## 文档

- [overview.md](./overview.md) - 领域总体设计（功能/边界/核心流程）

## 关联代码

- `back_end/service/cmd/cmd.go` - CmdService / PyCmdService（Python 执行器实现）
- `back_end/service/model/cmd/cmd.go` - 命令执行底层封装
- `back_end/application/httpserver/controller/handler/cmd/cmd.go` - Cmd Handler（/snow/cmdservice/cmd）
- `back_end/application/httpserver/router.go` - 路由注册
