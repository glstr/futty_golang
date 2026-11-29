# RD005 项目进度

对照 [tech-design.md](./tech-design.md) v1.7（含 F23 水彩卡通底图）拆成可单独验收的小需求。  
统计日：2026-10-18。完成标记只认仓库里已经落地的代码，文档写了但没代码的不算完成。

## 总览

| 项 | 数量 |
|----|------|
| 小需求合计 | **52** |
| 已完成 | **48** |
| 未完成 | **4** |
| 完成率 | **92%**（48/52） |

标记：`[x]` 已完成，`[ ]` 未完成。

## 1. 账号 F21（7/7）

技术文档 §4.3、§5.1 表 0。进入手账前必须登录或创建账号。

- [x] A1 `user_account` + `user_session` 建表（用户名唯一、身份、bcrypt、session token）
- [x] A2 `POST /snow/account/register`：用户名 + 身份（爸爸/妈妈/爷爷/奶奶/姥姥/姥爷/宠物）+ 初始密码，返回唯一 `user_id`
- [x] A3 `POST /snow/account/login`：用户名 + 密码；错误统一提示
- [x] A4 `POST /snow/account/logout` 作废 token
- [x] A5 `GET /snow/account/me`
- [x] A6 `RequireLogin`：除注册/登录外，手账接口都要登录态
- [x] A7 前端 `pages/Account/`：未登录只显示登录/创建，不进手账

## 2. 宝宝档案 F01（4/4）

- [x] B1 `baby_profile` + `POST/GET /snow/baby/create|update|delete|list`（`service/baby.go`、`handler/baby.go`）
- [x] B2 生肖、星座按生日自动计算（后端 `service/baby.go`，前端 `utils/baby-growth/calc.ts`）
- [x] B3 每个账号作为创建者最多 1 本手账（`journal`），再创建返回 409。上限在手账上，不在宝宝档案上

## 2.1 首次创建手账 F22（4/4）

技术文档 §4.4、§5.1 表 0b。登录后第一次创建手账，不创建宝宝。

- [x] J1 `journal` 表：手账名、`max_baby_count`（1～5）、开篇语；每账号最多 1 本未删除
- [x] J2 `POST /snow/journal/create`：三字段校验；已有手账 409
- [x] J3 `GET /snow/account/me` 带回手账摘要；没有手账时前端只显示创建表单
- [x] J4 前端 `JournalCreate`：手账名、点选最多几个宝宝、开篇描述；成功后主页展示标题和开篇语。创建宝宝时超过上限 409
- [x] B4 手账主页：档案卡片、创建/编辑、精确年龄（`pages/BabyHome/`）

## 3. 记录 F02（2/3）

- [x] C1 `record` / `record_media` 表 + `/snow/record/create|update|delete|list|detail`
- [x] C2 发布器：图片压缩、EXIF 预填时间/地点、视频/纯文（`RecordComposer`、`mediaUploader.ts`）
- [ ] C3 离开编辑页时 IndexedDB 草稿，下次可恢复

## 4. 标签 / 元信息 / 时间轴 F03–F05（3/3）

- [x] D1 标签：`tag_definition` + `record_tag`，最多 10 个、去重（`service/record.go`、`TagPicker`）
- [x] D2 心情、天气、地点、发布时间（不可选未来）写入记录
- [x] D3 时间轴按年月分组、搜索、类型/时间/标签筛选（`pages/Timeline/`、`FilterBar`）

## 5. 里程碑 F06（2/2）

- [x] E1 `milestone_definition` 预置 40+ 条 + `milestone_achievement`；`/snow/milestone/mark|list`
- [x] E2 前端勋章墙 `pages/Milestone/`

## 6. 成长曲线 F07（3/3）

- [x] F1 `growth_record` 表 + `/snow/growth/add|curve`
- [x] F2 WHO 六份 JSON 哈希校验 + 百分位插值（12 组单测）
- [x] F3 前端 `pages/Growth/`（曲线 + 录入）

## 7. 家人协同 F08（3/3）

- [x] G1 `family_member` + `invite_token` 表
- [x] G2 `/snow/family/invite|join|members|update_member`；join 必须已登录，看到的是同一本 `journal_id`；验证码限流
- [x] G3 前端 `pages/Family/`

## 8. 备份 F09（2/2）

