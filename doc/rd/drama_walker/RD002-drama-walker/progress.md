# RD011 gldrama — 进度

对照 requirement.md v0.8 / tech-design.md v0.9。  
统计日：2026-11-18。完成标记只认仓库里已经落地的代码或已写完的文档。

## 总览

| 项 | 数量 |
|----|------|
| 小需求合计 | **42** |
| 已完成 | **42** |
| 未完成 | **0** |
| 完成率 | **100%**（42/42） |

标记：`[x]` 已完成，`[ ]` 未完成。

---

## 1. 文档骨架（4/4）

- [x] D1 requirement.md v0.8
- [x] D2 tech-design.md v0.9
- [x] D3 progress.md 按新 F 分组
- [x] D4 test-cases.md 新 AC TC 骨架

---

## 2. 历史短剧闭环（10/10）

- [x] H1～H10 既有 P0 闭环

---

## 3. 用户补齐 F01 F02（5/5）

- [x] U1 F01 设备注册后签发/复用游客账号（`/drama_walker/auth/guest`）
- [x] U2 F02 mock OAuth Google/Meta/TikTok 升级
- [x] U3 F02 游客资产合并幂等
- [x] U4 `/drama_walker/me` 返回 account_type；Profile 升级入口
- [x] U5 内存模型扩展（oauth/bind/merge/config）；接口形状对齐 MySQL

---

## 4. 分发补齐 F03 F04 F05（5/5）

- [x] Dist1 F03 详情 content_url + 鉴权 play_url
- [x] Dist2 F05 搜索 API + 命中高亮 + `/search` 页
- [x] Dist3 F04 首页布局配置下发与热生效
- [x] Dist4 F04 可配 Tab：排行榜/New/分类
- [x] Dist5 `/detail/:type/:id` 详情页

---

## 5. 变现补齐 F06 F07（3/3）

- [x] M1 F06 SKU 可配置 CRUD + 付费墙读配置
- [x] M2 F07 营销活动可配置 + 默认种子
- [x] M3 购买解锁回归（mock confirm；死锁已修）

---

## 6. 增长与运营 F08 F09 F10 F11（5/5）

- [x] G1 F08 任务 reward_type=coins|vip_days
- [x] G2 F11 分享入口挂钩 content_url（详情页）
- [x] G3 F09 运营用户条件筛选 API + `/ops/users`
- [x] G4 F10 `/ops` 配置区
- [x] G5 单测 oauth/merge/search/config + delivery 门禁

---

## 8. 短剧基线 F12（1/1）

- [x] F12 既有 P0 竖屏/付费墙/签到闭环可演示

---

## 7. 短剧 P1 F-R12 F-R14（2/2）

- [x] R12 倍速：可播集 1.0/1.25/1.5/2.0（`PlayVideo.tsx`）
- [x] R14 剩余集打包：报价 + 一次解锁（`/drama_walker/unlock/remaining_*`）

---

## 已完成明细

| 编号 | 完成依据 |
|------|----------|
| D1～D4 | `doc/rd/drama_walker/RD002-drama-walker/` |
| U1～U5 | `service/drama_walker/features_v08.go`、`handler/gldramaapi`、`Me.tsx`/`Account.tsx` |
| Dist* | detail/search/config APIs、`Search.tsx`/`Detail.tsx`/`TabPage.tsx`/`Home.tsx` |
| M* | ops sku/campaigns、PaywallList 读配置 |
| G* | ClaimTask vip_days、`/ops/*` 页、oauth_merge_test.go |
| R12/R14 | `PlayVideo.tsx` 倍速；`UnlockRemainingPack` + 单测 |

## 变更记录

| 日期 | 说明 |
|------|------|
| 2026-11-18 | M8 四域补齐落地；P1 倍速/打包仍未做 |
| 2026-11-18 | F-R12 倍速、F-R14 剩余打包落地；进度 100% |
