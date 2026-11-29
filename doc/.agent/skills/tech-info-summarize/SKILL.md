---
name: "tech-info-summarize"
description: "为技术信息雷达 pending 条目写五维摘要并 PATCH 回写。Invoke when 用户要求技术信息摘要、补 tech info summary、或 RD027 Agent 摘要。"
---

# 技术信息摘要 / Tech Info Summarize

为 RD027「技术信息雷达」的待摘要条目生成：**应用场景、核心原理、技术评价指标、技术局限性**（原文链接已由抓取写入）。

## 1. 作用与触发时机

| 场景 | 是否必须 Invoke |
|------|----------------|
| 「给技术信息补摘要」「summarize tech info」「RD027 摘要」 | 是 |
| 只打开 `/tech-info` 浏览 | 否 |

## 2. 前置检查

- [ ] 后端已启动（默认 `http://127.0.0.1:8882`）
- [ ] 已有 pending：`GET /snow/tech_info/pending_summary`
- [ ] 若 pending 为空，先让用户在页面点「立即获取」或 `POST /snow/tech_info/run`

## 3. 执行流程

1. 拉取待摘要（默认最多 20 条，可按用户指定更少）：
   ```bash
   curl -s 'http://127.0.0.1:8882/snow/tech_info/pending_summary?limit=20'
   ```
2. 对每条 `item`：打开或检索 `source_url`（及标题），写出中文短文：
   - `application`：应用场景（1～3 句）
   - `principle`：核心原理（1～3 句）
   - `metrics`：评价指标（1～3 句）
   - `limits`：局限性（1～3 句）
3. 回写（幂等，可覆盖已有摘要）：
   ```bash
   curl -s -X PATCH "http://127.0.0.1:8882/snow/tech_info/item/<id>/summary" \
     -H 'Content-Type: application/json' \
     -d '{"application":"...","principle":"...","metrics":"...","limits":"..."}'
   ```
4. 确认 `error_code=0`；全部完成后提示用户刷新 `/tech-info`。
5. **禁止**在 Go 后端塞 Gemini；本 Skill 即摘要唯一路径。
6. 若原文打不开：根据标题与来源名写保守摘要，并在 `limits` 注明「原文未完整核验」。

## 4. 常见失败

| 现象 | 处理 |
|------|------|
| pending 空 | 先 POST `/snow/tech_info/run`（可 body `{}` 跑四块） |
| 连接失败 | 用 local-deployer / 确认 8882 |
| PATCH 400 四维不能为空 | 四字段均非空再提交 |
| 404 | id 错误，重新 GET pending |

## 5. 代码 / 文档位置

- API：`back_end/projects/frontier-intel/handler/techinfo/handler.go`
- PRD：[RD027 requirement](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/rd/frontier-intel/RD001-tech-info-radar/requirement.md)
- 渠道：`data/tech_info/channels.json`
