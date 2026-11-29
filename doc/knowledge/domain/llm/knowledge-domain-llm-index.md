# knowledge-domain-llm 索引

大模型领域。

## 文档

- [overview.md](./overview.md) - 领域总体设计（功能/边界/核心流程）

## 关联代码

- `back_end/repo/rpc/llm/gemini.go` - GeminiClient 接口与实现
- `back_end/service/chat/chat.go` - ChatService 适配层
- `back_end/application/httpserver/controller/handler/chat/chat.go` - ChatHandler
- `front_end/snow_world/src/pages/Chat.tsx` - 前端聊天页面
- `front_end/snow_world/src/pages/Chat.css` - 前端聊天样式
