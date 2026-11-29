# RD009 宝宝手账阿里云部署 - 技术设计文档（Tech Design）

> 文档类型：**技术设计文档** —— 回答「在阿里云上怎么部署、三套方案怎么选、安全和账单怎么卡死」。
> 前置：[requirement.md](./requirement.md)。不超出 PRD 范围（只部署手账，不上 K8s）。
> 关键词：**轻量应用服务器 · RDS · OSS · Nginx · HTTPS**
> 状态标签：`草稿`

费用为 **2026 年阿里云公开活动价量级**（轻量 2 核 2G 抢购约 38 元/年、常规约 68 元/年；RDS MySQL 基础版倚天 1 核 2G 活动约 88 元/年）。下单以控制台为准。活动页参考：[轻量选购](https://www.aliyun.com/daily-act/ecs/activity_selection)、[RDS](https://www.aliyun.com/product/rds)。

---

## 1. 技术卡片

| 字段 | 内容 |
|------|------|
| 对应 RD | RD009 |
| 设计文档名称 | 宝宝手账阿里云低成本安全部署 |
| 技术负责人 | 待定 |
| 创建日期 | 2026-10-03 |
| 版本号 | v0.1 |
| **涉及端** | 前端 `front_end/snow_world` 静态构建；后端 `back_end` 单进程 Gin :8882；MySQL 8 |
| **生产不部署** | ES/Kibana、Skill 管理写接口公网、桌面宠物依赖、本地 `data/picture` 扫盘导入 |
| **推荐方案** | **方案 B**（轻量 + RDS 基础版）；预算极紧且能接受同机库 → **方案 A** |
| **预估首年（家庭）** | A：约 40～80 元；B：约 130～200 元；C：B + OSS/CDN 按量（照片少时仍可能 < 300 元） |

---

## 2. 需求映射（WHAT → HOW）

| PRD F | 功能 | 本章 | 落点 |
|-------|------|------|------|
| F01 | HTTPS 入口 | §4、§6 | Nginx 443 → 静态 dist + `/snow/` 反代 127.0.0.1:8882 |
| F02 | 三档方案 | §3 | A 单机 / B 拆库 / C 拆对象存储 |
| F03 | 备份 | §7.3 | 轻量快照 + mysqldump / RDS 备份 + OSS 生命周期 |
| F04 | 最小暴露面 | §7 | 防火墙只开 443、22（限 IP） |
| F05 | 升级路径 | §3.4 | A→B→C，应用几乎不用重写，只改连接串和存储驱动 |

---

## 3. 可部署方案对比（核心）

手账运行时只要四件事：**静态页、Go API、MySQL、图片文件**。  
RD005 设计里图片走 SeaweedFS；家庭规模可先用本机磁盘或直接 OSS。ES 不是手账 MVP 必需。

```
用户浏览器 (HTTPS :443)
        │
        ▼
   Nginx（轻量 / ECS）
   ├─ /          → 前端 dist（或 OSS+CDN）
   └─ /snow/     → 127.0.0.1:8882  (Go，不对公网监听)
        │
        ├─ MySQL  （本机 Docker 或 RDS 内网）
        └─ 图片    （本机磁盘 / SeaweedFS 内网 / OSS）
```

### 3.1 方案 A — 最便宜（一台轻量打天下）

| 项 | 选择 |
|----|------|
| 计算 | **轻量应用服务器** 2 核 2G、40G ESSD、峰值 200Mbps（家庭完全够） |
| 地域 | 要备案域名：华东/华北/华南；**不备案**：香港轻量（贵一些、延迟高一点） |
| 软件 | Docker Compose：`snow`（Go）+ `mysql:8`；宿主机 Nginx |
| 图片 | 先写本机目录（如 `/data/baby-media`），Go 仍走现有上传接口 |
| 备份 | 轻量 **自动快照** 每天 1 份留 7 天 + 每周 `mysqldump` 拷到另一块 OSS（可极小 bucket） |

**安全够用的前提（必须同时做，否则 A 不算「安全」）：**

1. MySQL 只绑 `127.0.0.1`，安全组/防火墙 **不放行 3306**。
2. Go 只监听 `127.0.0.1:8882`，公网只 443。
3. SSH 改密钥登录、禁密码；22 只放你家出口 IP（没有固定 IP 就用阿里云「会话管理」少开 22）。
4. 全站 HTTPS（阿里云免费 DV 证书或 Let's Encrypt）。
5. 数据库账号不用 root 对外；`snow.conf` 权限 600。

**优点：** 年费最低、组件少、一个人能维护。  
**缺点：** 磁盘坏/误 `rm` 时库和照片在同一台；2G 内存上 MySQL+Go+Nginx 要限制 MySQL `innodb_buffer_pool`（256～512MB）。  
**适合：** 只有自己家用、照片 < 30GB、能接受「机器没了靠快照回」。

### 3.2 方案 B — 推荐（便宜和安全的平衡）**【默认采用】**

在方案 A 上把 **数据库拆到 RDS**：

| 项 | 选择 |
|----|------|
| 计算 | 仍用轻量 2 核 2G（只跑 Nginx + Go） |
| 数据库 | **RDS MySQL 基础系列** 1 核 2G + 50GB（活动价量级约 88 元/年） |
| 网络 | 轻量与 RDS **同地域同 VPC / 内网地址**；RDS **不分配公网** |
| 备份 | RDS 自动备份 7 天 + 轻量快照（代码和 Nginx 配置） |

**比 A 多出来的安全：** 库与应用故障域分离；RDS 有自动备份/时间点恢复，比自己记 dump 稳。  
**仍便宜：** 家庭负载用基础版即可，**不要**上高可用系列（文档活动价可到三千+/年，家庭浪费）。  
**适合：** 准备给老人长期用、不能接受「整机没了手账没了」。

### 3.3 方案 C — 照片变多以后（加固存储）

在 B 上把媒体放到 **OSS**：

| 项 | 选择 |
|----|------|
| 对象存储 | OSS 标准存储，Bucket **私有**；上传用 STS 或后端中转 |
| 访问 | 浏览器用 **签名 URL**（短过期）或 OSS + CDN **鉴权**，禁止公共读 |
| CDN | 可选；家庭流量很小，可先直连 OSS 同地域 |
| SeaweedFS | 若坚持与 RD005 一致，可在轻量再起一个 Filer，**只监听内网**；照片过 50GB 再迁 OSS |

**适合：** 视频多、备份 zip 大、系统盘 40G 不够。  
**费用：** OSS 存储约 0.12 元/GB/月量级 + 少量下行；家庭年增几十 GB 仍远低于再买一块云盘乱放。

### 3.4 怎么选（决策）

| 条件 | 选 |
|------|----|
| 先上线、预算死死压到几十块、人能每周看一眼快照 | **A** |
| 默认、给家里人用一年以上 | **B** |
| 系统盘报警 / 开始存视频 | **C** |
| 要做公开社区、要 SLA | 超出本 RD，另开：ECS 包年 + RDS 高可用 + WAF |

**不推荐（又贵或不安全）：**

- 一台 ECS 公网暴露 3306 / 8882。
- 一上来 ACK/K8s、SLB、WAF 包年（家庭场景贵且运维重）。
- 对象存储 **公共读** 把宝宝照片挂成全世界 URL。
- 为省备案把整站放在未加密 HTTP。

---

## 4. 应用侧改造（三套方案共用）

生产不要让浏览器访问 `http://域名:8882`（当前开发态 `api.config.ts` 在非 loopback 时会拼 `:8882`）。

**约定：**

1. 构建前端：`VITE_API_HOST=` 空或同源，例如 `https://baby.example.com`。
2. Nginx：`location /snow/` proxy_pass `http://127.0.0.1:8882`；WebSocket 若无则忽略。
3. Go：`SNOW_LISTEN_ADDR=127.0.0.1:8882`（已有环境变量则沿用）。
4. CORS：生产只允许手账域名；不要 `*`。
5. `VITE_ENABLE_BABY=true` 再构建；Skill 管理、`/pay` 生产构建可关掉入口（Nginx 也可直接 `return 404`）。

证书：轻量控制台绑定已购 DV 证书，或 certbot。HTTP-01 需要 80 临时开放或已备案。

---

## 5. 参考编排（方案 A/B）

目录建议（服务器上，不是仓库强制）：

```
/opt/snow/
  docker-compose.yml
  back_end/snow          # 编译产物
  back_end/conf/snow.conf
  front_end/dist/
  data/                  # 仅方案 A 的媒体
```

`docker-compose` 示意（方案 A 含 mysql；方案 B 删 mysql 服务，conf 改 RDS 内网）：

```yaml
services:
  mysql:
    image: mysql:8.0
    network_mode: host   # 或 bridge + 只暴露 127.0.0.1:3306
    environment:
      MYSQL_DATABASE: snow
      MYSQL_USER: snow
      MYSQL_PASSWORD: "从环境变量读，不要提交仓库"
    volumes:
      - mysql_data:/var/lib/mysql
    command: ["--bind-address=127.0.0.1", "--innodb-buffer-pool-size=256M"]
volumes:
  mysql_data: {}
```

Go 用 systemd 或 compose 的 `network_mode: host` 听 127.0.0.1:8882。  
初始化表：仓库 `scripts/init_mysql_schema.sh`（连内网 RDS/本机）。

---

## 6. Nginx 最小配置

```nginx
server {
    listen 443 ssl http2;
    server_name baby.example.com;
    ssl_certificate     /etc/nginx/certs/fullchain.pem;
    ssl_certificate_key /etc/nginx/certs/privkey.pem;

    root /opt/snow/front_end/dist;
    location / {
        try_files $uri $uri/ /index.html;
    }
    location /snow/ {
        proxy_pass http://127.0.0.1:8882;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-Proto https;
        client_max_body_size 32m;
    }
}
server {
    listen 80;
    server_name baby.example.com;
    return 301 https://$host$request_uri;
}
```

防火墙：入站 **443、80**（仅跳转）、**22（源 IP 限制）**。

---

## 7. 安全基线（上线门禁）

### 7.1 网络

| 项 | 要求 |
|----|------|
| 公网端口 | 仅 80/443；（可选）22 限制 IP |
| RDS/MySQL | 无公网；白名单只有轻量内网网段 |
| 安全组 | 默认拒绝 |

### 7.2 应用与密钥

| 项 | 要求 |
|----|------|
| 配置 | `snow.conf`、Stripe、Gemini Key **不进 git**；用环境变量或权限 600 |
| 登录 | 已有账号体系；生产关调试接口 `/snow/debug`、cmd 任意执行 |
| 上传 | 继续走现有 MIME/大小限制；禁止 `../` |
| OSS | 私有桶 + 签名 URL |

### 7.3 备份与恢复（F03）

| 方案 | 库 | 媒体 | 演练 |
|------|----|------|------|
| A | 快照 + 每周 dump 到 OSS | 同机盘在快照里 | 新轻量拉快照能启动 |
| B | RDS 自动备份 7 天 | 轻量盘快照 | 恢复到临时 RDS 能登录手账 |
| C | 同 B | OSS 跨区域复制可选（家庭可不做） | 抽一张图签名下载 |

### 7.4 账号

阿里云主账号开 MFA；日常用 RAM 子账号，只授轻量/RDS/OSS；AccessKey 不写进前端。

---

## 8. 费用量级（家庭，人民币/年）

| 方案 | 计算 | 数据库 | 存储/其他 | 合计量级 |
|------|------|--------|-----------|----------|
| A | 轻量 38～79 | 0（自建） | 快照很少 | **~40～80** |
| B | 同上 | RDS 基础 ~88 | 内网流量可忽略 | **~130～200** |
| C | 同 B | 同 B | OSS+偶尔 CDN | **~150～300**（视照片） |
| 反例：ECS+RDS 高可用+SLB | 高 | 三千+ | 高 | 不适合本 RD |

另计：域名（几十元/年）、大陆 **备案**（免费但要时间）、短信登录（本 RD 不做）。

长期持有：轻量抢购续费会涨（文档有老用户约 79 元/年量级）；ECS 经济型 e 2 核 2G 活动约 99 元/年、带宽更死，适合「续费稳定」而不是「峰值带宽」。家庭站点仍优先轻量。

---

## 9. 上线步骤（方案 B 清单）

1. 买同地域轻量 + RDS 基础版；RDS 仅内网、白名单轻量。
2. 备案域名（大陆）或改用香港轻量。
3. 服务器：Nginx + 证书；编译 `back_end`；配置 RDS 内网、库名 `snow`、专用账号。
4. 跑 `init_mysql_schema`；导入需要的种子数据（不要把开发机整库含测试脏数据当生产）。
5. `npm run build` 前端，`VITE_API_HOST` 同源；dist 放到 Nginx root。
6. systemd 保活 Go；关 8882 公网。
7. 走 PRD AC-01～05；做一次备份恢复演练。

回滚：保留上一份 `dist` 和上一个 `snow` 二进制；RDS 可按备份点回。

---

## 10. 监控（够用即可）

- 轻量自带 CPU/磁盘监控告警（磁盘 > 80%）。
- 可选：Uptime 探测 HTTPS 5 分钟一次（免费档）。
- 不强制 SLS；日志落本机 rotate 即可。

---

## 11. 任务拆解

| 任务 | 人日 |
|------|------|
| 开通轻量/RDS、备案或香港 | 0.5～7（备案耗时不计入编码） |
| Nginx + 证书 + 反代改造前端 API | 0.5 |
| 部署 Go + 建表 + 关公网端口 | 0.5 |
| 备份脚本 + 恢复演练 | 0.5 |
| **合计（不含备案等待）** | **~2 人日** |

---

## 12. 链接与变更

| 类型 | 链接 |
|------|------|
| PRD | [requirement.md](./requirement.md) |
| 手账技术 | [RD005 tech-design](../../baby-journal/RD002-baby-growth-journal/tech-design.md) |
| 启动本地 | [local-deployer](../../.agent/skills/local-deployer/SKILL.md) |
| 轻量产品 | [帮助中心](https://help.aliyun.com/zh/simple-application-server/product-overview/what-is-simple-application-server) |

| 日期 | 版本 | 说明 |
|------|------|------|
| 2026-10-03 | v0.1 | 方案 A/B/C；推荐 B；费用为活动价量级 |
