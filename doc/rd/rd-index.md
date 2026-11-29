# rd 索引

需求文档根目录索引。目录按业务分类分层：`doc/rd/<分类>/<RD…>/`。

> **四件套硬约束**：每个 RD 目录必须有 requirement / tech-design / progress / test-cases + 索引。
> **序号规则**：每个分类目录内 RD 编号独立从 `RD001` 递增（跨分类可同号）。
> 开新需求走 `rd-workflow`。

## 分类一览

### [宝宝手账](./baby-journal/baby-journal-index.md)

- [RD003 棉花糖家园](./baby-journal/RD001-cotton-candy-home/) - RD003 棉花糖家园
  - [rd-RD001-cotton-candy-home-index.md](./baby-journal/RD001-cotton-candy-home/rd-RD001-cotton-candy-home-index.md)
  - [requirement.md 需求文档](./baby-journal/RD001-cotton-candy-home/requirement.md)
  - [tech-design.md 技术设计](./baby-journal/RD001-cotton-candy-home/tech-design.md)
  - [progress.md 进度](./baby-journal/RD001-cotton-candy-home/progress.md)
  - [test-cases.md 测试 Case](./baby-journal/RD001-cotton-candy-home/test-cases.md)
- [RD005 宝宝成长手账 Baby Growth Journal](./baby-journal/RD002-baby-growth-journal/) - 给新手爸妈做一份「可打印成实体书的私密成长手账」，作为给宝宝的出生礼物
  - [rd-RD002-baby-growth-journal-index.md](./baby-journal/RD002-baby-growth-journal/rd-RD002-baby-growth-journal-index.md)
  - [requirement.md 需求文档](./baby-journal/RD002-baby-growth-journal/requirement.md)
  - [tech-design.md 技术设计](./baby-journal/RD002-baby-growth-journal/tech-design.md)
  - [progress.md 进度](./baby-journal/RD002-baby-growth-journal/progress.md)
  - [test-cases.md 测试 Case](./baby-journal/RD002-baby-growth-journal/test-cases.md)
- [RD009 宝宝手账阿里云部署](./baby-journal/RD003-aliyun-baby-journal-deploy/) - 把本仓库的宝宝成长手账（前端 + Go API + MySQL + 媒体）放到阿里云上，优先选**最便宜且仍能保护家庭隐私**的可落地方案
  - [rd-RD003-aliyun-baby-journal-deploy-index.md](./baby-journal/RD003-aliyun-baby-journal-deploy/rd-RD003-aliyun-baby-journal-deploy-index.md)
  - [requirement.md 需求文档](./baby-journal/RD003-aliyun-baby-journal-deploy/requirement.md)
  - [tech-design.md 技术设计](./baby-journal/RD003-aliyun-baby-journal-deploy/tech-design.md)
  - [progress.md 进度](./baby-journal/RD003-aliyun-baby-journal-deploy/progress.md)
  - [test-cases.md 测试 Case](./baby-journal/RD003-aliyun-baby-journal-deploy/test-cases.md)
- [RD015 胎动记录](./baby-journal/RD004-fetal-movement/) - 在 iOS 上记下每次胎动，并按天、按小时统计次数，用图看出来
  - [rd-RD004-fetal-movement-index.md](./baby-journal/RD004-fetal-movement/rd-RD004-fetal-movement-index.md)
  - [requirement.md 需求文档](./baby-journal/RD004-fetal-movement/requirement.md)
  - [tech-design.md 技术设计](./baby-journal/RD004-fetal-movement/tech-design.md)
  - [progress.md 进度](./baby-journal/RD004-fetal-movement/progress.md)
  - [test-cases.md 测试 Case](./baby-journal/RD004-fetal-movement/test-cases.md)

### [内容分发 / 变现（drama_walker）](./drama_walker/drama_walker-index.md)

- [RD001 商品管理与付费墙](./drama_walker/RD001-product-paywall/) - 在主页提供商品管理和付费墙：单次/订阅商品可售；结账支持 Stripe、PayPal、Apple、Google，到账与订单落库逻辑与 Stripe 一致
  - [rd-RD001-product-paywall-index.md](./drama_walker/RD001-product-paywall/rd-RD001-product-paywall-index.md)
  - [requirement.md 需求文档](./drama_walker/RD001-product-paywall/requirement.md)
  - [tech-design.md 技术设计](./drama_walker/RD001-product-paywall/tech-design.md)
  - [progress.md 进度](./drama_walker/RD001-product-paywall/progress.md)
  - [test-cases.md 测试 Case](./drama_walker/RD001-product-paywall/test-cases.md)
