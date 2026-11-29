# RD006 商品管理与付费墙 - 产品需求文档（PRD）

> 文档类型：**产品需求文档 (PRD)** —— 本文件回答「做什么、给谁用、为什么做、什么时候算做完」。
> 配套技术设计：[tech-design.md](./tech-design.md)
> 关键词：**商品管理 · 付费墙 · Stripe · PayPal · Apple · Google · 单次支付 · 订阅 · 沙盒**
> 状态标签：`草稿`
> 落点：**配置在 drama_operations，消费在 drama_walker**。

---

## 1. 需求卡片（TL;DR）

| 字段 | 内容 |
|------|------|
| RD 编号 | RD006 |
| 需求名称 | 商品管理与付费墙 |
| 一句话描述 | 在主页提供商品管理和付费墙：单次/订阅商品可售；结账支持 Stripe、PayPal、Apple、Google，到账与订单落库逻辑与 Stripe 一致 |
| 提出人 / 产品 | 待定 |
| 产品负责人 | 待定 |
| 创建日期 | 2026-09-24 |
| 版本号 | v0.3（草稿） |
| 目标用户 | 本站运营（管商品）/ 打开主页的购买者 |
| 优先级 | P0 |
| 预计上线 MVP | 待评审后排期 |
| 预计上线正式 | 沙盒验收通过后再单独开生产切换，不在本 RD |
| 当前状态 | `草稿` |
| **核心价值主张** | 商品在本站建档；买家可选 Stripe / PayPal / Apple / Google 结账；订单与订阅状态统一落库，渠道只负责收款与回调 |

⚠️ 提出人、产品负责人、技术负责人仍是「待定」，评审前需要补上姓名。

---

## 2. 背景与目标（WHY）

### 2.1 需求背景

| # | 痛点 / 机会 | 现状 | 不做的后果 |
|---|-----------|------|-----------|
| 1 | 没有可售商品 | 主页只有作品墙和宝宝手账入口，没有商品、没有收款 | 想收费只能在站外口头收款，订单对不上 |
| 2 | 单次购买和订阅是两种卖法 | 没有商品类型 | 一次买断和按周期续费会混在同一个按钮里，对账分不清 |
| 3 | 结账页自己做成本高、也容易漏支付方式 | 站内没有支付页 | 自建卡号表单要过 PCI，沙盒也难验收 |
| 4 | 必须先在沙盒跑通 | 未接 Stripe | 直接碰真实收款没有退路 |

### 2.2 业务目标

| 维度 | 目标 | 衡量方式 |
|------|------|---------|
| **商品可管** | 运营能新建、修改、删除单次商品和订阅商品，删除前有确认 | 手工走 AC-MVP-01～04 |
| **订阅对齐 Stripe** | 每新建一条订阅商品，Stripe 沙盒里出现对应 Product，且带一条按周期收费的 Price | Dashboard 里能按本站商品 ID 找到 |
| **付费墙可售** | 只有被放进付费墙的商品才会出现在付费墙；点击后离开本站，打开 Stripe 托管结账页 | AC-MVP-05～07 |
| **环境隔离** | 全部请求打到名为 **snow tech sandbox** 的 Stripe 沙盒，不出现 live 收款 | 密钥前缀为测试密钥；Dashboard 账号名可核对 |
| **支付可回看** | 买家付完或取消后回到本站，能看到成功或取消；订阅是否生效以 Stripe 通知为准 | AC-MVP-08 |

### 2.3 范围边界

| 范围内（IN SCOPE） | 范围外（OUT OF SCOPE） |
|------------------|------------------------|
| ✅ 主页增加「商品与付费」入口 | ❌ 把某块现有内容（手账、素材）锁起来才能看。付费墙在本 RD 里是商品货架，不是内容闸门 |
| ✅ 商品新建、修改、删除 | ❌ 优惠券、促销码、税费、发票 |
| ✅ 两类商品：单次（一次性支付）、订阅（Stripe 订阅商品） | ❌ 用量计费、阶梯价、试用期、按座位收费 |
| ✅ 新建订阅商品时，在 Stripe 创建对应订阅商品和周期价格 | ❌ 新建单次商品时预先在 Stripe 建商品。单次商品只在买家去结账时发起一次性支付 |
| ✅ 商品可加入 / 移出付费墙，付费墙内可排序 | ❌ 多个付费墙、按用户分群展示不同墙 |
| ✅ 点击付费墙商品后选择支付渠道，再进入对应结账（Stripe 托管页 / PayPal 托管或 mock / Apple·Google mock 或商店流程） | ❌ 自建 PCI 卡号表单；不在本 RD 做完整 App Store / Play Billing 上架审核 |
| ✅ Stripe 沙盒 **snow tech sandbox**；PayPal/Apple/Google 无正式密钥时允许 **mock 确认** 走通同一到账逻辑 | ❌ 各渠道 live 生产收款（另开变更） |
| ✅ 支付完成、取消回到本站；渠道 webhook 或 mock 确认后幂等写订单/订阅 | ❌ Customer Portal、自助退款后台 |
| ✅ 删除商品前二次确认；已上墙的商品删除后从墙上消失 | ❌ 物理删除 Stripe 上的历史商品对象（停用即可，避免旧账单对不上） |

