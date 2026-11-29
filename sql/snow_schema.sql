-- snow project DDL dump: CREATE TABLE IF NOT EXISTS
-- use utf8mb3, soft-delete via (status, deleted_at)
-- power by github.com/glstr/futty_golang
SET NAMES utf8mb3;

-- Table: local_picture_metadata

CREATE TABLE IF NOT EXISTS `local_picture_metadata` (
    `id`              BIGINT UNSIGNED  NOT NULL AUTO_INCREMENT  COMMENT '主键自增 ID',
    `filename`        VARCHAR(512)     NOT NULL                 COMMENT '文件名（不含路径）',
    `ext`             VARCHAR(32)      DEFAULT NULL             COMMENT '扩展名（小写、不带点）',
    `mime_type`       VARCHAR(128)     DEFAULT NULL             COMMENT 'MIME type',
    `size_bytes`      BIGINT UNSIGNED  DEFAULT NULL             COMMENT '文件大小（字节）',
    `width`           INT UNSIGNED     DEFAULT NULL             COMMENT '图片像素宽',
    `height`          INT UNSIGNED     DEFAULT NULL             COMMENT '图片像素高',
    `md5`             CHAR(32)         DEFAULT NULL             COMMENT '文件 MD5 十六进制小写（32 位）',
    `file_path`       VARCHAR(2048)    NOT NULL                 COMMENT '相对项目根路径（唯一键）',
    `file_path_abs`   VARCHAR(4096)    DEFAULT NULL             COMMENT '导入时的绝对路径',
    `access_url`      VARCHAR(2048)    DEFAULT NULL             COMMENT '约定访问地址 /static/picture/<filename>',
    `address_info`    VARCHAR(1024)    DEFAULT NULL             COMMENT '【预留】地址信息',
    `latitude`        DECIMAL(10,6)    DEFAULT NULL             COMMENT '【预留】纬度',
    `longitude`       DECIMAL(10,6)    DEFAULT NULL             COMMENT '【预留】经度',
    `status`          TINYINT UNSIGNED NOT NULL DEFAULT 1       COMMENT '1=可用 0=软删除',
    `mtime_ms`        BIGINT UNSIGNED  DEFAULT NULL             COMMENT '文件最后修改时间（unix ms）',
    `created_at`      BIGINT UNSIGNED  NOT NULL                 COMMENT '首次入库时间（unix ms）',
    `updated_at`      BIGINT UNSIGNED  NOT NULL                 COMMENT '最后更新时间（unix ms）',
    `remark`          VARCHAR(2048)    DEFAULT NULL             COMMENT '备注',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_file_path` (`file_path`(768)),
    KEY `idx_md5`      (`md5`),
    KEY `idx_filename` (`filename`(64)),
    KEY `idx_ext`      (`ext`),
    KEY `idx_status_mtime` (`status`, `mtime_ms`),
    KEY `idx_created`  (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb3 COMMENT='RD004 本地图片素材元信息';


-- Table: baby_profile

CREATE TABLE IF NOT EXISTS `baby_profile` (
    `id`              BIGINT UNSIGNED   NOT NULL AUTO_INCREMENT  COMMENT '主键自增 ID',
    `owner_user_id` BIGINT UNSIGNED   NOT NULL                 COMMENT '主账号用户 ID',
    `name`            VARCHAR(64)       NOT NULL                 COMMENT '大名',
    `nickname`        VARCHAR(64)       DEFAULT NULL             COMMENT '小名',
    `gender`          TINYINT UNSIGNED  NOT NULL DEFAULT 3       COMMENT '1=男 2=女 3=保密',
    `birth_date`      DATE              NOT NULL                 COMMENT '公历生日 YYYY-MM-DD',
    `birth_time`      TIME              DEFAULT NULL             COMMENT '精确到分 HH:mm',
    `avatar_media_id` BIGINT UNSIGNED   DEFAULT NULL             COMMENT '头像关联 record_media.id (可空)',
    `zodiac_sign`     VARCHAR(16)       DEFAULT NULL             COMMENT '生肖（冗余，代码按 birth_date 计算写入）',
    `constellation`   VARCHAR(16)       DEFAULT NULL             COMMENT '星座（冗余，代码按 birth_date 计算写入）',
    `birth_weight_g`  INT UNSIGNED      DEFAULT NULL             COMMENT '出生体重克',
    `birth_height_cm` DECIMAL(4,1)      DEFAULT NULL             COMMENT '出生身长厘米',
    `birth_place`     VARCHAR(128)      DEFAULT NULL             COMMENT '出生地点',
    `status`          TINYINT UNSIGNED  NOT NULL DEFAULT 1       COMMENT '1=正常 0=软删除',
    `created_at`      BIGINT UNSIGNED   NOT NULL                 COMMENT '创建时间（unix ms）',
    `updated_at`      BIGINT UNSIGNED   NOT NULL                 COMMENT '更新时间（unix ms）',
    `deleted_at`      BIGINT UNSIGNED   NOT NULL DEFAULT 0       COMMENT '软删除时间（unix ms，0=未删）',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_owner_name_birth` (`owner_user_id`, `name`, `birth_date`, `deleted_at`),
    KEY `idx_owner`      (`owner_user_id`, `status`, `created_at` DESC)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb3 COMMENT='RD005 F01 宝宝档案 CRUD';


-- Table: record

CREATE TABLE IF NOT EXISTS `record` (
    `id`                BIGINT UNSIGNED   NOT NULL AUTO_INCREMENT  COMMENT '记录主键 ID',
    `baby_id`           BIGINT UNSIGNED   NOT NULL                 COMMENT '关联 baby_profile.id',
    `publisher_user_id` BIGINT UNSIGNED   NOT NULL                 COMMENT '发布者用户 ID',
    `type`              TINYINT UNSIGNED  NOT NULL                 COMMENT '1=图文 2=视频 3=纯文',
    `title`             VARCHAR(256)      DEFAULT NULL             COMMENT '标题（冗余，未配置从 content 截断）',
    `content`           MEDIUMTEXT        DEFAULT NULL             COMMENT '正文纯文本，代码层校验≤200 Unicode 码点',
    `mood`              VARCHAR(32)       DEFAULT NULL             COMMENT '心情 emoji 或标签（MVP 存 NULL）',
    `weather`           VARCHAR(32)       DEFAULT NULL             COMMENT '天气（MVP 存 NULL）',
    `location`          VARCHAR(256)      DEFAULT NULL             COMMENT '地点文案（EXIF/反查/手填）',
    `location_lat`      DECIMAL(10,7)     DEFAULT NULL             COMMENT 'GPS 纬度 -90~90',
    `location_lng`      DECIMAL(10,7)     DEFAULT NULL             COMMENT 'GPS 经度 -180~180',
    `publish_at`        BIGINT UNSIGNED   NOT NULL                 COMMENT '发布时间（unix ms）≤ now+1min',
    `milestone_code`    VARCHAR(64)       DEFAULT NULL             COMMENT '里程碑 code（F06）',
    `status`            TINYINT UNSIGNED  NOT NULL DEFAULT 1       COMMENT '1=正常 0=软删除',
    `created_at`        BIGINT UNSIGNED   NOT NULL                 COMMENT '创建时间 unix ms',
    `updated_at`        BIGINT UNSIGNED   NOT NULL                 COMMENT '更新时间 unix ms',
    `deleted_at`        BIGINT UNSIGNED   NOT NULL DEFAULT 0       COMMENT '软删除时间 0=未删',
    PRIMARY KEY (`id`),
    KEY `idx_baby_publish` (`baby_id`, `publish_at` DESC),
    KEY `idx_publisher`  (`publisher_user_id`, `status`, `created_at` DESC),
    KEY `idx_deleted`    (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb3 COMMENT='RD005 F02 成长记录主表';


-- Table: record_media

CREATE TABLE IF NOT EXISTS `record_media` (
    `id`               BIGINT UNSIGNED   NOT NULL AUTO_INCREMENT  COMMENT '媒体主键 ID',
    `record_id`        BIGINT UNSIGNED   NOT NULL DEFAULT 0       COMMENT '关联 record.id（上传阶段可为 0，服务端回填）',
    `baby_id`          BIGINT UNSIGNED   NOT NULL                 COMMENT '冗余 baby_id 方便清理',
    `media_type`       TINYINT UNSIGNED  NOT NULL                 COMMENT '1=图 2=视频',
    `storage_key`      VARCHAR(512)      NOT NULL                 COMMENT '存储 key（本地 FS 相对路径或 SeaweedFS fid）',
    `sha256`           CHAR(64)          NOT NULL                 COMMENT '媒体二进制 sha256 去重键',
    `size_bytes`       BIGINT UNSIGNED   DEFAULT NULL             COMMENT '文件字节大小',
    `width_px`         INT UNSIGNED      DEFAULT NULL             COMMENT '宽 px',
    `height_px`        INT UNSIGNED      DEFAULT NULL             COMMENT '高 px',
    `duration_seconds` INT UNSIGNED      DEFAULT NULL             COMMENT '视频时长秒',
    `mime`             VARCHAR(64)       DEFAULT NULL             COMMENT 'MIME',
    `exif_json`        JSON              DEFAULT NULL             COMMENT 'EXIF 原始关键字段 JSON',
    `sort_index`       INT UNSIGNED      NOT NULL DEFAULT 0       COMMENT '同一 record 内的展示顺序 0..N',
    `created_at`       BIGINT UNSIGNED   NOT NULL                 COMMENT '创建时间 unix ms',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_sha256` (`sha256`),
    KEY `idx_record` (`record_id`, `sort_index`),
    KEY `idx_baby`   (`baby_id`, `media_type`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb3 COMMENT='RD005 F02 记录媒体（图+视频，去重按 sha256）';

-- Table: ad_network_account

CREATE TABLE IF NOT EXISTS `ad_network_account` (
    `id`               BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    `network`          VARCHAR(32) NOT NULL,
    `display_name`     VARCHAR(80) NOT NULL,
    `external_id`      VARCHAR(128) NOT NULL DEFAULT '',
    `credential_text`  TEXT NOT NULL,
    `status`           TINYINT UNSIGNED NOT NULL DEFAULT 1,
    `deleted_at`       BIGINT UNSIGNED NOT NULL DEFAULT 0,
    `created_at`       BIGINT UNSIGNED NOT NULL,
    `updated_at`       BIGINT UNSIGNED NOT NULL,
    `last_sync_at`     BIGINT UNSIGNED NOT NULL DEFAULT 0,
    `last_sync_error`  VARCHAR(500) NOT NULL DEFAULT '',
    PRIMARY KEY (`id`),
    KEY `idx_network` (`network`, `deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb3 COMMENT='RD014 ad network account';

-- Table: ad_revenue_daily

CREATE TABLE IF NOT EXISTS `ad_revenue_daily` (
    `id`              BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    `account_id`      BIGINT UNSIGNED NOT NULL,
    `network`         VARCHAR(32) NOT NULL,
    `stat_date`       CHAR(10) NOT NULL,
    `placement`       VARCHAR(128) NOT NULL DEFAULT '',
    `country`         VARCHAR(8) NOT NULL DEFAULT '',
    `impressions`     BIGINT UNSIGNED NOT NULL DEFAULT 0,
    `clicks`          BIGINT UNSIGNED NOT NULL DEFAULT 0,
    `requests`        BIGINT UNSIGNED NOT NULL DEFAULT 0,
    `revenue_cents`   BIGINT NOT NULL DEFAULT 0,
    `currency`        VARCHAR(8) NOT NULL DEFAULT 'USD',
    `source`          VARCHAR(16) NOT NULL DEFAULT 'api',
    `status`          TINYINT UNSIGNED NOT NULL DEFAULT 1,
    `deleted_at`      BIGINT UNSIGNED NOT NULL DEFAULT 0,
    `created_at`      BIGINT UNSIGNED NOT NULL,
    `updated_at`      BIGINT UNSIGNED NOT NULL,
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_row` (`account_id`, `stat_date`, `placement`, `country`),
    KEY `idx_date_network` (`stat_date`, `network`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb3 COMMENT='RD014 daily ad revenue';



-- Table: blog_post (RD028)

CREATE TABLE IF NOT EXISTS `blog_post` (
    `id`              BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    `author_id`       BIGINT UNSIGNED NOT NULL,
    `slug`            VARCHAR(128) NOT NULL DEFAULT '',
    `title`           VARCHAR(120) NOT NULL DEFAULT '',
    `subtitle`        VARCHAR(200) NOT NULL DEFAULT '',
    `cover_url`       VARCHAR(512) NOT NULL DEFAULT '',
    `content_json`    MEDIUMTEXT NOT NULL,
    `status`          TINYINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '0draft 1published',
    `published_at`    BIGINT UNSIGNED NOT NULL DEFAULT 0,
    `word_count`      INT NOT NULL DEFAULT 0,
    `pv`              BIGINT UNSIGNED NOT NULL DEFAULT 0,
    `content_hash`    CHAR(64) NOT NULL DEFAULT '',
    `created_at`      BIGINT UNSIGNED NOT NULL,
    `updated_at`      BIGINT UNSIGNED NOT NULL,
    `deleted_at`      BIGINT UNSIGNED NOT NULL DEFAULT 0,
    PRIMARY KEY (`id`),
    KEY `idx_author_updated` (`author_id`, `updated_at`),
    KEY `idx_status_updated` (`status`, `updated_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='RD028 personal blog post';

-- Table: blog_post_revision (RD028)

CREATE TABLE IF NOT EXISTS `blog_post_revision` (
    `id`              BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    `post_id`         BIGINT UNSIGNED NOT NULL,
    `revision_no`     INT NOT NULL,
    `title`           VARCHAR(120) NOT NULL DEFAULT '',
    `subtitle`        VARCHAR(200) NOT NULL DEFAULT '',
    `cover_url`       VARCHAR(512) NOT NULL DEFAULT '',
    `content_json`    MEDIUMTEXT NOT NULL,
    `content_hash`    CHAR(64) NOT NULL DEFAULT '',
    `created_at`      BIGINT UNSIGNED NOT NULL,
    PRIMARY KEY (`id`),
    KEY `idx_post_rev` (`post_id`, `revision_no`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='RD028 blog revision';

-- Table: blog_reading_history (RD028)

CREATE TABLE IF NOT EXISTS `blog_reading_history` (
    `id`              BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    `user_id`         BIGINT UNSIGNED NOT NULL DEFAULT 0,
    `device_key`      VARCHAR(64) NOT NULL DEFAULT '',
    `viewer_key`      VARCHAR(96) NOT NULL,
    `post_id`         BIGINT UNSIGNED NOT NULL,
    `progress_pct`    INT NOT NULL DEFAULT 0,
    `last_read_at`    BIGINT UNSIGNED NOT NULL,
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_viewer_post` (`viewer_key`, `post_id`),
    KEY `idx_last_read` (`last_read_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='RD028 blog reading history';

-- Table: blog_view_daily (RD028)

CREATE TABLE IF NOT EXISTS `blog_view_daily` (
    `post_id`         BIGINT UNSIGNED NOT NULL,
    `day`             INT NOT NULL COMMENT 'YYYYMMDD',
    `pv`              BIGINT UNSIGNED NOT NULL DEFAULT 0,
    `uv`              BIGINT UNSIGNED NOT NULL DEFAULT 0,
    PRIMARY KEY (`post_id`, `day`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='RD028 blog daily views';

-- Table: blog_view_fingerprint (RD028)

CREATE TABLE IF NOT EXISTS `blog_view_fingerprint` (
    `post_id`         BIGINT UNSIGNED NOT NULL,
    `day`             INT NOT NULL,
    `fingerprint`     VARCHAR(96) NOT NULL,
    PRIMARY KEY (`post_id`, `day`, `fingerprint`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='RD028 blog view UV fingerprint';
