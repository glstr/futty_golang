# router 子领域概览

## 1. 子领域名称

路由追踪 (Router Trace / 网络工具)

## 2. 功能说明

提供网络路由追踪（ICMP traceroute）与 IP 属地查询能力。

- **TraceRouter**：向目标主机递增 TTL 发送 ICMP Echo，逐跳采集路由器 IP、耗时、属地信息
- **IP2Region**：基于 ip2region_v4.xdb 离线库，将 IP 解析为 国家/Region/城市/ISP
- **公网 IP 判定**：IsPublicIP 过滤内网/保留地址，避免查库
- **HTTP 接口**：/snow/router/trace 执行追踪；/snow/router/get 获取路由信息

## 3. 外部边界

### 3.1 上游依赖

| 依赖项 | 提供方 | 说明 |
|-------|-------|------|
| ICMP Socket | 操作系统（需要 raw socket 权限） | `ip4:icmp` 监听 0.0.0.0 |
| ip2region 离线库 | service/nettool/data/ip2region_v4.xdb | IP → 属地 |
| golang.org/x/net/* | icmp / ipv4 | ICMP 消息解析 |

### 3.2 下游调用方

| 调用方 | 调用内容 | 说明 |
|-------|---------|------|
| TraceRouterHandler | /snow/router/trace | 接口入口 |
| GetRouterInfoHandler | /snow/router/get | 查询路由信息 |
| 前端 TraceRouter 页 | UI 展示追踪结果 | 可视化 |

## 4. 核心流程

### 4.1 路由追踪流程

1. `net.ResolveIPAddr("ip4", target)` 解析目标 IP
2. `icmp.ListenPacket("ip4:icmp", "0.0.0.0")` 监听 ICMP
3. TTL 从 1 循环到 MaxHops (30)：
   - SetTTL(ttl)
   - 构造 ICMP Echo (ID=pid&0xffff, Seq=ttl, Data=HELLO-GOPHER)
   - WriteTo → 目标地址
   - SetReadDeadline(+2s Timeout)，ReadFrom 等待响应
   - 超时则 result.Addr=`*.*.*.*`
   - 正常响应：
     - TimeExceeded → 记录中间路由，查属地，继续
     - EchoReply → 到达目标，记录并返回
4. fillAddRegionInfo：公网 IP → IP2Region → Country/Region/City/ISP

参数：
- MaxHops = 30
- Timeout = 2s

## 5. 数据模型

TraceRouterResult：

| 字段 | 类型 | 说明 |
|------|------|------|
| TTL | int | 当前跳数 |
| Network | string | peer.Network() |
| Addr | string | IP 或 `*.*.*.*` |
| Duration | time.Duration | 本跳耗时 |
| Error | error | 错误（如有） |
| Country/Region/City/ISP | string | 属地信息 |

## 6. 接口列表

| 接口 | 方法 | 路径 | 说明 |
|------|------|------|------|
| TraceRouterHandler | POST | /snow/router/trace | 执行 traceroute |
| GetRouterInfoHandler | POST | /snow/router/get | 获取路由信息 |