- [RD002 gldrama](./drama_walker/RD002-drama-walker/) - 面向普通用户的内容应用。短剧按「免费钩子 → 竖屏连播 → 集内付费墙 → 金币解锁或 VIP 畅看 → 签到回币」闭环；补齐游客升级、可配置分发/变现、搜索高亮、激励会员与运营筛选
  - [rd-RD002-drama-walker-index.md](./drama_walker/RD002-drama-walker/rd-RD002-drama-walker-index.md)
  - [requirement.md 需求文档](./drama_walker/RD002-drama-walker/requirement.md)
  - [tech-design.md 技术设计](./drama_walker/RD002-drama-walker/tech-design.md)
  - [progress.md 进度](./drama_walker/RD002-drama-walker/progress.md)
  - [test-cases.md 测试 Case](./drama_walker/RD002-drama-walker/test-cases.md)
- [RD003 广告对接平台](./drama_walker/RD003-ad-network-platform/) - 对接 Meta、TikTok 等多个媒体广告方，在统一平台查看各广告收益数据
  - [rd-RD003-ad-network-platform-index.md](./drama_walker/RD003-ad-network-platform/rd-RD003-ad-network-platform-index.md)
  - [requirement.md 需求文档](./drama_walker/RD003-ad-network-platform/requirement.md)
  - [tech-design.md 技术设计](./drama_walker/RD003-ad-network-platform/tech-design.md)
  - [progress.md 进度](./drama_walker/RD003-ad-network-platform/progress.md)
  - [test-cases.md 测试 Case](./drama_walker/RD003-ad-network-platform/test-cases.md)
- [RD004 简易推荐系统](./drama_walker/RD004-simple-recommender/) - 做一套能演示完整闭环的简易推荐：首页猜你喜欢、详情看了又看，结果随点击、喜欢和不感兴趣变化
  - [rd-RD004-simple-recommender-index.md](./drama_walker/RD004-simple-recommender/rd-RD004-simple-recommender-index.md)
  - [requirement.md 需求文档](./drama_walker/RD004-simple-recommender/requirement.md)
  - [tech-design.md 技术设计](./drama_walker/RD004-simple-recommender/tech-design.md)
  - [progress.md 进度](./drama_walker/RD004-simple-recommender/progress.md)
  - [test-cases.md 测试 Case](./drama_walker/RD004-simple-recommender/test-cases.md)
- [RD005 用户画像](./drama_walker/RD005-user-portrait/) - 用档案、行为、规则标签和手工标签看清单个用户，并按这些条件保存人群
  - [rd-RD005-user-portrait-index.md](./drama_walker/RD005-user-portrait/rd-RD005-user-portrait-index.md)
  - [requirement.md 需求文档](./drama_walker/RD005-user-portrait/requirement.md)
  - [tech-design.md 技术设计](./drama_walker/RD005-user-portrait/tech-design.md)
  - [progress.md 进度](./drama_walker/RD005-user-portrait/progress.md)
  - [test-cases.md 测试 Case](./drama_walker/RD005-user-portrait/test-cases.md)

### [配置后台（drama_operations）](./drama_operations/drama_operations-index.md)

- 暂无独立 RD（配置面承接 walker 侧商品/广告/画像；作品墙挂在 drama_walker 分类落地页内）

### [内容制作（drama_maker）](./drama_maker/drama_maker-index.md)

- [RD001 AI 短剧制作台](./drama_maker/RD001-ai-drama-studio/) - 提供可管控的短剧制作工作台页面：覆盖立项→剧本→资产→分镜→视频生成→配音字幕→合成→质检全流程，并打通可灵/即梦/Vidu/LLM/剪辑类三方工具
  - [rd-RD001-ai-drama-studio-index.md](./drama_maker/RD001-ai-drama-studio/rd-RD001-ai-drama-studio-index.md)
  - [requirement.md 需求文档](./drama_maker/RD001-ai-drama-studio/requirement.md)
  - [tech-design.md 技术设计](./drama_maker/RD001-ai-drama-studio/tech-design.md)
  - [progress.md 进度](./drama_maker/RD001-ai-drama-studio/progress.md)
  - [test-cases.md 测试 Case](./drama_maker/RD001-ai-drama-studio/test-cases.md)
