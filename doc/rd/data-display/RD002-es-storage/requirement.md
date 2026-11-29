# RD002 ES 存储页面需求

## 1. 基本信息

| 字段 | 内容 |
|------|------|
| RD 编号 | RD002 |
| 需求名称 | ES 存储页面与 Golang ES Client |
| 提出人 | - |
| 负责人 | - |
| 创建日期 | 2025-01 |
| 状态 | 已上线 |

## 2. 背景与目标

### 2.1 需求背景

需要在项目内直接访问 Kibana 管理 Elasticsearch，并在 Golang 侧提供标准 ES Client 封装（写入/读取/搜索）。

### 2.2 业务目标

- 工具栏新增「ES 存储」入口
- 页面内嵌 Kibana (http://localhost:5601/app) 支持页面内跳转
- Golang ESClient 支持 WriteDoc/GetDoc/Search 三接口

## 3. 功能需求

| 编号 | 功能点 | 优先级 | 说明 |
|-----|-------|-------|------|
| F01 | Kibana 嵌入页面 | P0 | iframe 全屏嵌入，支持内部跳转 |
| F02 | 导航入口 | P0 | 工具栏「ES 存储」指向 /tools/es-storage |
| F03 | ES Client - 写入 | P0 | WriteDoc(index, doc) error |
| F04 | ES Client - 读取 | P0 | GetDoc(index, id, doc) error |
| F05 | ES Client - 搜索 | P0 | Search(index, query, res) error |

## 4. 技术方案

### 前端

- ESStorage.tsx - iframe 容器，src 读取 VITE_KIBANA_BASE_URL + /app
- ESStorage.css - 全屏容器样式
- Navbar.tsx - 新增下拉菜单项
- App.tsx - 新增 /tools/es-storage 路由

### 后端

- rpc/es/client.go - ESClient 接口与实现
- rpc/es/rpc.go - Init 初始化封装
- elastic/go-elasticsearch/v8 驱动


## 验收（历史补齐）

| AC | 验收项 | 预期 |
|----|--------|------|
| AC-LEGACY | 需求文档可被门禁读取 | 含功能编号与本验收节 |