本版约定（评审时可改，改了要同步技术文档）：

1. 金额币种 MVP 只用 **USD**，展示成美元，最小单位是美分。沙盒账号对人民币的开通情况不稳定，先不做成多币种。
2. 商品管理页面对**已登录用户**开放。付费墙对打开该页的人可见；结账邮箱由 Stripe 托管页收集，不强制先注册本站账号。
3. 订阅周期 MVP 只允许 **按月** 或 **按年**。

---

## 3. 用户 & 场景

### 3.1 目标用户

| 角色 | 典型画像 | 这个 RD 满足的诉求 |
|------|---------|-------------------|
| **运营** | 已登录，在主页改商品和上墙 | 建单次商品、建订阅商品，改价改文案，下架，把要卖的放进付费墙 |
| **购买者** | 从主页进入付费墙，可能未登录本站 | 点一个商品就到 Stripe 官方结账页，付完能回到本站看到结果 |

### 3.2 使用场景

#### 场景 1：运营上架一个一次买断的商品

- 触发：要卖一份一次性的数字商品，买家付一次即可。
- 期望：主页进入商品管理 → 新建 → 选「单次」→ 填名称、说明、美元价格 → 保存后出现在商品列表，此时 Stripe 里还没有对应商品。
- 最低要求：价格必须大于 0；名称为空不能保存。

#### 场景 2：运营上架一个按月订阅

- 触发：要按月收费。
- 期望：新建时选「订阅」、周期选「每月」→ 保存成功时，Stripe 沙盒 snow tech sandbox 里已经有同名订阅商品和一条 monthly 价格；本站商品上能看到 Stripe 商品编号。
- 最低要求：Stripe 创建失败时，本站这条商品也不算创建成功，列表里不能出现一条对不上 Stripe 的订阅。

#### 场景 3：购买者从付费墙付款

- 触发：商品已被放进付费墙。
- 期望：主页 → 付费墙 → 点该商品 → 浏览器打开 Stripe 托管结账页。单次商品是一次性付款；订阅商品是订阅结账。付完回到本站成功页；中途关掉回到取消页。
- 最低要求：结账页域名是 Stripe 的，不是本站自己画的支付表单。

#### 场景 4：运营把商品撤下付费墙或删除

- 触发：暂时不卖，或商品作废。
- 期望：移出付费墙后，墙上立刻没有它，商品档案还在。删除要先确认；确认后列表和付费墙都不再出现。订阅商品在 Stripe 侧变为停用，不用买家已经产生的账单消失。

---

## 4. 用户故事 & 功能列表

### 4.1 用户故事（MVP / P0）

| 编号 | 用户故事 | 对应功能 |
|-----|---------|---------|
| US-MVP-01 | 作为 **打开主页的人**，我希望 **在主页看到商品与付费的入口**，以便 **进入商品管理或付费墙** | F01 |
| US-MVP-02 | 作为 **运营**，我希望 **新建、修改、删除单次商品**，以便 **卖一次性购买** | F02 / F03 |
| US-MVP-03 | 作为 **运营**，我希望 **新建订阅商品时 Stripe 沙盒里同步出现订阅商品**，以便 **按月或按年收费和 Stripe 对得上** | F04 |
| US-MVP-04 | 作为 **运营**，我希望 **把商品加入或移出付费墙并排序**，以便 **控制墙上卖什么、怎么排** | F05 |
| US-MVP-05 | 作为 **购买者**，我希望 **点付费墙上的商品后可选支付渠道并发起结账**，以便 **用 Stripe / PayPal / Apple / Google 之一完成单次支付或订阅** | F06 / F08 |
| US-MVP-06 | 作为 **购买者**，我希望 **付完或取消后回到本站并看到结果**，以便 **知道这笔有没有完成** | F07 |
| US-MVP-07 | 作为 **购买者**，我希望 **无论用哪条渠道付款，本站订单到账结果一致且不重复入账**，以便 **对账清楚** | F08 / F07 |

P1 / P2 本 RD 不单列。Customer Portal、退款台、内容解锁、live 切换都在 §2.3 范围外。

### 4.2 功能列表

