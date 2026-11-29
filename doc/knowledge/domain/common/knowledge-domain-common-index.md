# knowledge-domain-common 索引

跨分类共享：跨业务分类复用的能力：chat/LLM、路由/网络工具、视频、文件、cmd、debug 等。代码落 `back_end/projects/common/` 与 `infra/`。

## 文档

- [overview.md](./overview.md) - 分类总体设计
- [llm.md](./llm.md) - 大模型/聊天子主题（原 domain/llm）
- [router.md](./router.md) - 路由追踪/网络工具（原 domain/router）
- [video.md](./video.md) - 视频资源（原 domain/video）
- [file.md](./file.md) - 文件上传下载（原 domain/file）
- [cmd.md](./cmd.md) - 命令执行（原 domain/cmd）
- [debug.md](./debug.md) - 通用调试（原 domain/debug）

## 关联代码

- `back_end/projects/common/` - media/video/chat/cmd/debug/router/svcerr 等
- `back_end/infra/` - db/cache/rpc（含 llm）等横切
- `application/snow_world/` - 多数 common 路由仍挂 snow :8882
