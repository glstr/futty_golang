---
name: "mysql-schema-applier"
description: "在 snow_mysql Docker 容器或本机 MySQL 内建表，双轨验证(SQL dump直导 + Go脚本InitSchema)并校验全部列/索引。Invoke when user asks to create tables, import schema, initialize MySQL DB, apply DDL, or sync table structure to snow database."
---

# MySQL Schema Applier（容器内建表助手）

## 1. 作用与触发时机

在 MySQL 数据库中执行「建表 / 增量扩表 / 同步表结构」操作，针对本项目的统一约定：
- **用户 snow / 库 snow / 密码 301025**（`back_end/conf/snow.conf` 内配置，DB必须保持一致）
- **DDL 永远使用 CREATE TABLE IF NOT EXISTS**（幂等，可反复执行，绝不 DROP / DROP COLUMN / 缩短字段）
- **双轨校验**：①先导入静态 SQL（快） ②再跑 Go InitSchema（与后端启动链路同源，证明后端启动也OK）
- **字符集强制 utf8mb3**（utf8mb4 emoji 会在 SeaweedFS 路径或飞书同步链路引入编码问题，全项目统一用 utf8mb3）
- **时间戳强制 BIGINT UNSIGNED unix ms**（禁止 DATETIME / TIMESTAMP，统一时区 + 兼容 td/gorm 的 json_tag 扫描）
- **软删除双字段**：`status TINYINT UNSIGNED DEFAULT 1 (1=正常/0=删除)` + `deleted_at BIGINT UNSIGNED DEFAULT 0 (0=未删/unix ms)`