| F 编号 | 功能名称 | 优先级 | 对应用户故事 | 一句话说明 |
|--------|---------|--------|------------|-----------|
| F01 | 主页入口 | P0 | US-MVP-01 | 作品墙主页增加入口，进入后能看到「商品管理」和「付费墙」两块 |
| F02 | 商品列表 | P0 | US-MVP-02 | 列出全部未删除商品，能看出是单次还是订阅、价格、是否在付费墙上、订阅是否已写到 Stripe |
| F03 | 单次商品新建 / 修改 / 删除 | P0 | US-MVP-02 | 单次商品对应渠道一次性支付；新建时不在 Stripe 预建商品 |
| F04 | 订阅商品新建 / 修改 / 删除 | P0 | US-MVP-03 | 新建时在 snow tech sandbox 创建 Stripe Product 和按月或按年的 Price；修改名称说明会更新 Stripe；改价会新建一条 Price 并停用旧价 |
| F05 | 付费墙编排 | P0 | US-MVP-04 | 商品可加入、移出付费墙；墙上按排序展示；删除的商品不能留在墙上 |
| F06 | 唤起结账 | P0 | US-MVP-05 | 只对墙上商品可点；先选渠道再下单；Stripe 跳托管页，其他渠道托管或 mock |
| F07 | 支付结果回站 | P0 | US-MVP-06 | 成功、取消两个回跳页；渠道通知或 mock 确认后，本站订单或订阅状态与之一致 |
| F08 | 多渠道支付 | P0 | US-MVP-05 / 07 | 支持 `stripe` / `paypal` / `apple` / `google`；统一 checkout → webhook/confirm → 幂等到账 |

---

## 5. 功能详细说明

### 5.1 F01 主页入口

作品墙主页（现有「作品墙」首页）增加一块入口，文案体现「商品与付费」。点击进入商品与付费页。该页上方或并排提供两个去处：

- **商品管理**：给运营建档、改档、删除、上下付费墙。
- **付费墙**：给购买者看在售商品并发起支付。

未登录打开「商品管理」时，先走本站已有登录，不能在未登录时改商品。付费墙本身可以不登录就浏览和点击。

### 5.2 F02 / F03 单次商品

#### 字段

| 字段 | 规则 | 必填 | 异常 |
|------|------|------|------|
| 类型 | 固定为「单次」。创建后不能改成订阅 | ✅ | 试图改类型时拒绝，提示另建一条 |
| 名称 | 1～80 字 | ✅ | 空则不能保存 |
| 说明 | 0～500 字，纯文本 | ❌ | 超长拒绝 |
| 价格 | 大于 0 的美元金额，最多两位小数，内部按美分保存 | ✅ | 0、负数、超过两位小数拒绝 |
| 是否在付费墙 | 新建默认不在墙上 | ✅ | — |

新建、修改成功后只写本站商品。买家真正付款时，才按这条商品的名称和金额发起 **一次性** Checkout，不要求事先在 Stripe 有 Product。

删除：点删除先确认「删除后付费墙和列表都不再显示」。确认后本站标记删除。若它正在墙上，同时移出。

### 5.3 F04 订阅商品

#### 字段

在单次字段之外增加：

| 字段 | 规则 | 必填 | 异常 |
|------|------|------|------|
| 类型 | 固定为「订阅」。创建后不能改成单次 | ✅ | 同单次，不允许改类型 |
| 周期 | 每月或每年 | ✅ | 其他周期不提供 |
| Stripe 商品编号 | 创建成功后只读展示 | 系统填写 | 创建时 Stripe 失败则整单失败，本站不留半条记录 |

新建流程：

1. 运营填写名称、说明、价格、周期并保存。
2. 系统在 **snow tech sandbox** 创建订阅用的商品，并创建对应周期价格。
3. 两边都成功后，本站列表出现该商品，并展示 Stripe 商品编号。
4. 任一步失败：本站不出现这条商品；若 Stripe 商品已建成但价格失败，Stripe 上该商品应停用，避免留下一个没法卖的订阅商品。页面提示失败原因，可重试。

修改：

- 改名称、说明：本站和 Stripe 商品名称、说明一起改。
- 改价格或周期：Stripe 的已有价格不改金额。系统新建一条价格，作为以后结账用的价格，旧价格停用。已经订阅中的买家保持原价，直到他们自己的订阅周期规则另行处理（本 RD 不提供「给所有在订用户立刻改价」）。
- 删除：确认后本站标记删除、移出付费墙，并把 Stripe 商品停用。不删除 Stripe 对象。

### 5.4 F05 付费墙编排

