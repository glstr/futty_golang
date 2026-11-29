# 需求文档 (RD) - RD004 本地图片元信息管理（建表 + 两接口）

> 适用：doc/rd/data-display/RD003-local-picture-metadata/requirement.md  
> 关联知识库：base/db-schema.md、base/http-api.md、main/architecture-modules.md、domain/data-display/material.md（素材展示）

---

## 1. 基本信息

| 字段 | 内容 |
|------|------|
| RD 编号 | **RD004** |
| 需求名称 | **本地图片元信息管理（data/picture 目录 → MySQL + 拉取/导入接口）** |
| 提出人 | sweetie |
| 负责人 | 待定 |
| 创建日期 | 2026-08-24 |
| 预计上线 | 2026-08-25（后端接口+建表，分 1 天） |
| 状态 | **待评审 / 开发前文档冻结** |

---

## 2. 背景与目标

### 2.1 需求背景

Snow World 项目在 `data/` 目录下已维护一个本地图片素材目录（物理路径：**`data/picture/`**，注意目录名为 *picture*，非 *pic*），当前已经存放了 6 张本地 JPEG 图片（`IMG_2350.jpeg` ~ `IMG_2355.jpeg`），但：

1. **无统一元信息管理**：每张图的大小、分辨率、物理路径、是否重复、拍摄/上传时间等信息**散落在文件系统**，无法以结构化方式查询/分页展示。
2. **前端无法直接消费本地目录**：现有素材接口 `/snow/get_material_list` 仍是 Mock 的 Unsplash 外链；若要在前端「照片墙 / 素材」页展示本机图片，必须先把元信息写入数据库并以 JSON 列表形式提供。
3. **缺少"批量导入"入口**：后续把更多照片丢进 `data/picture/` 后，需要一个一键接口扫描目录 → 解析属性 → 写库（幂等）。

### 2.2 业务目标

| 编号 | 目标 | 量化指标 |
|------|------|---------|
| G01 | 建立本地图片元信息的持久化表 `local_picture_metadata` | 1 张表，≥ 15 个字段，覆盖名字/大小/分辨率/地址/路径/时间戳/哈希 |
| G02 | 后端新增"拉取图片列表"接口 | GET `/snow/get_picture_list`，HTTP 200 时返回 CommonResponse + 列表 |
| G03 | 后端新增"目录图片 → DB 批量导入"接口 | POST `/snow/import_picture_metadata`，默认扫 `data/picture/`，导入耗时 < 3s / 1000 张 |
| G04 | 导入幂等 | 相同文件二次导入不重复建行（用 `file_path` 或 `md5` 唯一），返回 `新增 / 更新 / 跳过` 计数 |
| G05 | 可扩展 | 后续扩展 `category`、`tag`、`EXIF 拍摄时间`、`GPS 地址解析` 字段或 `data/picture/<子目录>` 时无需改表结构（预留扩展字段或 JSON 列） |

---

## 3. 功能需求

### 3.1 用户故事

| ID | 故事 |
|----|------|
| U01 | 作为开发者，我希望 **调用 `/snow/import_picture_metadata` 一键把 `data/picture/` 的所有图片属性导入 MySQL**，以便后续接口直接查库，不必每次都扫文件系统。 |
| U02 | 作为前端（照片墙 / 本地素材页），我希望 **调用 `/snow/get_picture_list` 按条件拿到图片元列表**，以便在卡片栅格上展示：缩略图/文件名/分辨率/大小/时间。 |
| U03 | 作为维护者，我希望 **重复导入同一张图不会产生重复行，且能知道本次新增了多少张、跳过多少**。 |

### 3.2 功能列表

| 编号 | 功能点 | 优先级 | 说明 |
|-----|-------|-------|------|
| F01 | 新建 MySQL 表 `local_picture_metadata` | P0 | §6.1 见 DDL；所有属性落库，含唯一键去重 |
| F02 | `POST /snow/import_picture_metadata` 导入目录元信息 | P0 | 默扫 `data/picture/`，递归可配；解析文件名/大小/mtime/MD5/分辨率/MIME → 批量 UPSERT |
| F03 | `GET /snow/get_picture_list` 拉取图片列表 | P0 | 支持分页 + 按文件名模糊/按扩展名过滤/按时间倒序；返回每行含 §6 全部字段 |
| F04 | 导入幂等与统计 | P1 | 唯一键冲突时 UPDATE（更新大小/mtime/md5），返回 `{total, inserted, updated, skipped, errors}` |
| F05 | 图片可访问地址构造（`access_url`） | P1 | 扫描时按 `file_path` 相对项目根拼一个可访问的相对路径或约定的 `/static/picture/xxx.jpeg`（实际 Nginx/静态目录服务在 RD 后续迭代补） |
| F06 | 地址信息字段预留（`address_info`） | P2 | 字段先建，内容可后续结合 EXIF GPS + `ip2region_v4.xdb` 能力再补（不在本 RD 范围） |