| 场景 | 是否必须 Invoke |
|------|----------------|
| 用户说「建表 / 导入表 / 初始化数据库 / 同步 schema / 应用 DDL」 | ✅ 是 |
| 新增 DB Repo（back_end/repo/<领域>/*.go）后需要写入真实 DB | ✅ 是（每次 Repo 层改动必跑） |
| 后端启动 panic「Table doesn't exist / Unknown column」 | ✅ 是（优先排查 schema 同步） |
| 单纯查询表/走接口测试 | ❌ 否（local-deployer 或手动 curl 即可） |
| 知识库文档同步（不连真实 DB） | ❌ 否（走 knowledge-aware） |

---

## 2. 前置检查（执行前必须做的 4 项，顺序不能乱）

- [ ] **① 端口 & 容器检查**：`lsof -iTCP:3306 -sTCP:LISTEN -nP` 必须是 LISTEN 状态；`docker ps | grep -i mysql` 找出容器名（本项目固定：`snow_mysql`）。若本机无 docker、走 brew/系统 MySQL → 跳过容器检查，直接用 `mysql -h 127.0.0.1 -u snow -p301025 snow` 判定可达。
- [ ] **② 库 & 用户存在性检查**：
  ```bash
  # 容器场景（默认走这个）
  docker exec snow_mysql mysql -uroot -p301025 -e \
    "SELECT VERSION(); SHOW DATABASES; SELECT user,host FROM mysql.user;"
  # 本机 MySQL 场景
  mysql -h 127.0.0.1 -u root -p301025 -e "SHOW DATABASES; USE snow;"
  ```
  必须出现 `Database=snow` + `User=snow` 两行；缺 → 先 §4 第1、2条处理。
- [ ] **③ 静态 SQL dump 文件存在性**：`ls -la scripts/sql/snow_schema.sql` 必须存在；若不存在或已过期 → **先 `./scripts/init_mysql_schema.sh --dump` 重新 dump（从各 Repo 的 `create*TableDDL` 常量实时生成，保证 SQL 与代码同源）**。
- [ ] **④ Go 一键脚本编译通过**：`bash -n scripts/init_mysql_schema.sh` 通过 + `scripts/init_mysql_schema.sh --dry` 不报错，保证 InitSchema 链路可用。

---

## 3. 执行流程（按顺序编号步骤，细化到操作级）

> 🔴 **红线**：每一轮建表，「3.1 容器直导SQL」和「3.2 Go InitSchema」**两步都必须跑**，不可只跑其中一个。
> 原因：静态 SQL 保证写入表结构与代码常量 100% 一致；InitSchema 保证后端启动时的「同一个 createTable 逻辑 + 同一个配置文件 + 同一个 DB 句柄」链路不报错。

### 3.0 只建指定表（按需过滤，推荐）
全量建表会跑所有已实现 InitSchema 的 Service。如果只想建某一张/几张表：
```bash
# 脚本支持的别名映射
--only baby            → 仅建 baby_profile（RD005 F01）
--only picture         → 仅建 local_picture_metadata（RD004）
--only baby,picture    → 逗号分隔，两张都建
# SQL dump 模式同样支持 --only
./scripts/init_mysql_schema.sh --dump --only baby
```

### 3.1 第一轨：容器/本机直导静态 SQL（最快）
```bash
# 场景 A：优先走 docker exec（本项目默认已启用 snow_mysql 容器）
docker exec -i snow_mysql mysql -usnow -p301025 snow < scripts/sql/snow_schema.sql

# 场景 B：本机 MySQL（未装 docker / 直接连远程 RDS 等）
mysql -h <db_host> -P <db_port> -u snow -p301025 snow < scripts/sql/snow_schema.sql
```
> ⚠️ 注意：若指定 `--only baby`，先 `./scripts/init_mysql_schema.sh --dump --only baby` 生成**只含 baby_profile** 的 DDL 文件，再用对应文件导。

### 3.2 第二轨：Go 一键脚本 InitSchema（与后端同源验证）
```bash
./scripts/init_mysql_schema.sh            # 全量 InitSchema（所有 Service）
./scripts/init_mysql_schema.sh --only baby   # 仅跑 BabyService.InitSchema()
```
必须看到输出末尾：`🎉 All done. N schemas initialized successfully.`（N≥1）

### 3.3 建表结果校验（**必须执行**，5 条全过才算完成）

| # | 校验命令 | 预期（示例：baby_profile） |
|---|---------|--------------------------|
| 1 | `docker exec snow_mysql mysql -uroot -p301025 -e "USE snow; SHOW TABLES;"` | 输出中出现 `baby_profile` / `local_picture_metadata` |
| 2 | `DESC baby_profile;` 列数核对 | 17列（id,owner_user_id,name,nickname,gender,birth_date,birth_time,avatar_media_id,**zodiac_sign,constellation**,birth_weight_g,birth_height_cm,birth_place,status,created_at,updated_at,deleted_at），字段**一个都不能少也不能多**，顺序与 TD §5.1 表1 完全一致 |
| 3 | `SHOW CREATE TABLE baby_profile\G` 索引核对 | ① PRIMARY KEY(id) ✅ ② **UNIQUE KEY uk_owner_name_birth(owner_user_id,name,birth_date,deleted_at)** ✅（唯一键是 F01 AC 唯一约束的物理保证）③ KEY idx_owner(owner_user_id,status,created_at DESC) ✅ |
| 4 | 字符集 / ENGINE / 表注释 | `ENGINE=InnoDB DEFAULT CHARSET=utf8mb3 COMMENT='RD005 F01 宝宝档案 CRUD'` ✅ 注释里必须带 RD 编号 + F 编号，便于溯源 |
| 5 | 幂等性 | 把 3.1、3.2 再跑一遍，不能报错，不能清掉已有的 AUTO_INCREMENT（例：local_picture_metadata 的 AUTO_INCREMENT=9292 必须保留，不能归零） |

### 3.4 交付输出
成功后必须给用户以下 5 条信息：
1. 本次建的表名列表（对应哪些 RD 编号 / F 编号）
2. 每张表的列数核对结果
3. 索引核对结果（尤其是 UNIQUE KEY，是业务唯一约束的基础）
4. 幂等性二次跑的结果（证明不会破坏已有数据）
5. 后续可操作指引（例：现在可以 curl 测 F01 三个API / 启动后端 等）

---

## 4. 常见失败 → 处理映射

| 现象 / 错误信息 | 可能原因 | 处理方式（按优先级） |
|----------------|---------|-------------------|
| `lsof 3306` 无输出 / 端口未监听 | MySQL 进程未启动（docker 起了但容器 exited，或 brew mysql 停了） | ① docker：`docker start snow_mysql` ② brew：`brew services start mysql` ③ 没有就 §5.1 起一个新的 snow_mysql 容器 |
| `docker: No such container: snow_mysql` 但 3306 有监听 | 容器名不是 snow_mysql（之前手工 run 取了别的名如 mysql_local） | `docker ps | grep 3306` 拿真实 CONTAINER NAME 替换；建议重命名：`docker rename <old> snow_mysql` 统一项目约定 |
| `ERROR 1049 (42000): Unknown database 'snow'` | 库没建 | `docker exec snow_mysql mysql -uroot -p301025 -e "CREATE DATABASE IF NOT EXISTS snow DEFAULT CHARSET=utf8mb3;"` |
| `ERROR 1045 (28000): Access denied for user 'snow'` | snow 用户不存在 / 密码不是 301025 | ① `CREATE USER IF NOT EXISTS 'snow'@'%' IDENTIFIED BY '301025';` ② `GRANT ALL PRIVILEGES ON snow.* TO 'snow'@'%';` ③ `FLUSH PRIVILEGES;` |
| `ERROR 1044: Access denied; ALTER/CREATE TABLE` | snow 用户权限不足 | 同上 GRANT 或走 root 执行 DDL（`-uroot -p301025`） |
| `ERROR 1067: Invalid default value for 'xxx'` | 5.7/8.0 sql_mode（NO_ZERO_DATE）冲突 | 把默认 datetime 全改成 BIGINT UNSIGNED + unix ms（遵循 §1 红线，**不允许退回 DATETIME**） |
| `ERROR 1071: Specified key was too long; max key length is 767 bytes` | 没开 innodb_large_prefix 或唯一键列过长 | ① 用 `utf8mb3`（最大每字符 3 字节 → UNIQUE(64×3 + DATE×3 + BIGINT×2) = 210 字节 够）② 若字段更大用 prefix，例：`UNIQUE (file_path(768))`（RD004 local_picture_metadata 已这样做） |
| `ERROR 1062: Duplicate entry 'xxx'` | CREATE TABLE 之前就有脏数据违反 UNIQUE KEY（极少，走 IF NOT EXISTS 一般不触发） | 先 `SELECT COUNT(*) FROM 表;` 看是否已有老数据；是新增 UNIQUE 键 → 先去重再 `ALTER TABLE ADD UNIQUE KEY`（本 Skill 只做 CREATE TABLE IF NOT EXISTS，ALTER 走 DB DBA 规范手动执行后再回填到 Repo） |
| Go 脚本 `InitSchema() failed` 但 SQL 导成功 | 大概率是 DB 句柄连不上 / 配置 host 不对（snow.conf 写了 `localhost` 但 Docker 容器 IP 不可达） | 检查 `back_end/conf/snow.conf` 的 SqlConf.Host 必须是 `127.0.0.1`（本机 Docker 端口映射）或容器宿主机真实 IP；`./scripts/init_mysql_schema.sh -v --dry` 看配置加载结果 |
| `zsh: command not found: mysql`（但 docker 有） | 本机没装 mysql 客户端，正常 | 全部用 `docker exec -i snow_mysql mysql ...` 即可，不需要本机 mysql 命令 |
| `Column count doesn't match value count`（极少） | 手改了 SQL dump 文件导致列错位 | 不要手工改 SQL；**重新 `./scripts/init_mysql_schema.sh --dump` 从 Repo 常量重新生成**（唯一真源是代码里的 `create*TableDDL` 常量，静态 SQL 只是镜像） |

---

## 5. 备用：首次搭环境的容器 & DB 初始化（仅容器不存在时）

> 本节仅用在「完全新机器，连 snow_mysql 容器都没有」时；现有环境（snow_mysql 已存在且 3306 在监听）**跳过本节**，走 §3 主流程。

```bash
# 起 MySQL 8.0 容器（端口 3306、snow库、snow用户、root/snow 密码都是301025、强制 utf8mb3）
docker run --name snow_mysql -d \
  --restart unless-stopped \
  -p 3306:3306 \
  -e MYSQL_ROOT_PASSWORD=301025 \
  -e MYSQL_DATABASE=snow \
  -e MYSQL_USER=snow \
  -e MYSQL_PASSWORD=301025 \
  mysql:8.0 --character-set-server=utf8mb3 --collation-server=utf8mb3_general_ci

# 等 MySQL 完全 ready（重试最多 30s）
for i in $(seq 1 30); do
  if docker exec snow_mysql mysql -uroot -p301025 -e "SELECT 1;" >/dev/null 2>&1; then
    echo "snow_mysql ready ✅"; break
  fi
  sleep 1
done
```

---

## 6. 对应代码 / 文档位置（链接）

### 6.1 真实源（修改 DDL 必须改这里，静态 SQL 会被 --dump 覆盖）
- BabyProfile DDL 常量：[baby_profile_repo.go](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/back_end/projects/baby-journal/repo/identity/baby_profile_repo.go)
- LocalPicture DDL 常量：[local_picture_repo.go](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/back_end/projects/common/repo/media/local_picture_repo.go)
- DDL 导出函数（--dump-sql 用）：[initschema/app.go](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/back_end/application/initschema/app.go)
- Service InitSchema()（第二轨跑的链路）：[baby.go](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/back_end/projects/baby-journal/service/identity/baby.go) / [local_picture.go](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/back_end/projects/common/service/media/local_picture.go)

### 6.2 一键脚本（本 Skill 直接调用）
- 外壳脚本（含 build / --dump / --dry 封装）：[init_mysql_schema.sh](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/scripts/init_mysql_schema.sh)
- CLI：`snow init-mysql-schema`（[actions/initschema.go](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/back_end/actions/initschema.go) → [application/initschema](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/back_end/application/initschema/app.go)）
- 静态 SQL dump（--dump 生成，可 mysql < 直接导）：[snow_schema.sql](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/scripts/sql/snow_schema.sql)

### 6.3 配置（snow 用户/密码/DB名 来源）
- snow.conf（真实值唯一源）：[snow.conf](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/back_end/conf/snow.conf)
- Config 读取 & DB 句柄初始化：[config.go](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/back_end/infra/global/config.go)

### 6.4 关联知识库
- DB 规范（utf8mb3/unix ms/软删除双字段/禁止 DROP）：[db-schema.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/knowledge/base/db-schema.md)
- 目录结构规范（scripts/tools / scripts/sql 落点）：[directory-structure-spec.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/knowledge/main/directory-structure-spec.md)

### 6.5 Skill 自检 & 质量标准
- Skill 构建规范 & L0/L1 三级验证：[skill-build-and-validate.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/knowledge/base/skill-build-and-validate.md)
- Skill 一键校验脚本（L0 12项自动化 + L1 6项）：[validate_skill.sh](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/scripts/validate_skill.sh)
- 本 Skill 索引条目：[agent-skills-index.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/.agent/skills/agent-skills-index.md)