- 商品列表上可以「加入付费墙」或「移出付费墙」。
- 付费墙只展示：未删除、且标记为在墙上的商品。
- 运营可以调整墙上顺序，购买者看到的顺序与此一致。
- 墙上同时可以有单次商品和订阅商品，卡片上必须能看出是哪一种、价格、订阅周期。

### 5.5 F06 唤起结账

购买者点击付费墙中的一张商品卡片：

1. 若商品已删除或不在墙上，不打开支付页，提示「这个商品现在不能买」。
2. 展示可选支付渠道（至少 Stripe、PayPal、Apple、Google；可按端隐藏）。
3. 选定渠道后调用本站 `checkout`，传入 `product_id` + `provider`。
4. **Stripe**：返回托管页 URL，浏览器整页跳转（与原逻辑一致）；单次为一次性支付，订阅用当前有效 Stripe Price。
5. **PayPal / Apple / Google**：有正式密钥时跳渠道结账；无密钥时返回 `mock=true` 与 `session_id`，前端走确认接口完成到账（与 Stripe webhook 同一套订单状态机）。
6. 本站不收集卡号。

### 5.6 F08 多渠道支付

| 渠道 | Web MVP | 说明 |
|------|---------|------|
| stripe | 真实 Checkout（沙盒） | 对齐雪沙盒 snow tech sandbox |
| paypal | mock 可验收；有密钥可接 Orders | 到账写同一 `pay_order` |
| apple | mock 可验收（Web）；真机 IAP 后续 | session 前缀区分渠道 |
| google | mock 可验收（Web）；Play Billing 后续 | 同上 |

统一规则：

1. 下单先插 `pay_order`（created），再拉起渠道。
2. 成功回调 / mock 确认后状态 → paid；订阅类额外写 `pay_subscription`（mock 可用合成 subscription id）。
3. 同一 `checkout_session_id` 重复确认不改变已 paid 订单的金额副作用（幂等）。
4. 取消 / 过期 → canceled。

### 5.7 F07 回到本站

- 支付成功：回到本站成功页，文案说明已收到 Stripe 的结账完成（具体权益不开通，见范围外）。
- 用户取消或关闭：回到本站取消页，商品仍在，可以再点一次。
- 若人已经回到成功页，但 Stripe 通知还没到：页面可以先写「结账已提交，到账确认中」。通知到达后，订单状态变为已支付；订阅状态变为生效中。通知若判定未支付，不能把状态写成已支付。

### 5.7 空状态与异常

- 商品列表为空：提示去新建，并区分单次和订阅。
- 付费墙为空：提示「还没有可购买的商品」，没有可点的支付按钮。
- Stripe 沙盒不可用：新建订阅失败；点击支付失败。都要有可读错误，不能白屏。
- 删除、移出付费墙：删除必须二次确认。移出付费墙可以一次点击完成。

---

## 6. 非功能需求

| 类型 | 验收标准 |
|------|---------|
| **性能** | 商品列表、付费墙在 100 个商品时，打开到可点击 ≤ 2 秒（本机沙盒、网络正常）。点击商品后，若 Stripe 在 10 秒内返回结账地址，应完成跳转 |
| **安全** | 卡号不经过本站。Stripe 密钥只出现在服务端环境，不出现在前端包、仓库、文档正文。删除商品必须二次确认。支付结果以 Stripe 签名通知为准，不能只信浏览器回跳 |
| **环境** | 验收环境是 Stripe 沙盒 **snow tech sandbox**。使用真实银行卡扣款视为失败 |
| **兼容** | 桌面 Chrome / Safari / Edge 最近两个正式版。结账跳转在上述浏览器中能打开 Stripe 托管页 |
| **本地化** | 界面简体中文。金额展示为美元，例如 `$9.99 / 月` |
| **隐私** | 本 RD 不接第三方统计 SDK。购买者邮箱以 Stripe 结账页收集到的为准，本站只保存 Stripe 回传的客户标识和会话标识，不另做一套卡资料 |

---

## 7. 验收标准（AC）

### 7.1 MVP 验收清单

测试前确认 Stripe CLI 或 Dashboard 当前沙盒名称为 **snow tech sandbox**。用 Stripe 测试卡，不用真实卡。

