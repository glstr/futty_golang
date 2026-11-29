# es 子领域概览

## 1. 子领域名称

Elasticsearch 存储 (ES Storage)

## 2. 功能说明

提供对 Elasticsearch 的文档写入、按 ID 读取、DSL 搜索能力，以及前端 Kibana 可视化页面嵌入。

- 写入文档 (WriteDoc)：向指定索引新增 JSON 文档
- 读取文档 (GetDoc)：按索引+ID 获取单条文档
- 搜索文档 (Search)：传入 DSL query 返回搜索结果
- Kibana 嵌入：前端 /tools/es-storage 页面 iframe 集成 http://localhost:5601/app

## 3. 外部边界

### 3.1 上游依赖

| 依赖项 | 提供方 | 说明 |
|-------|-------|------|
| Elasticsearch Server | 外部部署，默认端口 9200 | go-elasticsearch/v8 客户端连接 |
| Kibana | 外部部署，默认端口 5601 | 前端 iframe 嵌入 |

### 3.2 下游调用方

| 调用方 | 调用内容 | 说明 |
|-------|---------|------|
| 业务 Service 层 | 调用 WriteDoc/GetDoc/Search | 各领域可复用 |
| 前端 ESStorage 页面 | 通过 iframe 访问 Kibana | 管理/可视化 |

## 4. 核心流程

### 4.1 文档写入

1. 调用 ESClient.WriteDoc(index, doc)
2. doc 序列化为 JSON
3. elasticsearch.Index API 发送到对应 index
4. 返回写入结果或错误

### 4.2 文档读取

1. 调用 ESClient.GetDoc(index, id, &doc)
2. elasticsearch.Get API 拉取
3. 解析 source 反序列化到 doc

### 4.3 文档搜索

1. 调用 ESClient.Search(index, query, &res)
2. query 序列化为 DSL JSON
3. elasticsearch.Search API 执行
4. 解析 hits 反序列化到 res

### 4.4 Kibana 页面访问

1. 用户点击导航工具菜单「ES 存储」
2. 跳转 /tools/es-storage
3. ESStorage.tsx 加载 iframe src=http://localhost:5601/app

## 5. 数据模型

- index: string 索引名
- id: string 文档 ID
- doc: interface{} 任意可序列化结构
- query: interface{} ES DSL 查询结构（通常为 map[string]interface{}）

## 6. 接口列表

| 方法名 | 说明 |
|--------|------|
| WriteDoc(index, doc) error | 写入单条文档 |
| GetDoc(index, id, doc) error | 按 ID 读取文档 |
| Search(index, query, res) error | DSL 搜索 |