- [RD002 互动小说编辑与开发](./drama_maker/RD002-interactive-novel/) - 同一部互动小说同时能编写，也能按选项玩到不同结局
  - [rd-RD002-interactive-novel-index.md](./drama_maker/RD002-interactive-novel/rd-RD002-interactive-novel-index.md)
  - [requirement.md 需求文档](./drama_maker/RD002-interactive-novel/requirement.md)
  - [tech-design.md 技术设计](./drama_maker/RD002-interactive-novel/tech-design.md)
  - [progress.md 进度](./drama_maker/RD002-interactive-novel/progress.md)
  - [test-cases.md 测试 Case](./drama_maker/RD002-interactive-novel/test-cases.md)
- [RD003 互动地图](./drama_maker/RD003-interactive-map/) - 做一款可探索的地图游戏：揭开迷雾、发现地点、战斗、多人同图、真实导航，并用编辑器做自己的地图
  - [rd-RD003-interactive-map-index.md](./drama_maker/RD003-interactive-map/rd-RD003-interactive-map-index.md)
  - [requirement.md 需求文档](./drama_maker/RD003-interactive-map/requirement.md)
  - [tech-design.md 技术设计](./drama_maker/RD003-interactive-map/tech-design.md)
  - [progress.md 进度](./drama_maker/RD003-interactive-map/progress.md)
  - [test-cases.md 测试 Case](./drama_maker/RD003-interactive-map/test-cases.md)
- [RD004 内容后台](./drama_maker/RD004-content-admin/) - 运营在后台上传、查看、编辑 gldrama 的短剧、小说和漫画，并决定是否对用户展示
  - [rd-RD004-content-admin-index.md](./drama_maker/RD004-content-admin/rd-RD004-content-admin-index.md)
  - [requirement.md 需求文档](./drama_maker/RD004-content-admin/requirement.md)
  - [tech-design.md 技术设计](./drama_maker/RD004-content-admin/tech-design.md)
  - [progress.md 进度](./drama_maker/RD004-content-admin/progress.md)
  - [test-cases.md 测试 Case](./drama_maker/RD004-content-admin/test-cases.md)
- [RD005 短故事笑话抓取](./drama_maker/RD005-story-jokes-scrape/) - 从公开 API / 公域 RSS 抓取短故事与笑话，按分类存本地，作品墙可看进度、列表与统计
  - [rd-RD005-story-jokes-scrape-index.md](./drama_maker/RD005-story-jokes-scrape/rd-RD005-story-jokes-scrape-index.md)
  - [requirement.md 需求文档](./drama_maker/RD005-story-jokes-scrape/requirement.md)
  - [tech-design.md 技术设计](./drama_maker/RD005-story-jokes-scrape/tech-design.md)
  - [progress.md 进度](./drama_maker/RD005-story-jokes-scrape/progress.md)
  - [test-cases.md 测试 Case](./drama_maker/RD005-story-jokes-scrape/test-cases.md)

### [分销（drama_seller）](./drama_seller/drama_seller-index.md)

- 暂无 RD（占位分类；后端空壳 `:8885`）

### [AI 工作台（Skill、AI 工作流、知识库）](./ai-workbench/ai-workbench-index.md)

- [RD008 Skill 管理面板](./ai-workbench/RD001-skill-management-panel/) - 在站内提供项目 Skill 的可视化管理：列表展示、添加、删除，以及对 Skill 做合规评分与优化建议
  - [rd-RD001-skill-management-panel-index.md](./ai-workbench/RD001-skill-management-panel/rd-RD001-skill-management-panel-index.md)
  - [requirement.md 需求文档](./ai-workbench/RD001-skill-management-panel/requirement.md)
  - [tech-design.md 技术设计](./ai-workbench/RD001-skill-management-panel/tech-design.md)
  - [progress.md 进度](./ai-workbench/RD001-skill-management-panel/progress.md)
  - [test-cases.md 测试 Case](./ai-workbench/RD001-skill-management-panel/test-cases.md)