### 3.3 详细说明

#### 3.3.1 F02 导入流程
```
HTTP POST /snow/import_picture_metadata
  → 参数 scan_path(可选, 默认="data/picture"), recursive(默认=true), force_rescan(默认=false)
  → 1. 路径规范化（若为相对路径 → 相对项目根）
  → 2. filepath.Walk 扫目录
        筛选文件扩展名 ∈ {.jpg, .jpeg, .png, .gif, .webp, .bmp, .tiff}（大小写不敏感）
  → 3. 对每个文件：
        a. os.Stat → size_bytes、mtime_ms
        b. 读取前 8KB（或按 MIME sniffer）判断 mime_type
        c. 读取 MD5（按需：若 force_rescan=false 且同 file_path + size 同 → 跳过 MD5 重算）
        d. image.DecodeConfig 解析 width、height（失败则写 NULL，错误记 errors）
        e. 填 file_path（绝对/相对？见 F05 约定）、access_url、ext、filename（不含路径）
        f. 构造 Insert/Update map
  → 4. 批量写入（批量 INSERT ... ON DUPLICATE KEY UPDATE，每 100 行一批）
  → 5. 统计 inserted/updated/skipped/errors 随响应返回
  → 6. defer 关闭文件句柄，避免 fd 泄漏
```

#### 3.3.2 F03 拉取列表流程
```
HTTP GET /snow/get_picture_list?page=1&page_size=20&keyword=2350&ext=jpeg&order_by=mtime_desc
  → 参数校验（page ≥1，page_size [1,200] 默认 20）
  → SqlBuilder：
      SELECT * FROM local_picture_metadata
      WHERE 1=1
        [AND filename LIKE ? keyword]
        [AND ext = ? ext]
        [AND status = 1]
      ORDER BY <order_by>
      LIMIT ?, ?   ((page-1)*page_size, page_size)
  → 同时查 SELECT COUNT(*) 填 total 字段
  → 组装 {total, list}
```

#### 3.3.3 路径约定（避免部署后错位）
- `file_path` 存 **相对项目根** 的 Unix 路径，例：`data/picture/IMG_2350.jpeg`。理由：部署在机器迁移/盘符变动后仍可拼接。
- 同时保存 `file_path_abs`：导入时的绝对路径（只读，用于排查）。
- `access_url`：约定为 `/static/picture/<filename>`（后续需在 Gin 端加 `StaticFS("/static", "./data")` 或 Nginx 指向 `data/`；本 RD 只存字段值，不实现静态服务）。若为空可返回空串，前端自行拼接。

---

## 4. 非功能需求

| 类型 | 要求 |
|------|------|
| **性能** | 导入：100 张 ≤ 2s；1000 张 ≤ 10s（含 MD5 + DecodeConfig）。拉取：单页 500 条查询 ≤ 80ms（MySQL 本地）。 |
| **可用性** | 导入接口**不**因单张坏图 crash；坏图继续下一张并在 `errors[]` 中记录 `{file_path, err}`。若 MySQL 断开，则整体报错 500，已写行不回滚（符合幂等）。 |
| **幂等** | 对同一 `file_path`（唯一键）重复导入 → 只 `UPDATE` size/mtime/md5/width/height 等可变化字段，`created_at` 保持不变。 |
| **安全** | `scan_path` 参数禁止 `../` 越权访问项目根之外目录。若检测到越权 → error_code=400。 |
| **兼容** | 表名、字段名、接口路径、响应 CommonResponse 格式与现有项目保持一致（错误码同 errcode.go）。 |
| **并发** | 同一时刻多次触发 import → 依靠 MySQL 唯一键自动串行，不破坏数据；不额外做分布式锁。 |

---

## 5. 接口设计

### 5.0 通用说明

- **前缀**：所有接口路径以 `/snow/` 开头（与现有 `/snow/get_material_list` 一致）。
- **返回格式**：统一 `CommonResponse{error_code, error_msg, request_id}` + 业务字段（见 base/http-api.md）。
- **请求方式**：
  - 拉取列表：`GET`（简单查询参数）
  - 导入目录：`POST`（body JSON）