| AC 编号 | 验收项 | 操作步骤 / 输入 | 预期结果 | 通过 |
|--------|-------|----------------|---------|------|
| AC-MVP-01 | 主页入口 | 打开作品墙首页 | 能看到商品与付费入口；点进去能分别进入商品管理和付费墙 | ☐ |
| AC-MVP-02 | 新建单次商品 | 已登录。新建单次商品，名称「一次明信片」，价格 9.99 美元 | 列表出现该商品，类型为单次。此时 Stripe 沙盒产品列表中没有一条必须事先存在的同名 Product | ☐ |
| AC-MVP-03 | 新建订阅商品 | 新建订阅，名称「每月手账」，价格 4.99 美元，周期每月 | 本站保存成功并显示 Stripe 商品编号。在 snow tech sandbox 中能找到该 Product，且有一条 monthly、4.99 USD 的价格 | ☐ |
| AC-MVP-04 | Stripe 失败不留半条订阅 | 断开 Stripe 或使用无效测试密钥后新建订阅 | 本站列表没有这条新商品；页面有失败提示 | ☐ |
| AC-MVP-05 | 校验 | 名称为空、价格为 0、价格为 -1 分别保存 | 三条都不入库，并有明确提示 | ☐ |
| AC-MVP-06 | 修改订阅改价 | 把「每月手账」改为 6.99 美元 | 本站显示 6.99。Stripe 上新增一条 6.99 的价格，旧的 4.99 价格不再用于新结账。商品编号不变 | ☐ |
| AC-MVP-07 | 加入付费墙 | 把「一次明信片」和「每月手账」加入付费墙，并调整顺序 | 付费墙只出现这两件，顺序与设置一致。未加入的商品不出现 | ☐ |
| AC-MVP-08 | 单次结账托管页 | 在付费墙点击「一次明信片」 | 浏览器进入 Stripe 托管 Checkout，模式为一次性支付，金额 9.99 USD。页面不是本站表单 | ☐ |
| AC-MVP-09 | 订阅结账托管页 | 在付费墙点击「每月手账」 | 进入 Stripe 托管 Checkout，模式为订阅，价格与当前有效 Stripe 价格一致 | ☐ |
| AC-MVP-10 | 测试卡支付成功 | 在托管页用 Stripe 测试卡完成支付 | 回到本站成功页。Stripe 通知到达后，本站该笔状态为已支付；若是订阅，订阅状态为生效中 | ☐ |
| AC-MVP-11 | 取消支付 | 在托管页点击返回或取消 | 回到本站取消页。商品仍在付费墙。本站不把该笔标成已支付 | ☐ |
| AC-MVP-12 | 删除 | 删除「一次明信片」并在确认框点确认 | 商品列表和付费墙都不再显示。未确认则商品还在 | ☐ |
| AC-MVP-13 | 删除订阅 | 删除「每月手账」并确认 | 本站不再展示。Stripe 上该商品为停用，对象仍可在 Dashboard 查到 | ☐ |
| AC-MVP-14 | 墙上已下架商品 | 直接调用结账接口，传入已删除或不在墙上的商品 | 不返回可跳转的托管页地址，购买者停留在本站并看到不能购买 | ☐ |
| AC-MVP-15 | 沙盒隔离 | 查看本次验收产生的 Stripe 对象所在账号 | 全部位于 snow tech sandbox，没有 live 模式扣款 | ☐ |
| AC-MVP-16 | 多渠道选择 | 付费墙点商品 | 可见 Stripe / PayPal / Apple / Google（或按端裁剪后仍 ≥2） | ☐ |
| AC-MVP-17 | PayPal mock | 选 PayPal 购买墙上商品并确认 | 订单变为 paid；重复确认不双写 | ☐ |
| AC-MVP-18 | Apple / Google mock | 分别选 Apple、Google 走 mock | 与 Stripe 成功后订单字段一致（status=paid） | ☐ |

### 7.2 全局回归

- 作品墙原有内容、宝宝手账入口仍可打开。
- 未登录不能保存、修改、删除商品。
- 刷新付费墙不会重复创建 Stripe 订阅商品。

---

## 8. 里程碑

| 阶段 | 内容 | 出口 |
|------|------|------|
| M1 文档 | 本 PRD + 技术设计评审 | 范围和沙盒名称确认 |
| M2 商品管理 | F01～F04 | AC-MVP-01～06、12～13 |
| M3 付费墙与结账 | F05～F07 | AC-MVP-07～11、14～15 |
| M3b 多渠道 | F08 | AC-MVP-16～18 |
| M4 沙盒验收 | 全表打勾 | 全部 AC 通过后才允许讨论 live |

具体日期在评审时填写。本 RD 不包含切到生产的里程碑。

---

## 9. 风险与依赖（产品视角）

| # | 风险 / 依赖 | 影响 | 产品上怎么处理 |
|---|------------|------|----------------|
| 1 | 依赖 Stripe 沙盒 snow tech sandbox 的密钥和网络 | 建不了订阅、打不开结账 | 失败要能看懂；验收前先确认沙盒名称 |
| 2 | 只做货架，不做内容解锁 | 付完用户可能问「我买到了什么」 | 成功页写明本版只确认付款，不解锁站内功能 |
| 3 | 订阅改价不影响已在订用户 | 运营可能以为所有人立刻变价 | 改价说明写在表单旁：只影响新结账 |
| 4 | 币种先只做美元 | 和中文界面并存 | 界面标明 USD |