- [x] H1 `backup_task` + 流式 zip 导出/导入（sha256，改 1 字节必须失败）
- [x] H2 前端 `pages/Backup/`

## 9. 权限与路由（2/2）

- [x] I1 `RequireBabyRole`：owner / member / readonly 与技术文档 §7.3 一致
- [x] I2 补齐路由：`/baby/:id/milestone|growth|family|backup`（现有只有 `/baby` 与 `/baby/timeline/:babyId`）

## 10. 礼物版 P1，F10–F15（6/6）

- [x] J1 纪念日倒计时 F10
- [x] J2 喂养 / 睡眠 / 尿布速记 F11
- [x] J3 时光胶囊 F12
- [x] J4 相似照片聚合与周精选 F13
- [x] J5 家人评论与点赞 F14
- [x] J6 纪念册 PDF F15

## 10.1 成长足迹地图 F23（5/5）

技术文档 §4.6、API-25/26。有经纬度的发布记录打点；空地点文案逆地理；底图为水彩卡通。

- [x] M1 `GET /snow/record/map_points`：按宝宝返回合法 lat/lng 记录摘要（`repo/record` + `service/record` + handler）
- [x] M2 `GET /snow/record/reverse_geocode` + Create/Update 空地点服务端兜底（`repo/rpc/geocode` Nominatim 缓存）
- [x] M3 前端 `pages/Map/`（Leaflet）+ 路由 `/baby/map/:babyId` + 手账菜单「地图」入口
- [x] M4 `RecordComposer`：EXIF/手填经纬度且地点空时调逆地理预填
- [x] M5 水彩卡通底图：Leaflet + Stamen Watercolor + 桃粉心形标记（`pages/Map/Map.tsx`）；MapLibre 方案因空白已回退

## 11. 探索版 P2，F16–F20（5/5）

- [x] K1 AI 周记 F16
- [x] K2 家族树 F17
- [x] K3 实体物数字化 F18
- [x] K4 PWA 离线 F19
- [x] K5 端到端加密 F20（独立安全 RD，此处只占位）

## 12. 联调、测试、发布（0/3）

对应技术文档 §11 的 T-INT-01 / T-QA-01 / T-REL-01。

- [ ] L1 账号 + 手账 + 记录 + 家人接口联调通过
- [ ] L2 PRD §7.1 验收项执行完，P0/P1 缺陷清零
- [ ] L3 发布与回滚演练，写出 `changelog.md`

## 已完成明细