---

### 5.1 接口 1：拉取本地图片元信息列表

| 条目 | 内容 |
|------|------|
| 接口名称 | **GetLocalPictureList** |
| 方法 | **GET** |
| 路径 | `/snow/get_picture_list` |
| 是否需要鉴权 | 否（本地开发默认全开，和现有素材接口一致） |
| Go 建议 Handler | `handler.GetLocalPictureList`（新增 handler/local_picture.go，复用 material.go 模式） |
| Go 建议 Service 接口 | `service.LocalPictureService.List(ctx, req)` |

#### 5.1.1 请求参数（Query String）

| 参数 | 类型 | 必填 | 默认值 | 说明 |
|------|------|------|--------|------|
| page | int | 否 | 1 | 页号，≥ 1 |
| page_size | int | 否 | 20 | 每页条数，允许 [1, 200] |
| keyword | string | 否 | "" | 对 `filename` 做 `LIKE %keyword%` 模糊搜索（不区分大小写？MySQL utf8mb3 默认即可） |
| ext | string | 否 | "" | 按扩展名精确过滤：`jpeg` / `png` / `webp` / ...（不带点） |
| status | int | 否 | 1 | 状态过滤：1=可用，0=已软删除 |
| order_by | string | 否 | `"mtime_desc"` | 可选枚举：`id_asc` / `id_desc` / `mtime_asc` / `mtime_desc` / `size_asc` / `size_desc` / `created_at_desc` |

#### 5.1.2 响应字段

**顶层字段**（与 CommonResponse 并合）：

| 字段 | 类型 | 说明 |
|------|------|------|
| error_code | int | 0 成功 / 400 参数错误 / 500 内部错误 |
| error_msg | string | success / 错误原因 |
| request_id | int64 | 请求追踪 ID（ctx.Logid） |
| total | int | 符合条件的总行数（不含 limit） |
| page | int | 当前页号 |
| page_size | int | 每页条数 |
| list | object[] | **local_picture_metadata 行数组**，每条字段见下表 |

**`list[]` 单条对象字段（对应 DB 表 §6.1）**：

| 字段 | 类型 | 说明 |
|------|------|------|
| id | int64 | 主键自增 ID |
| filename | string | 文件名，例 `IMG_2350.jpeg` |
| ext | string | 扩展名（不含点），例 `jpeg` |
| mime_type | string | MIME，例 `image/jpeg` |
| size_bytes | int64 | 文件大小字节数，例 3027641 |
| width | int | 图片像素宽（解析失败 → 0） |
| height | int | 图片像素高（解析失败 → 0） |
| md5 | string | 文件 MD5 十六进制小写，32 位 |
| file_path | string | **相对项目根路径**，例 `data/picture/IMG_2350.jpeg` |
| file_path_abs | string | 导入时的绝对路径（只读） |
| access_url | string | 约定的访问地址，例 `/static/picture/IMG_2350.jpeg`（若未启用静态服务，前端可提示暂不支持直链） |
| address_info | string | **预留地址信息字段**：本 RD 不写入具体值，仅存 `""`，后续迭代结合 EXIF GPS / 地理编码填 |
| status | int | 1=可用，0=软删除 |
| mtime_ms | int64 | 文件最后修改时间（unix ms） |
| created_at | int64 | 首次入库时间（unix ms） |
| updated_at | int64 | 最后更新时间（unix ms） |
| remark | string | 备注，例 解析失败原因等 |

#### 5.1.3 请求/响应示例

**Request**：
```
GET /snow/get_picture_list?page=1&page_size=10&keyword=2350&order_by=mtime_desc
```

**Response**：
```json
{
  "error_code": 0,
  "error_msg": "success",
  "request_id": 7268049786489189999,
  "total": 1,
  "page": 1,
  "page_size": 10,
  "list": [
    {
      "id": 1,
      "filename": "IMG_2350.jpeg",
      "ext": "jpeg",
      "mime_type": "image/jpeg",
      "size_bytes": 3027641,
      "width": 4032,
      "height": 3024,
      "md5": "a1b2c3d4e5f6...32hex",
      "file_path": "data/picture/IMG_2350.jpeg",
      "file_path_abs": "/Users/sweetie/.../data/picture/IMG_2350.jpeg",
      "access_url": "/static/picture/IMG_2350.jpeg",
      "address_info": "",
      "status": 1,
      "mtime_ms": 1755984000123,
      "created_at": 1756000000000,
      "updated_at": 1756000000000,
      "remark": ""
    }
  ]
}
```