- [RD026 AI Coding 全流程工作台](./ai-workbench/RD002-ai-coding-workbench/) - 七段顺序门禁（需求→技术→执行方案→代码→CR→测试→部署就绪）+ 可视化工作台与项目管理页；门禁真源为 TypeScript CLI，页面服务为 Go
  - [rd-RD002-ai-coding-workbench-index.md](./ai-workbench/RD002-ai-coding-workbench/rd-RD002-ai-coding-workbench-index.md)
  - [requirement.md 需求文档](./ai-workbench/RD002-ai-coding-workbench/requirement.md)
  - [tech-design.md 技术设计](./ai-workbench/RD002-ai-coding-workbench/tech-design.md)
  - [progress.md 进度](./ai-workbench/RD002-ai-coding-workbench/progress.md)
  - [test-cases.md 测试 Case](./ai-workbench/RD002-ai-coding-workbench/test-cases.md)
- [RD033 第二大脑](./ai-workbench/RD003-second-brain/) - Markdown 笔记 CRUD、标签搜索、只读分享；AI Q&A 占位+积分门禁 UI
  - [rd-RD003-second-brain-index.md](./ai-workbench/RD003-second-brain/rd-RD003-second-brain-index.md)
  - [requirement.md 需求文档](./ai-workbench/RD003-second-brain/requirement.md)
  - [tech-design.md 技术设计](./ai-workbench/RD003-second-brain/tech-design.md)
  - [progress.md 进度](./ai-workbench/RD003-second-brain/progress.md)
  - [test-cases.md 测试 Case](./ai-workbench/RD003-second-brain/test-cases.md)

### [数据获取和展示](./data-display/data-display-index.md)

- [RD001 素材展示页面需求](./data-display/RD001-material-display/) - RD001 素材展示页面需求
  - [rd-RD001-material-display-index.md](./data-display/RD001-material-display/rd-RD001-material-display-index.md)
  - [requirement.md 需求文档](./data-display/RD001-material-display/requirement.md)
  - [tech-design.md 技术设计](./data-display/RD001-material-display/tech-design.md)
  - [progress.md 进度](./data-display/RD001-material-display/progress.md)
  - [test-cases.md 测试 Case](./data-display/RD001-material-display/test-cases.md)
- [RD002 ES 存储页面需求](./data-display/RD002-es-storage/) - RD002 ES 存储页面需求
  - [rd-RD002-es-storage-index.md](./data-display/RD002-es-storage/rd-RD002-es-storage-index.md)
  - [requirement.md 需求文档](./data-display/RD002-es-storage/requirement.md)
  - [tech-design.md 技术设计](./data-display/RD002-es-storage/tech-design.md)
  - [progress.md 进度](./data-display/RD002-es-storage/progress.md)
  - [test-cases.md 测试 Case](./data-display/RD002-es-storage/test-cases.md)
- [需求文档 (RD)](./data-display/RD003-local-picture-metadata/) - 需求文档 (RD)
  - [rd-RD003-local-picture-metadata-index.md](./data-display/RD003-local-picture-metadata/rd-RD003-local-picture-metadata-index.md)
  - [requirement.md 需求文档](./data-display/RD003-local-picture-metadata/requirement.md)
  - [tech-design.md 技术设计](./data-display/RD003-local-picture-metadata/tech-design.md)
  - [progress.md 进度](./data-display/RD003-local-picture-metadata/progress.md)
  - [test-cases.md 测试 Case](./data-display/RD003-local-picture-metadata/test-cases.md)
- [RD019 数据收集与展示](./data-display/RD004-data-collect-display/) - 在作品墙收集并展示三类数据：短剧 App 的流水、ROI、LTV、ARPU 与消费大盘；股票日线；按指定商品类型拉取多平台价格；支持定期再收集
  - [rd-RD004-data-collect-display-index.md](./data-display/RD004-data-collect-display/rd-RD004-data-collect-display-index.md)
  - [requirement.md 需求文档](./data-display/RD004-data-collect-display/requirement.md)
  - [tech-design.md 技术设计](./data-display/RD004-data-collect-display/tech-design.md)
  - [progress.md 进度](./data-display/RD004-data-collect-display/progress.md)
  - [test-cases.md 测试 Case](./data-display/RD004-data-collect-display/test-cases.md)
