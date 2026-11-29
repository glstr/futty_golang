# llm 子领域概览

## 1. 子领域名称

大模型 LLM (Large Language Model)

## 2. 功能说明

集成 Google Gemini 大模型，提供 AI 聊天对话能力。

- 聊天对话：调用 Gemini API 生成回复
- 模型支持：gemini-2.5-flash（默认）、gemini-3-pro-preview
- API Key：优先读取环境变量 GEMINI_API_KEY，回退到内置默认值
- 单例客户端：sync.Once 保证 GeminiClient 只初始化一次

## 3. 外部边界

### 3.1 上游依赖

| 依赖项 | 提供方 | 说明 |
|-------|-------|------|
| Google Gemini API | google.golang.org/genai | 远程大模型服务 |

### 3.2 下游调用方

| 调用方 | 调用内容 | 说明 |
|-------|---------|------|
| ChatHandler | 发起 Chat 调用 | /snow/chat HTTP 接口 |
| service.GeminiService | 包装 Chat 调用 | 业务层适配 |
| 前端 Chat 页面 | 用户交互输入 | React 页面 |

## 4. 核心流程

1. 用户在 Chat 页面输入消息并发送
2. 前端 POST `/snow/chat` {service: "gemini_service", message}
3. ChatHandler 通过 service.GetChatService 获取 GeminiService
4. service.GeminiService 调用 llm.GetGeminiClient().Chat()
5. GeminiClient sync.Once 初始化 genai.Client
6. 调用 client.Models.GenerateContent 向 Gemini 请求
7. 提取 result.Text() 返回给前端展示

## 5. 数据模型

请求：
- Service: string (gemini_service)
- Message: string (用户输入)

响应：
- Response: string (Gemini 生成文本)
- error_code / error_msg: 通用错误码

## 6. 接口列表

| 接口名称 | 方法 | 路径 | 说明 |
|---------|------|------|------|
| Chat | POST | /snow/chat | 发送聊天消息 |