---

### 5.2 接口 2：扫描目录 → 把图片元信息导入 MySQL

| 条目 | 内容 |
|------|------|
| 接口名称 | **ImportLocalPictureMetadata** |
| 方法 | **POST** |
| 路径 | `/snow/import_picture_metadata` |
| Body 类型 | `application/json` |
| 是否鉴权 | 否 |
| Go 建议 Handler | `handler.ImportLocalPictureMetadata`（新文件 handler/local_picture.go） |
| Go 建议 Service 接口 | `service.LocalPictureService.Import(ctx, req)` → 返回统计结果 |

#### 5.2.1 请求参数（JSON Body）

| 字段 | 类型 | 必填 | 默认值 | 说明 |
|------|------|------|--------|------|
| scan_path | string | 否 | `"data/picture"` | 要扫描的目录；相对路径以**项目根**为基准。禁止包含 `..`，否则 400。 |
| recursive | bool | 否 | true | 是否递归子目录 |
| force_rescan | bool | 否 | false | true 时即使 size/mtime 未变也重新计算 MD5 + 解析分辨率（用于首次导入或怀疑元信息失真时） |
| allowed_exts | string[] | 否 | `["jpg","jpeg","png","gif","webp","bmp","tiff"]` | 允许导入的扩展名（小写、不带点、不区分大小写匹配） |
| dry_run | bool | 否 | false | true 时只扫描并校验，不写入 DB；返回本次预测会新增/更新多少行 |

#### 5.2.2 响应字段

| 字段 | 类型 | 说明 |
|------|------|------|
| error_code / error_msg / request_id | | 同 §5.1 |
| scan_path | string | 实际扫描的规范化路径（用于回显、调试） |
| total_scanned | int | 本次遍历到的候选文件总数（扩展名命中的） |
| total | int | 表中当前总行数（`SELECT COUNT(*)` 做完导入后的快照） |
| inserted | int | 本次 `INSERT` 新增加的行数 |
| updated | int | 本次 `ON DUPLICATE KEY UPDATE` 更新的行数（文件有变化，重写 size/md5 等） |
| skipped | int | 跳过量（force_rescan=false 且 size+mtime 完全未变，认为无更新价值） |
| errors | object[] | 失败列表，每项见下表 |
| elapsed_ms | int64 | 本次调用总耗时（毫秒） |
| dry_run | bool | 和请求回显一致 |

**`errors[]` 单条对象字段**：
| 字段 | 类型 | 说明 |
|------|------|------|
| file_path | string | 出错文件的路径 |
| code | int | 错误码：1=打不开文件 2=MD5 失败 3=DecodeConfig 解析不出分辨率 4=DB 写入单条失败 5=越权路径 |
| msg | string | 可读错误原因（原样返回底层 err.Error() 前 200 字节截取） |

#### 5.2.3 请求/响应示例

**Request**：
```json
POST /snow/import_picture_metadata
Content-Type: application/json
{
  "scan_path": "data/picture",
  "recursive": true,
  "force_rescan": false,
  "dry_run": false
}
```

**Response**（基于当前 6 张 `data/picture/IMG_235*.jpeg`）：
```json
{
  "error_code": 0,
  "error_msg": "success",
  "request_id": 7268049786489199999,
  "scan_path": "data/picture",
  "total_scanned": 6,
  "total": 6,
  "inserted": 6,
  "updated": 0,
  "skipped": 0,
  "errors": [],
  "elapsed_ms": 820,
  "dry_run": false
}
```

**错误示例（scan_path 越权）**：
```json
{
  "error_code": 400,
  "error_msg": "scan_path contains '..' which is not allowed: ../../../etc",
  "request_id": 7268049786489200000
}
```

---

## 6. 数据设计

### 6.1 新增表结构（DDL）

#### 表：`local_picture_metadata`（本地图片元信息表）

**设计原则**（和 §3.3.3 + db-schema.md 现有 `post_record` 风格一致）：
- **字符集**：`CHARSET=utf8mb3`（与 `post_record` 同，避免迁移时冲突）
- **引擎**：`InnoDB`
- **主键**：`id BIGINT UNSIGNED AUTO_INCREMENT`（新数据自增）
- **唯一键**：`uk_file_path(file_path)`——相对路径唯一，保证同一张物理图不重复建行。
- **辅助索引**：
  - `idx_md5(md5)`：按 MD5 查重快速；
  - `idx_filename(filename(64))`：keyword 模糊查询；
  - `idx_mtime(mtime_ms)` / `idx_created(created_at)`：列表排序走索引。