- [RD021 代码分包分层依赖](./data-display/RD005-code-layer-deps/) - 在作品墙展示本仓库 Go 与 TypeScript 的分包分层，以及包与包之间的依赖和违规边
  - [rd-RD005-code-layer-deps-index.md](./data-display/RD005-code-layer-deps/rd-RD005-code-layer-deps-index.md)
  - [requirement.md 需求文档](./data-display/RD005-code-layer-deps/requirement.md)
  - [tech-design.md 技术设计](./data-display/RD005-code-layer-deps/tech-design.md)
  - [progress.md 进度](./data-display/RD005-code-layer-deps/progress.md)
  - [test-cases.md 测试 Case](./data-display/RD005-code-layer-deps/test-cases.md)
- [RD022 A/B 实验平台](./data-display/RD006-ab-experiment-platform/) - 自建轻量 A/B 实验平台，对齐火山编程实验主能力：实验层互斥、正交分层、版本参数、白名单强制命中、分流、曝光与指标报告
  - [rd-RD006-ab-experiment-platform-index.md](./data-display/RD006-ab-experiment-platform/rd-RD006-ab-experiment-platform-index.md)
  - [requirement.md 需求文档](./data-display/RD006-ab-experiment-platform/requirement.md)
  - [tech-design.md 技术设计](./data-display/RD006-ab-experiment-platform/tech-design.md)
  - [progress.md 进度](./data-display/RD006-ab-experiment-platform/progress.md)
  - [test-cases.md 测试 Case](./data-display/RD006-ab-experiment-platform/test-cases.md)
- [RD023 文件数据展示台](./data-display/RD007-file-data-display/) - 后台上传 JSON / Excel / CSV / TXT 等文件，解析成表后分页浏览、搜索、筛选、排序，并可导出
  - [rd-RD007-file-data-display-index.md](./data-display/RD007-file-data-display/rd-RD007-file-data-display-index.md)
  - [requirement.md 需求文档](./data-display/RD007-file-data-display/requirement.md)
  - [tech-design.md 技术设计](./data-display/RD007-file-data-display/tech-design.md)
  - [progress.md 进度](./data-display/RD007-file-data-display/progress.md)
  - [test-cases.md 测试 Case](./data-display/RD007-file-data-display/test-cases.md)

### [前沿信息获取](./frontier-intel/frontier-intel-index.md)

- [RD027 技术信息雷达](./frontier-intel/RD001-tech-info-radar/) - 作品墙定期从调研渠道抓取计算/网络/存储/AI 前沿条目（每块最小 5 条），由 Cursor Agent 补齐五维摘要后科技感展示
  - [rd-RD001-tech-info-radar-index.md](./frontier-intel/RD001-tech-info-radar/rd-RD001-tech-info-radar-index.md)
  - [requirement.md 需求文档](./frontier-intel/RD001-tech-info-radar/requirement.md)
  - [tech-design.md 技术设计](./frontier-intel/RD001-tech-info-radar/tech-design.md)
  - [progress.md 进度](./frontier-intel/RD001-tech-info-radar/progress.md)
  - [test-cases.md 测试 Case](./frontier-intel/RD001-tech-info-radar/test-cases.md)
- [RD040 关键词情报看板](./frontier-intel/RD002-intel-radar/) - 关键词订阅、拉取/种子、今日免费 3 条
  - [rd-RD002-intel-radar-index.md](./frontier-intel/RD002-intel-radar/rd-RD002-intel-radar-index.md)
  - [requirement.md 需求文档](./frontier-intel/RD002-intel-radar/requirement.md)
  - [tech-design.md 技术设计](./frontier-intel/RD002-intel-radar/tech-design.md)
  - [progress.md 进度](./frontier-intel/RD002-intel-radar/progress.md)
  - [test-cases.md 测试 Case](./frontier-intel/RD002-intel-radar/test-cases.md)

### [微信小游戏](./wechat-minigame/wechat-minigame-index.md)

- [RD001 《大明县令》（方案 A：一日县政）](./wechat-minigame/RD001-daming-xianling/) - 微信小游戏里按时辰办早堂与中堂，日结继承四维；不含登录、广告、月卡
  - [rd-RD001-daming-xianling-index.md](./wechat-minigame/RD001-daming-xianling/rd-RD001-daming-xianling-index.md)
  - [requirement.md 需求文档](./wechat-minigame/RD001-daming-xianling/requirement.md)
  - [tech-design.md 技术设计](./wechat-minigame/RD001-daming-xianling/tech-design.md)
  - [progress.md 进度](./wechat-minigame/RD001-daming-xianling/progress.md)
  - [test-cases.md 测试 Case](./wechat-minigame/RD001-daming-xianling/test-cases.md)

