# RD004 本地图片元信息管理 - 索引 (rd-RD003-local-picture-metadata-index)

> 上级索引：[rd/rd-index.md](../../rd-index.md)  
> 对应需求技术文档：[requirement.md](./requirement.md)

---

## 1. 基本信息

| 字段 | 内容 |
|------|------|
| **RD 编号** | RD004 |
| **需求名称** | 本地图片元信息管理（建表 + 拉取列表接口 + 目录导入接口） |
| **创建日期** | 2026-08-24 |
| **状态** | 待评审 / 开发前冻结 |

## 2. 本 RD 文件清单

| 文件 | 作用 |
|------|------|
| [requirement.md](./requirement.md) | **主技术文档**：背景/目标 + 功能 + 非功能 + 接口 + DDL + 技术方案 + 测试/上线（所有细节都在里面） |
| **rd-RD003-local-picture-metadata-index.md**（本文） | 本 RD 的入口索引（与 RD001~RD003 命名规范一致） |

## 3. 核心交付物（3 件）

### 3.1 MySQL 表：`local_picture_metadata`

位置：[requirement.md §6.1](./requirement.md#61-新增表结构ddl)

- 字段数：20 列（filename, ext, mime_type, size_bytes, width, height, md5, file_path, file_path_abs, access_url, address_info, latitude, longitude, status, mtime_ms, created_at, updated_at, remark + id 主键）
- 主键：`id BIGINT UNSIGNED AUTO_INCREMENT`
- 唯一键：`uk_file_path(file_path(768))` — 物理路径唯一，保证导入幂等
- 辅助索引：`idx_md5` / `idx_filename(64)` / `idx_ext` / `idx_status_mtime` / `idx_created`
- 字符集/引擎：`ENGINE=InnoDB DEFAULT CHARSET=utf8mb3`
- 完整可执行建表 SQL：在 requirement.md §6.1 的 ` ```sql ``` 代码块中，直接贴到 MySQL CLI 执行。

### 3.2 接口 1：拉取图片列表 `GET /snow/get_picture_list`

位置：[requirement.md §5.1](./requirement.md#51-接口-1拉取本地图片元信息列表)

| 项 | 内容 |
|----|------|
| 方法 / 路径 | `GET /snow/get_picture_list`（与现有 `/snow/get_material_list` 平级） |
| 请求参数（7 项） | `page / page_size / keyword / ext / status / order_by` |
| 响应字段（3 层） | ① CommonResponse + ② total/page/page_size + ③ list[]（每一条 19 字段，见 §5.1.2 表） |
| 示例 Request/Response JSON | §5.1.3 完整可复制的 JSON |

### 3.3 接口 2：目录 → DB 批量导入 `POST /snow/import_picture_metadata`

位置：[requirement.md §5.2](./requirement.md#52-接口-2扫描目录--把图片元信息导入-mysql)

| 项 | 内容 |
|----|------|
| 方法 / 路径 | `POST /snow/import_picture_metadata` Body=application/json |
| 请求参数（5 项） | `scan_path(默认 data/picture) / recursive / force_rescan / allowed_exts / dry_run` |
| 响应字段（10+） | CommonResponse + `scan_path/total_scanned/total/inserted/updated/skipped/errors[]/elapsed_ms/dry_run`；`errors[]` 每条含 `{file_path, code, msg}` |
| 幂等策略 | `INSERT ... ON DUPLICATE KEY UPDATE`（按 uk_file_path 唯一键），created_at 保持不变，只更新可变列。 |
| 示例 Request/Response | §5.2.3 针对当前已存在的 `data/picture/IMG_2350~2355` 给出 inserted=6 的真实响应示例，以及 越权路径 400 错误示例 |

## 4. 模块划分 & 对应代码文件（开发时按此清单落位）

位置：[requirement.md §7.2](./requirement.md#72-核心模块--文件清单新增改动)

共 **6 处代码改动 / 新增**：

| # | 文件 | 动作 | 说明 |
|---|------|------|------|
| 1 | `httpserver/controller/handler/local_picture.go` | ✨ **新增** | 两个接口的 Handler（参考 material.go 模式 + Context 对象池） |
| 2 | `httpserver/router.go` | 🔧 修改 | 新增 GET/POST 两条路由（注册位置在 get_material_list 之后） |
| 3 | `service/local_picture.go` | ✨ **新增** | LocalPictureService 接口：`List()` / `Import()` + Default 实现 + sync.Once 单例 |
| 4 | （第 3 个文件内定义） | —— | Go struct：`LocalPictureInfo` / `ImportReq` / `ImportResp` / `ListReq` / `ListResp` |
| 5 | `service/data/local_picture_repo.go` | ✨ **新增** | LocalPictureRepo：DB CRUD（复用 SqlBuilder + StructToMap*） + 可选 `InitLocalPictureTable(db)` 自动执行 CREATE TABLE IF NOT EXISTS |
| 6 | （可选）`httpserver/server.go` | 🔧 修改 | 可选注册静态目录 `r.Static("/static", "./data")` 让 access_url 可直接访问（后续迭代） |

额外依赖：若需要支持 webp/bmp/tiff 解析，在 service/local_picture.go 顶部匿名 import：
```go
import (
    _ "image/jpeg"
    _ "image/png"
    _ "image/gif"
    _ "golang.org/x/image/bmp"
    _ "golang.org/x/image/webp"
    _ "image/tiff"
)
```

## 5. 测试要点（8 条必须过）

详见 [requirement.md §8 测试方案](./requirement.md#8-测试方案)：

- T01 建表 / T02 首次插入 6 张 / T03 幂等（二次 skipped=6）/ T04 force_rescan 更新 / T05~T07 List 分页 + 条件 + 排序 / T08 参数非法 400 / T09 坏图不影响整体 / T10 dry_run 不写库

## 6. 上线后需同步的知识库文件（4 份）

按 knowledge-aware 流程，**开发完成后**才更新：

1. [doc/knowledge/base/db-schema.md](../../knowledge/base/db-schema.md) → §3.2 新增 `local_picture_metadata` 表结构
2. [doc/knowledge/base/http-api.md](../../knowledge/base/http-api.md) → 新增 §2.7 本地图片服务，写 2 条接口
3. [doc/knowledge/main/architecture-modules.md](../../knowledge/main/architecture-modules.md) → 接口路由表补 2 行
4. [doc/knowledge/domain/data-display/overview.md](../../knowledge/domain/data-display/overview.md)（或新建 domain/picture 子领域）→ 若前端照片墙页接入此接口，需要补流程与数据模型

## 7. 注意事项 / 已知风险速记

| # | 事项 |
|---|------|
| 1 | `data/picture/` 是**实际目录名**（不是 data/pic）；技术文档中所有 scan_path 默认值都已规范为 `data/picture`，代码实现时**请不要再写成 pic**（见 requirement.md §3.3.3 路径约定）。 |
| 2 | `file_path` 存**相对项目根路径**（`data/picture/IMG_2350.jpeg`）；绝对路径只在 `file_path_abs` 存，便于迁移 |
| 3 | MySQL utf8mb3 下 file_path 前缀索引是 768 字节（utf8mb3 = 1 字符 3 字节 → 768/3=256 字符）；不会影响唯一性校验但影响范围查询，建议升级 ROW_FORMAT=DYNAMIC 再用全列索引 |
| 4 | 自研 SqlBuilder 的 WHERE 子句缺 `=`（db-schema.md §4.2 红色⚠️ 警告）— 开发 GetLocalPictureList 的条件查询前，先把 `service/data/` 的 `MakeQuerySql` 一行改成 `key + " = ?"`，否则查不到数据。 |
| 5 | `scan_path` 越权检测必须做：`"../"` 检测 + Clean 后路径必须是项目根子目录；错误码固定 400（ErrParamInvalid） |
| 6 | `address_info / latitude / longitude` 是预留字段，本 RD 不写入具体值（仅保证数据库结构存在）；GPS 解析在 RD005 或后续迭代结合 EXIF + ip2region 做。 |
| 7 | 图片类型 `image.DecodeConfig` 解码失败不是致命错误：`errors[]` 追加一行（code=3），**继续下一张图**，最后返回总体成功。 |

---

## 8. 快速跳转（锚点）

- 完整 DDL SQL → [requirement.md §6.1](./requirement.md#61-新增表结构ddl)
- 接口 1 请求参数 → [§5.1.1](./requirement.md#511-请求参数query-string)
- 接口 1 list[] 字段 → [§5.1.2](./requirement.md#512-响应字段)
- 接口 2 请求 / 响应参数 → [§5.2.1](./requirement.md#521-请求参数json-body) / [§5.2.2](./requirement.md#522-响应字段)
- 风险与对策 → [§7.3](./requirement.md#73-依赖与风险)
- 上线 6 步走 → [§9.1](./requirement.md#91-发布步骤配合-local-deployer-启动流程)

| 测试 Case | 场景 / 步骤 / 预期 / 完成情况 | [test-cases.md](./test-cases.md) |
| 进度 | 任务拆分 + 完成状态 | [progress.md](./progress.md) |
| 技术设计 | 架构 / 方案 / 拆解 / 接口 | [tech-design.md](./tech-design.md) |

> 2026-11-14 已按四件套硬约束核对/补齐链接（requirement / tech-design / progress / test-cases）。