- **地址信息**：预留 `address_info VARCHAR(1024)` + 可选 `latitude/longitude DECIMAL(10,6)`，为后续 GPS/地理反解扩展；
- **软删除**：`status TINYINT DEFAULT 1`（1=正常，0=软删，前端 F03 默认只查 1）；
- **时间**：全部毫秒时间戳 `BIGINT`（与 `post_record.post_time_ms` 同风格，**不**用 `DATETIME` 避免时区歧义）。

**完整建表 SQL（直接执行版）**：

```sql
-- ============================================================
-- RD004 local_picture_metadata 建表 DDL
-- 目标 DB: snow（与 conf/snow.conf.SqlConf.DBName 一致）
-- ============================================================
CREATE TABLE IF NOT EXISTS `local_picture_metadata` (
    `id`              BIGINT UNSIGNED  NOT NULL AUTO_INCREMENT  COMMENT '主键自增 ID',
    `filename`        VARCHAR(512)     NOT NULL                 COMMENT '文件名（不含路径），例 IMG_2350.jpeg',
    `ext`             VARCHAR(32)      DEFAULT NULL             COMMENT '扩展名（小写、不带点），例 jpeg/png/webp',
    `mime_type`       VARCHAR(128)     DEFAULT NULL             COMMENT 'MIME type，例 image/jpeg',
    `size_bytes`      BIGINT UNSIGNED  DEFAULT NULL             COMMENT '文件大小（字节）',
    `width`           INT UNSIGNED     DEFAULT NULL             COMMENT '图片像素宽（解析失败为 NULL，Go 层读为 0 再转空）',
    `height`          INT UNSIGNED     DEFAULT NULL             COMMENT '图片像素高',
    `md5`             CHAR(32)         DEFAULT NULL             COMMENT '文件 MD5 十六进制小写（32 位）',
    `file_path`       VARCHAR(2048)    NOT NULL                 COMMENT '相对项目根路径（唯一键），例 data/picture/IMG_2350.jpeg',
    `file_path_abs`   VARCHAR(4096)    DEFAULT NULL             COMMENT '导入时的绝对路径（只读排障用）',
    `access_url`      VARCHAR(2048)    DEFAULT NULL             COMMENT '可访问地址，约定 /static/picture/<filename>',
    `address_info`    VARCHAR(1024)    DEFAULT NULL             COMMENT '【预留】地址信息：拍摄地 / GPS 字符串 / 地理反解地址；当前 RD 不填，存空串',
    `latitude`        DECIMAL(10,6)    DEFAULT NULL             COMMENT '【预留】拍摄地点纬度（-90 ~ 90）',
    `longitude`       DECIMAL(10,6)    DEFAULT NULL             COMMENT '【预留】拍摄地点经度（-180 ~ 180）',
    `status`          TINYINT UNSIGNED NOT NULL DEFAULT 1       COMMENT '状态：1=可用，0=软删除',
    `mtime_ms`        BIGINT UNSIGNED  DEFAULT NULL             COMMENT '文件最后修改时间（unix ms）',
    `created_at`      BIGINT UNSIGNED  NOT NULL                 COMMENT '首次入库时间（unix ms）',
    `updated_at`      BIGINT UNSIGNED  NOT NULL                 COMMENT '最后更新时间（unix ms）',
    `remark`          VARCHAR(2048)    DEFAULT NULL             COMMENT '备注：解析失败原因等',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_file_path` (`file_path`(768)),
    KEY `idx_md5`      (`md5`),
    KEY `idx_filename` (`filename`(64)),
    KEY `idx_ext`      (`ext`),
    KEY `idx_status_mtime` (`status`, `mtime_ms`),
    KEY `idx_created`  (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb3 COMMENT='RD004 本地图片素材元信息（data/picture 目录导入）';
```

> 说明：`uk_file_path(file_path(768))` 是 `utf8mb3` 下 InnoDB 767 字节前缀索引限制的常见写法（file_path 实际 2048 不影响唯一性因为 UNIQUE 前缀是左匹配）。若升级 MySQL 5.7+ `innodb_large_prefix=ON` + `ROW_FORMAT=DYNAMIC` 可改为全列唯一索引。

#### 配套 Go 结构体（建议新建 service/local_picture.go）

```go
package service

type LocalPictureInfo struct {
    ID          uint64 `json:"id"           sql_tag:"id"`
    Filename    string `json:"filename"     sql_tag:"filename"`
    Ext         string `json:"ext"          sql_tag:"ext"`
    MimeType    string `json:"mime_type"    sql_tag:"mime_type"`
    SizeBytes   uint64 `json:"size_bytes"   sql_tag:"size_bytes"`
    Width       uint   `json:"width"        sql_tag:"width"`
    Height      uint   `json:"height"       sql_tag:"height"`
    MD5         string `json:"md5"          sql_tag:"md5"`
    FilePath    string `json:"file_path"    sql_tag:"file_path"`
    FilePathAbs string `json:"file_path_abs"sql_tag:"file_path_abs"`
    AccessURL   string `json:"access_url"   sql_tag:"access_url"`
    AddressInfo string `json:"address_info" sql_tag:"address_info"`
    Latitude    *float64 `json:"latitude"  sql_tag:"latitude"`
    Longitude   *float64 `json:"longitude" sql_tag:"longitude"`
    Status      uint8  `json:"status"       sql_tag:"status"`
    MtimeMs     uint64 `json:"mtime_ms"     sql_tag:"mtime_ms"`
    CreatedAt   uint64 `json:"created_at"   sql_tag:"created_at"`
    UpdatedAt   uint64 `json:"updated_at"   sql_tag:"updated_at"`
    Remark      string `json:"remark"       sql_tag:"remark"`
}
```

#### UPSERT 写入示例 SQL（每 100 条一批）

```sql
INSERT INTO local_picture_metadata
  (filename, ext, mime_type, size_bytes, width, height, md5,
   file_path, file_path_abs, access_url, address_info, status,
   mtime_ms, created_at, updated_at, remark)
VALUES
  (?,?,?,?,?,?,?, ?,?,?,?,1, ?,?,?,?)
ON DUPLICATE KEY UPDATE
  size_bytes      = VALUES(size_bytes),
  width           = VALUES(width),
  height          = VALUES(height),
  md5             = VALUES(md5),
  file_path_abs   = VALUES(file_path_abs),
  access_url      = VALUES(access_url),
  mtime_ms        = VALUES(mtime_ms),
  updated_at      = VALUES(updated_at),
  remark          = VALUES(remark);
```

> 注意：`created_at` **不**被 UPDATE 覆盖，保持首次入库时间。

### 6.2 数据迁移方案

本 RD 为新增表，无存量表迁移；但需要在首次上线时执行一次初始化：

| 阶段 | 动作 |
|------|------|
| T0（部署后端前） | 手工或脚本执行 §6.1 DDL（建议在 `sqldb.InitMysql` 之后做 `CREATE TABLE IF NOT EXISTS` 自动执行，避免遗漏；在 `service/data/` 下新增 `InitLocalPictureTable(db *sql.DB) error`） |
| T1（部署后） | 调 `POST /snow/import_picture_metadata` 扫 `data/picture/`，把现 6 张 jpeg 入库（见 §5.2.3 预期响应 inserted=6） |
| T2（增量） | 后续往 `data/picture/` 加图 → 再调一次 import 即可（force_rescan=false 仅增量更新） |
| 回滚 | 若表结构有重大修订 → `DROP TABLE local_picture_metadata;` → 重跑新版 DDL → 重新 import（无损，因源文件在 data/picture/） |

---

## 7. 技术方案

### 7.1 整体架构（模块分层，同现有项目）

```
client (curl / 前端 Fetch)
  │
  ▼
Gin Engine :8882  ── router.go 注册：
  │   GET  /snow/get_picture_list         → handler.GetLocalPictureList
  │   POST /snow/import_picture_metadata  → handler.ImportLocalPictureMetadata
  ▼
httpserver/controller/handler/
  local_picture.go  ── 复用 material.go 模板：
    1. GetContext()
    2. Bind query / json 到 req
    3. 调 service 接口
    4. 填 CommonResponse 字段 + 聚合日志 Notice
  ▼
service/
  local_picture.go  ── LocalPictureService 接口（List / Import）
    ├─ 解析目录、MD5、image.DecodeConfig
    └─ 批量 DB 写入（下方）
  ▼
service/data/ （与 video.go / PostRepo 同）
  local_picture_repo.go  ── LocalPictureRepo 接口
        Insert(list) / List(condition, page, pageSize, order) / Count(condition)
        使用 StructToMapVal + SqlBuilder.MakeInsertSql/MakeQuerySql
  ▼
global.GCliResource.SqlDB  →  github.com/go-sql-driver/mysql  →  MySQL 127.0.0.1:3306 db=snow
```

### 7.2 核心模块 & 文件清单（新增/改动）

| 类型 | 路径 | 说明 | 新增/改动 |
|------|------|------|-----------|
| Handler（新） | `httpserver/controller/handler/local_picture.go` | 两个接口的 Handler；参考 material.go 的 GetMaterialList；统一 Get/Put Context 对象池 | ✨ 新增 |
| Router（改） | `httpserver/router.go` | 在 `GetMaterialList` 同组后新增 2 条路由 | 🔧 修改 |
| Service（新） | `service/local_picture.go` | `type LocalPictureService interface{ List, Import }` + Default 实现 + sync.Once 单例 | ✨ 新增 |
| Model（新） | （内嵌） | §6.1 Go struct `LocalPictureInfo`；`ImportReq` / `ImportResp` / `ListReq` / `ListResp` 定义 | ✨ 新增（放 local_picture.go 顶部） |
| Repo（新） | `service/data/local_picture_repo.go` | 对 `local_picture_metadata` 的 CRUD（List/Insert/Upsert/Count），复用 PostRepo 的自研 SqlBuilder + StructToMap* 工具 | ✨ 新增 |
| Init（改） | `service/data/video.go` 或 `InitSchema.go` | 新增 `InitLocalPictureTable(db)` → 执行 §6.1 `CREATE TABLE IF NOT EXISTS`（项目没有迁移工具，以「启动时建表」兜底） | 🔧 修改 |
| 依赖 | 标准库 | `path/filepath`、`crypto/md5`、`image`（_ 注册 jpeg/png/gif/webp 编解码器；`image.DecodeConfig`） | 无文件改动，但要在 local_picture.go 加匿名 import：`_ "image/jpeg" / _ "image/png" / _ "image/gif" / golang.org/x/image/webp`（若需 webp 解析） | ✨ 新增 import |
| 静态服务（可延后） | `httpserver/server.go` | 可选：`r.Static("/static", "./data")` 让 `access_url` 可直接访问（放后续迭代，不在本 RD 强制） | 🔧 可选 |

### 7.3 依赖与风险

| 类别 | 依赖 / 风险点 | 影响 | 对策 |
|------|-------------|------|------|
| **依赖** | MySQL 必须已经创建 `snow` DB + `snow` 用户，否则 service/data/Init* 阶段直接 `global.GCliResource.Init` 就会 panic | 建表 | 用 local-deployer §6.1 Docker MySQL 脚本先建库；或 §6.2 T0 手工执行 |
| **依赖** | Go 标准 `image` 包默认只有 jpeg/png/gif 解码器；webp/bmp/tiff 解析失败 → 宽度写 0 + remark 记原因 | F02 errors 非致命 | import 时记录 errors 但继续下一张；如需 webp → 加 `golang.org/x/image/webp`、bmp→`golang.org/x/image/bmp`、tiff→`image/tiff` 匿名 import（在 §7.2 已列出） |
| **风险** | 自研 SqlBuilder WHERE 缺 `=`（见 db-schema.md §4.2 ⚠️ 已知风险） | `List` 查询的 WHERE 条件可能全失效 → 查全表 | 临时绕过：在 List 的 WHERE 手工拼 `" AND filename LIKE CONCAT('%', ?, '%') "` 或 先修复 `SqlBuilder.MakeQuerySql` 一行（推荐后者：`key + " = ?"`，在 `service/data/` 对应文件中修复） |
| **风险** | 目录中一张大图 MD5 + DecodeConfig 可能耗 CPU | 导入总耗时略长 | 批量：N 行一批（默认 100），`dry_run` 先行预扫；部署在本机 SSD 一般无压力 |
| **风险** | `scan_path` 越权扫描 `/etc/passwd`，或误删导致扫描系统目录 | 安全 | 在 service 入口第一步校验：Clean 后若不是项目根子串或含 `..` → ErrParamInvalid（400） |
| **风险** | 导入中途 MySQL 挂 → 写入一半，下一次会不会重复？ | 一致性 | 依靠 `uk_file_path` 唯一键 + `ON DUPLICATE KEY UPDATE`：重跑即自动把未更新的行补上，**幂等**（§3.3.1 / §4 幂等已明确） |

---

## 8. 测试方案

| 编号 | 测试项 | 用例内容 | 期望结果 |
|------|-------|---------|---------|
| T01 | **建表** | 执行 §6.1 DDL；`DESC local_picture_metadata;` + `SHOW INDEX` | 字段与索引与 §6.1 一致，charset=utf8mb3 |
| T02 | **Import 首次** | `POST /snow/import_picture_metadata` body `{scan_path:"data/picture"}` | `total_scanned=6 inserted=6 updated=0 errors=[]` |
| T03 | **Import 幂等** | 立即再跑一次相同请求（force_rescan=false） | `inserted=0, updated=0, skipped=6`（同 size+mtime） |
| T04 | **Import force_rescan** | force_rescan=true 再跑 | `updated=6`（强制重算 MD5，触发 ON UPDATE） |
| T05 | **List 默认** | `GET /snow/get_picture_list?page=1&page_size=10` | `total=6, list 长度=6`，首条字段完整 |
| T06 | **List keyword** | `keyword=2350` | total=1；filename 命中 IMG_2350 |
| T07 | **List ext + order_by** | `ext=jpeg&order_by=size_desc` | 按 size_bytes 从大到小排序 |
| T08 | **参数非法** | `page=-1` / `page_size=1000` / `scan_path="../"` | error_code=400，且错误信息明确 |
| T09 | **坏图兼容** | 在 data/picture 下放一个非图片伪装 `.jpeg` → 导入 | errors[] 出现 1 条 code=3；其它正常图片仍 inserted |
| T10 | **Dry Run** | `{dry_run:true}` | 不写库（查库 SELECT COUNT 与导入前一致）；只返回统计预测数据 |

---

## 9. 上线计划

### 9.1 发布步骤（配合 local-deployer 启动流程）

| 步 | 动作 | 执行人 | 验收 |
|----|------|-------|------|
| 1 | 代码合并（§7.2 6 个新增/修改文件），`go build -o bin/snow main.go` 无编译错误 | 后端 | BUILD OK |
| 2 | 确保 MySQL 已启动、`snow` DB 已存在 | 后端 | `mysql -h127.0.0.1 -usnow -p301025 snow -e "SELECT 1"` OK |
| 3 | 重启 snow（`bin/snow httpserver`）。若 §7.2 做了 `InitLocalPictureTable`，此时表应自动创建 | 后端 | `SHOW TABLES LIKE 'local_picture_metadata'` 能查到 |
| 4 | 首次 `POST /snow/import_picture_metadata` 扫描 `data/picture/`（见 T02） | 后端 / 测试 | inserted=6 |
| 5 | 用前端 curl 或浏览器直接调 `GET /snow/get_picture_list` 验证返回（见 T05） | 测试 | total=6 |
| 6 | （可选）在 server.go 注册 `/static` → 图片可直接预览，前端接入照片墙页 | 前端 | 浏览器打开 access_url 显示图片 |

### 9.2 回滚方案

| 场景 | 回滚动作 |
|------|---------|
| 接口上线后发现严重 bug | 回滚代码到上一个 commit → 重建 bin/snow → 重启（表保留不删，数据不丢） |
| 表结构设计错误，且已有导入数据 | ① `RENAME TABLE local_picture_metadata TO local_picture_metadata_backup_20260824;` ② 执行新 DDL 重建表 ③ 重跑 import |
| 错误导入了错误目录（污染数据） | `DELETE FROM local_picture_metadata WHERE file_path LIKE 'data/其它目录%'` 或若已软删用 `UPDATE ... SET status=0` |

---

## 10. 附件与关联文档

### 10.1 知识库映射（开发完成后需同步，按 knowledge-aware 规范）

| 文件 | 需同步的章节 |
|------|-------------|
| [doc/knowledge/base/db-schema.md](../../knowledge/base/db-schema.md) | §3 表结构清单，新增 §3.2 local_picture_metadata |
| [doc/knowledge/base/http-api.md](../../knowledge/base/http-api.md) | §2.3 媒体/素材服务或新增 §2.7 本地图片服务，新增 2 条接口 |
| [doc/knowledge/main/architecture-modules.md](../../knowledge/main/architecture-modules.md) | §3.2 领域划分表新增「本地图片素材」一行；§6 后端接口路由表补两条路由 |
| [doc/knowledge/domain/data-display/overview.md](../../knowledge/domain/data-display/overview.md) | 若前端照片墙页接入此接口 → §2.1 上游输入 + §4 核心流程补充 |

### 10.2 关联文档链接

- [RD 索引 rd-index.md](../../rd-index.md)
- [RD001 素材展示参考（接口风格参照）](../../data-display/RD001-material-display/requirement.md)
- [base/db-schema.md 已有 post_record DDL 参考](../../knowledge/base/db-schema.md)
- [local-deployer skill（MySQL Docker 启动命令）](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/.agent/skills/local-deployer/SKILL.md)