---

## 10. 发布与运营

### 10.1 发布

先只对能访问本机或内网环境的人开放。沙盒验收通过前，入口可以跟着站点一起出现，但密钥必须是 snow tech sandbox 的测试密钥。

### 10.2 埋点（只记事件名，不接第三方 SDK）

| 事件 | 何时 |
|------|------|
| pay_home_open | 打开商品与付费页 |
| product_create_ok / product_create_fail | 新建成功或失败，带类型单次或订阅 |
| paywall_click | 点击墙上商品，带商品类型 |
| checkout_redirect_ok / checkout_redirect_fail | 拿到托管页地址或失败 |
| checkout_return_success / checkout_return_cancel | 回到本站 |

### 10.3 FAQ

1. 单次商品为什么 Stripe 里一开始没有商品？因为单次是去结账时才做一次性支付，不在新建时预建订阅商品。
2. 订阅商品新建失败，列表里会有残缺数据吗？不会。Stripe 没成功，本站就不保留这条。
3. 能不能用真实卡验收？不能。只用测试卡，环境是 snow tech sandbox。
4. 付完能看宝宝手账的付费内容吗？不能。本 RD 不锁内容。
5. 删除订阅后，以前的账单还在吗？在。Stripe 里商品只是停用。

---

## 11. 附录 A：参考

| 参考 | 说明 |
|------|------|
| Stripe Checkout 托管页 | 买家在 Stripe 域名完成付款，本站只负责跳去和跳回 |
| Stripe 订阅商品 | Product + 按周期 Price。新建订阅商品时创建这两样 |
| 本项目 Stripe CLI 说明 | `.cursor/skills/stripe-cli/SKILL.md`，沙盒与 `checkout sessions create` |
| 渠道账号申请 | 见附录 C（检索日期 2026-10-18） |

不在这里展开实现步骤。

---

## 12. 附录 B：链接索引

| 类型 | 链接 |
|------|------|
| 本 PRD | `doc/rd/drama_walker/RD001-product-paywall/requirement.md` |
| 技术设计 | `doc/rd/drama_walker/RD001-product-paywall/tech-design.md` |
| 索引 | `doc/rd/drama_walker/RD001-product-paywall/rd-RD001-product-paywall-index.md` |
| 主页代码（入口将加在这里） | `front_end/snow_world/src/pages/Profile.tsx` |
| 需求总索引 | `doc/rd/rd-index.md`（评审确认后再登记） |

---

## 13. 附录 C：支付渠道账号申请方式（2026-10-18）

> 本附录只写**怎么申请 / 开通账号**，不写接入代码。费率、国家可用性以各平台当时官方页为准。  
> 与本 RD 关系：**MVP 用 Stripe 沙盒 + PayPal/Apple/Google mock**；正式密钥与 live 收款不在本 RD（见 §2.3）。商店（Apple / Google）替开发者收款；Stripe / PayPal 是支付服务商，把卡与本地方式接进商家订单。

### 13.0 对照速览

| 渠道 | 申请什么 | 费用（官方当前表述） | 沙盒 / 测试 | 本 RD MVP |
|------|---------|---------------------|------------|-----------|
| Stripe | Stripe 账号 → 填业务资料 → live 前完成企业核验 | 开户本身无会员年费；按交易收费 | 注册后即可用 sandbox | 真实沙盒 **snow tech sandbox** |
| PayPal | 商家 Business 账号 + Developer Dashboard 应用凭证 | 开户无月费；收款按交易收费 | Developer 默认带 sandbox 买卖家账号 | 无密钥时 mock |
| Apple | Apple Developer Program → App Store Connect → Paid Apps Agreement + 税银 | 会员 **99 USD/年**（地区可能显示本币） | IAP 需协议 Active 后用 sandbox 测试账号 | Web mock；真机 IAP 后续 |
| Google | Play Console 开发者账号 → Payments profile + 银行 | 一次性注册费 **25 USD** | Play Billing 在 Play Console / 许可测试账号侧测 | Web mock；Play Billing 后续 |

### 13.1 Stripe

**入口**

- 注册：https://dashboard.stripe.com/register  
- 账号设置 / 业务核验：https://docs.stripe.com/get-started/account/set-up  
- 创业场景入门（含注册步骤摘要）：https://docs.stripe.com/get-started/use-cases/startup  

**申请步骤（官方流程摘要）**