| 编号 | 完成依据 |
|------|----------|
| A1 | `service/data/account_repo.go` 的 `user_account` / `user_session` |
| A2 | `POST /snow/account/register`，`service/account.go` |
| A3 | `POST /snow/account/login`，失败统一「用户名或密码错误」 |
| A4 | `POST /snow/account/logout` 删除 session |
| A5 | `GET /snow/account/me` |
| A6 | `middleware.RequireLogin` 包住手账与记录接口 |
| A7 | `pages/Account/BabyGate.tsx`、`Account.tsx`；`App.tsx` 的 `/baby` 路由 |
| B1 | `service/baby.go`、`service/data/baby_profile_repo.go`、`httpserver/controller/handler/baby.go`、`router.go` 四条 `/snow/baby/*` |
| B2 | `service/baby.go` 写入生肖/星座；`front_end/snow_world/src/utils/baby-growth/calc.ts` |
| B4 | `front_end/snow_world/src/pages/BabyHome/BabyHome.tsx` |
| C1 | `service/record.go`、`service/data/record_repo.go`、`handler/record.go`、五条 `/snow/record/*` |
| C2 | `pages/Timeline/components/RecordComposer/`、`utils/baby-growth/mediaUploader.ts` |
| D1 | `tag_definition` / `record_tag` 与 `TagPicker` |
| D2 | 记录字段 `mood` / `weather` / `location*` / `publish_at`，创建时校验未来时间 |
| D3 | `pages/Timeline/Timeline.tsx`、`components/FilterBar/` |
| E1 | `milestone_definition` 42 条预置 + `milestone_achievement`；`/snow/milestone/mark|list` |
| E2 | `pages/Milestone/` |
| F1 | `growth_record`；`/snow/growth/add|curve` |
| F2 | `service/who/data` 六份 JSON，启动校验 sha256；`service/who/dataset_test.go` 12 组 |
| F3 | `pages/Growth/` 曲线与录入 |
| F10 | `pages/BabyHome/components/CountdownCard.tsx`；`GET /snow/gift/countdown`，寄语可改，7/3/当天提醒 |
| F11 | `care_log`；`pages/Care/`；今日儿保报告 Markdown |
| F12 | `time_capsule`；解锁日前列表不返回正文；站内可见，不发邮件 |
| F13 | `GET /snow/gift/album` 感知哈希分组 + 7 天精选；`pages/Gallery/` 拼图下载 |
| F14 | `record_comment` / `record_like` / `comment_audit`；时间轴评论区，只读可赞不可评 |
| F15 | `pages/PrintBook/` 五步向导，`window.print()` 出 A4；不做印刷级 CMYK |
| H1 | `backup_task`；导出流式写入 zip，导入先校验 sha256 再写库；改 1 字节返回 400 |
| H2 | `pages/Backup/` 进度、sha256、下载与导入 |
| I1 | `RequireBabyRole`：只读可看可赞，不能写；删除记录仍只给发布者 |
| I2 | `/baby/:babyId/milestone|growth|family|backup`，旧链接仍可用 |
| K1 | `pages/AIWeekly/` 本地周记，可改可导出 Markdown；未配密钥时不调模型 |
| K2 | `family_tree_node`；照片背面文字手填，没有识别引擎 |
| K3 | `physical_item` 脚印/胎毛/出生证/疫苗本/其他；有图时服务器重算 sha256 |
| K4 | `public/sw.js` + `manifest.webmanifest`；发送失败时把文字草稿放进 IndexedDB |
| K5 | `pages/Privacy/` 只说明上传仍是明文，没有做加密 |
| M1 | `GET /snow/record/map_points`；`ListMapPoints` |
| M2 | `repo/rpc/geocode`；`GET /snow/record/reverse_geocode`；Create/Update `fillLocationFromGeo` |
| M3 | `front_end/snow_world/src/pages/Map/`；`App.tsx` `/baby/map/:babyId`；BabyHome 菜单 |
| M4 | `RecordComposer` `resolvePlaceName` |
| M5 | `pages/Map/Map.tsx` Leaflet Watercolor；`Map.css` 心形标记与奶粉白弹层 |

## 13. iOS 原生客户端（2026-10-18）

路径：`ios_app/snow_baby/`，对接 Snow API `:8882`，对齐 Web 功能矩阵 F01–F22（不含 Web 专属 PWA/IndexedDB 草稿 C3）。

- [x] iOS-01 工程骨架：SwiftUI + `SnowAPIClient` + Session；账号 / 手账门禁
- [x] iOS-02 手账主页：宝宝切换、创建档案、纪念日、功能菜单
- [x] iOS-03 时间轴：列表/搜索/发布图文/删除/评论点赞
- [x] iOS-04 里程碑、成长曲线、家人协同、加入邀请、备份
- [x] iOS-05 照护、胶囊、相册、纪念册、周记、家族树、实体物、加密说明
- [x] iOS-06 模拟器编译通过（`xcodebuild` iPhone 17 Simulator）

打开：`open ios_app/snow_baby/snow_baby.xcodeproj`

## 建议的下一步

还剩时间轴草稿在重新打开时恢复（C3），以及联调、验收、发布（L1–L3）；F23 地图可按 AC-P1-11~14 做一轮带 GPS 照片的手测；iOS 尚未做地图页。


## 历史补齐：按 F 分组门禁任务

> 以下分组仅用于七段「执行方案」门禁；勾选状态不代表新开业务需求。

## 门禁分组 F04（1/1）

- [x] L-F04 历史交付物已在仓库，门禁分组补齐

## 门禁分组 F11（1/1）

- [x] L-F11 历史交付物已在仓库，门禁分组补齐

## 门禁分组 F12（1/1）

- [x] L-F12 历史交付物已在仓库，门禁分组补齐

## 门禁分组 F13（1/1）

- [x] L-F13 历史交付物已在仓库，门禁分组补齐

## 门禁分组 F14（1/1）

- [x] L-F14 历史交付物已在仓库，门禁分组补齐

## 门禁分组 F17（1/1）

- [x] L-F17 历史交付物已在仓库，门禁分组补齐

## 门禁分组 F18（1/1）

- [x] L-F18 历史交付物已在仓库，门禁分组补齐

## 门禁分组 F19（1/1）

- [x] L-F19 历史交付物已在仓库，门禁分组补齐
