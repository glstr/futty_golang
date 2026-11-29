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
    `journal_id`      BIGINT UNSIGNED   NOT NULL DEFAULT 0       COMMENT '所属手账 journal.id',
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
    `type`              TINYINT UNSIGNED  NOT NULL                 COMMENT '1=图文 2=视频 3=纯文 8=音频',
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
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='RD005 F02 成长记录主表';


-- Table: record_media

CREATE TABLE IF NOT EXISTS `record_media` (
    `id`               BIGINT UNSIGNED   NOT NULL AUTO_INCREMENT  COMMENT '媒体主键 ID',
    `record_id`        BIGINT UNSIGNED   NOT NULL DEFAULT 0       COMMENT '关联 record.id（上传阶段可为 0，服务端回填）',
    `baby_id`          BIGINT UNSIGNED   NOT NULL                 COMMENT '冗余 baby_id 方便清理',
    `media_type`       TINYINT UNSIGNED  NOT NULL                 COMMENT '1=图 2=视频 3=音频',
    `storage_key`      VARCHAR(512)      NOT NULL                 COMMENT '存储 key（本地 FS 相对路径或 SeaweedFS fid）',
    `sha256`           CHAR(64)          NOT NULL                 COMMENT '媒体二进制 sha256 去重键',
    `size_bytes`       BIGINT UNSIGNED   DEFAULT NULL             COMMENT '文件字节大小',
    `width_px`         INT UNSIGNED      DEFAULT NULL             COMMENT '宽 px',
    `height_px`        INT UNSIGNED      DEFAULT NULL             COMMENT '高 px',
    `duration_seconds` INT UNSIGNED      DEFAULT NULL             COMMENT '音视频时长秒',
    `mime`             VARCHAR(64)       DEFAULT NULL             COMMENT 'MIME',
    `exif_json`        JSON              DEFAULT NULL             COMMENT 'EXIF 原始关键字段 JSON',
    `sort_index`       INT UNSIGNED      NOT NULL DEFAULT 0       COMMENT '同一 record 内的展示顺序 0..N',
    `created_at`       BIGINT UNSIGNED   NOT NULL                 COMMENT '创建时间 unix ms',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_sha256` (`sha256`),
    KEY `idx_record` (`record_id`, `sort_index`),
    KEY `idx_baby`   (`baby_id`, `media_type`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='RD005 F02 记录媒体（图+视频+音频，去重按 sha256）';


-- Table: tag_definition

CREATE TABLE IF NOT EXISTS `tag_definition` (
    `id`          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '标签定义ID',
    `baby_id`     BIGINT UNSIGNED NOT NULL                COMMENT '关联宝宝ID',
    `tag_name`    VARCHAR(20)     NOT NULL                COMMENT '标签名称',
    `preset_code` VARCHAR(32)     DEFAULT ''              COMMENT '预设标签代码',
    `usage_count` INT UNSIGNED    DEFAULT 0               COMMENT '使用计数',
    `created_at`  BIGINT UNSIGNED DEFAULT 0               COMMENT '创建时间',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_baby_tag` (`baby_id`, `tag_name`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='RD005 F03 标签定义表';


-- Table: record_tag

CREATE TABLE IF NOT EXISTS `record_tag` (
    `record_id` BIGINT UNSIGNED NOT NULL COMMENT '记录ID',
    `tag_id`    BIGINT UNSIGNED NOT NULL COMMENT '标签定义ID',
    PRIMARY KEY (`record_id`, `tag_id`),
    KEY `idx_tag_id` (`tag_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='RD005 F03 记录标签关联表';


-- Table: product

CREATE TABLE IF NOT EXISTS `product` (
    `id`                 BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    `kind`               TINYINT UNSIGNED NOT NULL COMMENT '1单次 2订阅',
    `name`               VARCHAR(80) NOT NULL,
    `description`        VARCHAR(500) NOT NULL DEFAULT '',
    `amount_cents`       INT UNSIGNED NOT NULL,
    `currency`           CHAR(3) NOT NULL DEFAULT 'usd',
    `interval_unit`      TINYINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '0无 1月 2年 3日',
    `on_paywall`         TINYINT UNSIGNED NOT NULL DEFAULT 0,
    `sort_index`         INT NOT NULL DEFAULT 0,
    `stripe_product_id`  VARCHAR(64) NULL,
    `stripe_price_id`    VARCHAR(64) NOT NULL DEFAULT '',
    `intro_amount_cents` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '前N期优惠价，0可表示免费',
    `intro_periods`      SMALLINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '0=无优惠',
    `stripe_coupon_id`   VARCHAR(64) NOT NULL DEFAULT '',
    `stripe_intro_price_id` VARCHAR(64) NOT NULL DEFAULT '',
    `created_by`         BIGINT UNSIGNED NOT NULL,
    `created_at`         BIGINT UNSIGNED NOT NULL,
    `updated_at`         BIGINT UNSIGNED NOT NULL,
    `deleted_at`         BIGINT UNSIGNED NOT NULL DEFAULT 0,
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_stripe_product` (`stripe_product_id`),
    KEY `idx_paywall` (`on_paywall`, `sort_index`, `id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='RD006 商品';


-- Table: pay_order

CREATE TABLE IF NOT EXISTS `pay_order` (
    `id`                      BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    `product_id`              BIGINT UNSIGNED NOT NULL,
    `kind`                    TINYINT UNSIGNED NOT NULL,
    `amount_cents`            INT UNSIGNED NOT NULL,
    `currency`                CHAR(3) NOT NULL,
    `checkout_session_id`     VARCHAR(128) NOT NULL,
    `status`                  TINYINT UNSIGNED NOT NULL COMMENT '1创建 2已支付 3取消 4失败',
    `stripe_customer_id`      VARCHAR(64) NOT NULL DEFAULT '',
    `stripe_subscription_id`  VARCHAR(64) NOT NULL DEFAULT '',
    `product_name`            VARCHAR(80) NOT NULL DEFAULT '',
    `intro_periods`           SMALLINT UNSIGNED NOT NULL DEFAULT 0,
    `interval_unit`           TINYINT UNSIGNED NOT NULL DEFAULT 0,
    `stripe_intro_price_id`   VARCHAR(64) NOT NULL DEFAULT '',
    `stripe_regular_price_id` VARCHAR(64) NOT NULL DEFAULT '',
    `created_at`              BIGINT UNSIGNED NOT NULL,
    `updated_at`              BIGINT UNSIGNED NOT NULL,
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_checkout_session` (`checkout_session_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='RD006 Checkout 订单';


-- Table: pay_subscription

CREATE TABLE IF NOT EXISTS `pay_subscription` (
    `id`                      BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    `product_id`              BIGINT UNSIGNED NOT NULL,
    `stripe_subscription_id`  VARCHAR(64) NOT NULL,
    `stripe_customer_id`      VARCHAR(64) NOT NULL DEFAULT '',
    `status`                  VARCHAR(32) NOT NULL,
    `created_at`              BIGINT UNSIGNED NOT NULL,
    `updated_at`              BIGINT UNSIGNED NOT NULL,
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_stripe_sub` (`stripe_subscription_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='RD006 订阅状态';


-- Table: stripe_event

CREATE TABLE IF NOT EXISTS `stripe_event` (
    `event_id`    VARCHAR(64) NOT NULL,
    `event_type`  VARCHAR(64) NOT NULL,
    `created_at`  BIGINT UNSIGNED NOT NULL,
    PRIMARY KEY (`event_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='RD006 Webhook 去重';


-- Table: wall_formula

CREATE TABLE IF NOT EXISTS `wall_formula` (
    `id`              BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    `owner_user_id`   BIGINT UNSIGNED NOT NULL,
    `title`           VARCHAR(80) NOT NULL,
    `expression`      MEDIUMTEXT NOT NULL,
    `note`            VARCHAR(500) NOT NULL DEFAULT '',
    `output_var`      VARCHAR(64) NOT NULL,
    `visibility`      TINYINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '0private 1public',
    `relation_json`   JSON NOT NULL,
    `created_at`      BIGINT UNSIGNED NOT NULL,
    `updated_at`      BIGINT UNSIGNED NOT NULL,
    `deleted_at`      BIGINT UNSIGNED NOT NULL DEFAULT 0,
    PRIMARY KEY (`id`),
    KEY `idx_owner_updated` (`owner_user_id`, `updated_at`),
    KEY `idx_public_updated` (`visibility`, `updated_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='RD010 作品墙公式';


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


-- Table: ab_layer

CREATE TABLE IF NOT EXISTS `ab_layer` (
    `id`            BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    `layer_key`     VARCHAR(64) NOT NULL,
    `name`          VARCHAR(80) NOT NULL,
    `salt`          VARCHAR(64) NOT NULL,
    `description`   VARCHAR(255) NOT NULL DEFAULT '',
    `status`        TINYINT UNSIGNED NOT NULL DEFAULT 1,
    `deleted_at`    BIGINT UNSIGNED NOT NULL DEFAULT 0,
    `created_at`    BIGINT UNSIGNED NOT NULL,
    `updated_at`    BIGINT UNSIGNED NOT NULL,
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_layer_key` (`layer_key`, `deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb3 COMMENT='RD022 ab experiment layer';


-- Table: ab_experiment

CREATE TABLE IF NOT EXISTS `ab_experiment` (
    `id`                 BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    `experiment_key`     VARCHAR(64) NOT NULL,
    `name`               VARCHAR(80) NOT NULL,
    `layer_key`          VARCHAR(64) NOT NULL,
    `traffic_percent`    INT UNSIGNED NOT NULL DEFAULT 100,
    `exp_status`         VARCHAR(16) NOT NULL DEFAULT 'draft',
    `versions_json`      TEXT NOT NULL,
    `audience_json`      TEXT NOT NULL,
    `status`             TINYINT UNSIGNED NOT NULL DEFAULT 1,
    `deleted_at`         BIGINT UNSIGNED NOT NULL DEFAULT 0,
    `created_at`         BIGINT UNSIGNED NOT NULL,
    `updated_at`         BIGINT UNSIGNED NOT NULL,
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_exp_key` (`experiment_key`, `deleted_at`),
    KEY `idx_layer` (`layer_key`, `deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb3 COMMENT='RD022 ab experiment';


-- Table: ab_whitelist

CREATE TABLE IF NOT EXISTS `ab_whitelist` (
    `id`               BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    `experiment_key`   VARCHAR(64) NOT NULL,
    `decision_id`      VARCHAR(128) NOT NULL,
    `variant_key`      VARCHAR(64) NOT NULL,
    `status`           TINYINT UNSIGNED NOT NULL DEFAULT 1,
    `deleted_at`       BIGINT UNSIGNED NOT NULL DEFAULT 0,
    `created_at`       BIGINT UNSIGNED NOT NULL,
    `updated_at`       BIGINT UNSIGNED NOT NULL,
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_wl` (`experiment_key`, `decision_id`, `deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb3 COMMENT='RD022 ab whitelist';


-- Table: ab_event

CREATE TABLE IF NOT EXISTS `ab_event` (
    `id`               BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    `decision_id`      VARCHAR(128) NOT NULL,
    `experiment_key`   VARCHAR(64) NOT NULL,
    `variant_key`      VARCHAR(64) NOT NULL,
    `event_type`       VARCHAR(16) NOT NULL,
    `metric_key`       VARCHAR(64) NOT NULL DEFAULT '',
    `value`            BIGINT NOT NULL DEFAULT 1,
    `status`           TINYINT UNSIGNED NOT NULL DEFAULT 1,
    `deleted_at`       BIGINT UNSIGNED NOT NULL DEFAULT 0,
    `created_at`       BIGINT UNSIGNED NOT NULL,
    PRIMARY KEY (`id`),
    KEY `idx_exp_type` (`experiment_key`, `event_type`, `created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb3 COMMENT='RD022 ab event';


-- Table: dd_dataset

CREATE TABLE IF NOT EXISTS `dd_dataset` (
    `id`              BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    `name`            VARCHAR(120) NOT NULL,
    `source_format`   VARCHAR(16) NOT NULL,
    `file_name`       VARCHAR(255) NOT NULL DEFAULT '',
    `row_count`       INT UNSIGNED NOT NULL DEFAULT 0,
    `col_count`       INT UNSIGNED NOT NULL DEFAULT 0,
    `columns_json`    TEXT NOT NULL,
    `data_path`       VARCHAR(255) NOT NULL,
    `status`          TINYINT UNSIGNED NOT NULL DEFAULT 1,
    `deleted_at`      BIGINT UNSIGNED NOT NULL DEFAULT 0,
    `created_at`      BIGINT UNSIGNED NOT NULL,
    `updated_at`      BIGINT UNSIGNED NOT NULL,
    PRIMARY KEY (`id`),
    KEY `idx_status` (`deleted_at`, `created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb3 COMMENT='RD023 file data display dataset';