1. 在 Dashboard 用邮箱、姓名、国家、密码创建账号。  
2. 填写 business profile；验证邮箱。  
3. 注册后即可在 **sandbox** 测 Checkout / 订阅，不影响 live。  
4. 要 **live 收款**：在 Account settings 完成业务类型、税务、业务与个人核验、对客信息（statement descriptor 等）、收款银行；按提示打开 2FA；同意并提交。激活后才从 sandbox 切到 live。  
5. 若 Dashboard 出现核验请求：只在 Dashboard 的 Account verifications 上传材料（PDF/JPEG/PNG），不要邮件寄证件。可接受材料因国家与主体类型而异，见 https://docs.stripe.com/acceptable-verification-documents  

**本项目注意**

- 验收账号名须可核对为 **snow tech sandbox**；密钥只用测试前缀，禁止 `sk_live_` 进本 RD 验收环境。  
- Secret key 只放服务端环境变量，不进前端与仓库正文。

### 13.2 PayPal

**入口**

- 开通商家账号：https://www.paypal.com/us/business/open-business-account（各地区入口文案可能不同，以当地 PayPal 商务注册页为准）  
- 开发者 / REST：https://developer.paypal.com/api/get-started  
- Sandbox 账号：https://developer.paypal.com/sandbox-testing/accounts  

**申请步骤（官方流程摘要）**

1. **Business 账号**：在线注册。官方说明通常需要法定全名、邮箱、密码、税号或 SSN（视主体与地区）、业务描述、企业银行信息。开户与月维护官方写明无费用；收款按交易收费。个人/自雇可用本人姓名开 Business，不一定要 LLC。  
2. **Developer**：用账号登录 Developer Dashboard → **Apps & Credentials** → 使用默认 REST 应用或 **Create App** → 复制 **Client ID** 与 **Client Secret**。  
3. **Sandbox**：开发者账号默认带一个 personal（买家）和一个 business（卖家）sandbox 账号；在 Testing Tools → Sandbox Accounts 查看或再建。沙盒登录：`https://www.sandbox.paypal.com/signin/`。  
4. **Go live**：官方写明上线集成需要 **PayPal Business**；美国以外测集成也常依赖 Business。生产 Client ID / Secret 同样在 Apps & Credentials 的 Live 侧取。平台类（Platform）上线另有合作方审批流程，本 RD 按普通商家收款理解即可。

**本项目注意**

- MVP 无正式密钥时走 `confirm_mock`；拿到沙盒 Client ID/Secret 后再替换 mock，仍不切 live。

### 13.3 苹果 App Store（内购 / 订阅收款）

**入口**

- 加入计划：https://developer.apple.com/programs/enroll/  
- 注册说明：https://developer.apple.com/help/account/membership/program-enrollment/  
- App Store Connect 总流程：https://developer.apple.com/help/app-store-connect/get-started/app-store-connect-workflow/  
- 签署付费协议：https://developer.apple.com/help/app-store-connect/manage-agreements/sign-and-update-agreements/  
- 内购配置概览：https://developer.apple.com/help/app-store-connect/configure-in-app-purchase-settings/overview-for-configuring-in-app-purchases/  

**申请步骤（官方流程摘要）**

1. 准备开启双重认证的 **Apple Account**，使用法定姓名（别名/昵称会拖慢审核）。须达到所在地区法定成年年龄。  
2. **个人 / 个体**：核对法定姓名、邮箱、电话、地址（不接受 PO Box）。  
3. **组织**：须有可与 Apple 签约的法律实体（不接受 DBA / 商号 / 分支）；提供 **D-U-N-S**；报名人须有签约授权；工作邮箱域名与组织一致；官网须公开可用且域名归属该组织。  
4. 信息通过后签署 Apple Developer Program License Agreement，并支付会员费（官方：**99 USD/会员年**，地区可能显示本币；符合条件的非营利/教育/政府可申请减免）。  
5. 用同一 Apple Account 登录 **App Store Connect**。要卖付费 App 或 **In-App Purchase**：Account Holder 在 **Business → Agreements** 签署 **Paid Apps Agreement**，再填银行与税务（美国主体多为 W-9；非美多为 W-8 系列，以 Connect 提示为准）。  
6. 官方注明：Paid Apps Agreement 须为 **Active**，才能在 sandbox 测 IAP。之后在 Connect 建内购商品、接 StoreKit、用 sandbox 测试账号验收；真机上架需 App Review（本 RD 范围外）。

**本项目注意**

- Web MVP 用 mock；真 IAP 依赖已上架或可测的 App + Active 付费协议，另开变更。

### 13.4 谷歌 Google Play（Play Billing 收款）

**入口**

