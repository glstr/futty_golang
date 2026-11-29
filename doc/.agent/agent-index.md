# .agent 索引

Agent 相关目录，存放技能与命令。

## 子目录

- [skills](./skills) - 存放 skill（共 14 个：feishu-cli / knowledge-aware / knowledge-builder / local-deployer / mysql-schema-applier / rd-workflow / skill-factory / stripe-cli / project-layout / backend-layering / ai-coding-landscape / overseas-payment-research / delivery-workflow / visual-research-doc），详细清单见 [agent-skills-index.md](./skills/agent-skills-index.md)
- [command](./command) - 存放操作命令

## Skill 快速入口（按场景推荐）

| 场景 | 优先 Invoke 的 Skill |
|------|-------------------|
| 开新需求 / 立项 / 写 PRD / 开 Tech Design / 给已有 RD 加功能 / 更新进度 | **rd-workflow**（对照 RD005；新增功能：需求→技术文档→代码→最后 progress）|
| 新增 / 修改代码 / 改文档前需先读知识库 | knowledge-aware（先读 main/domain/base；用户要求才同步）|
| 建知识库目录骨架 / 新增 domain·main·base 文档 | knowledge-builder（仅三目录；每目录唯一路径名-index）|
| 创建 / 新增一个 Skill 本身 | skill-factory（强制写入 doc/.agent/skills/ + 更新索引 + 验证）|
| 启动 / 停止 / 重启 / 看日志 全栈服务 | local-deployer（封装 start_all.sh）|
| 发飞书消息 / 建文档 / 日历 / 审批 | feishu-cli（封装 lark-cli）|
| 建表 / 导入 schema / 同步 MySQL DDL | mysql-schema-applier（双轨建表 + 校验）|
| Stripe CLI 安装登录 / sandbox / Webhook listen·trigger / 资源 API | **stripe-cli**（默认 test/sandbox，禁止未授权 live 写）|
| 新建/移动/输出文件时选择落盘目录 | **project-layout**（front_end / ios_app / back_end / scripts / sql / doc / data）|
| 在 back_end 分包写 Go 代码 / 加 HTTP 接口 / 仓储 | **backend-layering**（actions / application/httpserver / service / repo；db·cache·rpc）|
| 检索 AI Coding 主流方式、知识库、流程、harness、成熟应用模式及优缺点 | **ai-coding-landscape**（应用模式写怎么用、优点、缺点；先读基线再检索；不改仓库）|
| 调研海外支付平台的能力、价格、接入、促销、扣费失败、汇率 | **overseas-payment-research**（苹果、Google Play、Stripe、PayPal；官方文档成文）|
| 从需求做到部署就绪 / 检查 RD 下一阶段 | **delivery-workflow**（Delivery CLI 为门禁真源；先 next；RD 正式、Scratch 施工；人批 CR）|
| 整理/重写调研或技术方案（流程图、架构图、数据流、状态机、ER、对照表、附录参考） | **visual-research-doc**（飞书用 whiteboard Mermaid；文末附录原始参考）|
