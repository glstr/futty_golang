# RD038 AI 简历优化 - 技术设计

## 1. 说明

project key `airesume`；FileStore `data/airesume/state.json`。

## 2. 需求映射

| F | 落点 |
|---|------|
| F01 | Profile + App + `pages/AIResume` |
| F02–F05 | `projects/airesume` handler/service/repo |

## 3. 架构

```
FE → /snow/ai_resume/* → service mockRewrite → state.json
```

LLM：仓库有 `infra/rpc/llm`，本产品默认规则模板；无 key 必须离线可用。

## 4. 接口协议

| Method | Path |
|--------|------|
| GET | /snow/ai_resume/workspace |
| POST | /snow/ai_resume/rewrite |
| POST | /snow/ai_resume/set_pro |
| POST | /snow/ai_resume/buy_credits |

## 11. 任务

均已完成。