- Play Console 入门 / 注册：https://support.google.com/googleplay/android-developer/answer/6112435  
- 注册所需信息：https://support.google.com/googleplay/android-developer/answer/13628312  
- 身份核验：https://support.google.com/googleplay/android-developer/answer/10841920  
- 关联付款资料：https://support.google.com/googleplay/android-developer/answer/3092739  
- 创建 Payments profile：https://support.google.com/paymentscenter/answer/7161426  
- 填写收款银行：https://support.google.com/googleplay/android-developer/answer/7161440  
- Play Billing 准备：https://developer.android.com/google/play/billing/getting-ready  

**申请步骤（官方流程摘要）**

1. 用将作为所有者的 **Google 账号** 注册 Play Console 开发者账号。  
2. 缴纳一次性注册费 **25 USD**（官方列出的卡组织：MasterCard / Visa / Amex 等；预付卡不接受；可用卡种因地而异）。  
3. 选择账号类型：**Personal** 或 **Organization**。个人账号在 2023-11-13 之后注册的，上架前须满足封闭测试等要求；另有设备核验要求（以 Help 最新文为准）。  
4. 完成身份核验（可能要求法定姓名下的政府证件与信用卡；信息不实可能导致注册费不退）。组织侧通常还需 **D-U-N-S** 等。填写开发者对外名称、法定姓名与地址、联系邮箱/电话、展示用开发者邮箱等。  
5. **卖付费应用或应用内商品**：须在 Google Payments Center 建 **Payments profile**，并与 Play 开发者账号关联（建好后通常自动关联；官方写明关联后一般不可拆，改绑往往要新账号）。在 Play Console 的 Payments / 付款设置里创建 profile，填法定商户名与实体地址（不接受 PO Box）、联系人、对外网站与客服邮箱、账单摘要名等。  
6. 在付款设置中添加**与商户资料同国家/地区**、可收 EFT/电汇的银行账户，并按提示完成验证，才能收到 Google 的商家打款。  
7. 在 Play Console 配置一次性商品 / 订阅（基础方案与优惠等），再接 Play Billing Library；许可测试账号测购买。完整上架审核不在本 RD。

**本项目注意**

- Web MVP 用 mock；真 Play Billing 依赖已配置商品的 App 与有效 Payments profile，另开变更。

### 13.5 本附录使用的官方 URL（均已打开核对）

| 平台 | URL |
|------|-----|
| Stripe 注册 | https://dashboard.stripe.com/register |
| Stripe 账号设置 | https://docs.stripe.com/get-started/account/set-up |
| Stripe 入门用例 | https://docs.stripe.com/get-started/use-cases/startup |
| Stripe 核验材料 | https://docs.stripe.com/acceptable-verification-documents |
| PayPal 商家开户 | https://www.paypal.com/us/business/open-business-account |
| PayPal REST 入门 | https://developer.paypal.com/api/get-started |
| PayPal Sandbox | https://developer.paypal.com/sandbox-testing/accounts |
| Apple 加入计划 | https://developer.apple.com/programs/enroll/ |
| Apple 注册说明 | https://developer.apple.com/help/account/membership/program-enrollment/ |
| App Store Connect 流程 | https://developer.apple.com/help/app-store-connect/get-started/app-store-connect-workflow/ |
| Apple Paid Apps Agreement | https://developer.apple.com/help/app-store-connect/manage-agreements/sign-and-update-agreements/ |
| Apple 内购概览 | https://developer.apple.com/help/app-store-connect/configure-in-app-purchase-settings/overview-for-configuring-in-app-purchases/ |
| Play Console 入门 | https://support.google.com/googleplay/android-developer/answer/6112435 |
| Play 注册信息 | https://support.google.com/googleplay/android-developer/answer/13628312 |
| Play 身份核验 | https://support.google.com/googleplay/android-developer/answer/10841920 |
| Play 关联付款资料 | https://support.google.com/googleplay/android-developer/answer/3092739 |
| Google Payments profile | https://support.google.com/paymentscenter/answer/7161426 |
| Play 收款银行 | https://support.google.com/googleplay/android-developer/answer/7161440 |
| Play Billing 准备 | https://developer.android.com/google/play/billing/getting-ready |

> 入口会过期。再次申请前请重新打开上表链接，勿只复述本文旧句。

---

## 变更记录

| 日期 | 版本 | 修改人 | 变更说明 |
|------|------|--------|---------|
| 2026-09-24 | v0.1 | 待定 | 按「商品管理 + 付费墙 + Stripe Checkout 托管页 + snow tech sandbox」写初稿 |
| 2026-10-18 | v0.2 | Agent | 付费墙增加 F08：Stripe / PayPal / Apple / Google；统一到账与幂等；mock 可验收 |
| 2026-10-18 | v0.3 | Agent | 附录 C：补充 Stripe / PayPal / Apple / Google 账号申请方式与官方入口（检索日 2026-10-18） |
