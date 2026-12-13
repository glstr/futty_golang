-- RD006 设备注册与登录
-- utf8mb3；时间用 unix 秒。查询语句见 RD006 tech-design §6。
SET NAMES utf8mb3;

CREATE TABLE IF NOT EXISTS `dw_device` (
    `device_id`     VARCHAR(64)  NOT NULL COMMENT '业务设备 ID',
    `fingerprint`   VARCHAR(255) NOT NULL COMMENT '设备唯一标识',
    `country`       VARCHAR(32)  NOT NULL DEFAULT '' COMMENT '国家',
    `os`            VARCHAR(64)  NOT NULL DEFAULT '' COMMENT '操作系统',
    `app_ver`       VARCHAR(32)  NOT NULL DEFAULT '' COMMENT '前端版本',
    `registered_at` BIGINT UNSIGNED NOT NULL COMMENT '注册时间 unix 秒',
    `status`        TINYINT UNSIGNED NOT NULL DEFAULT 1 COMMENT '1=可用 0=软删除',
    `deleted_at`    BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '软删除时间 unix 秒',
    PRIMARY KEY (`device_id`),
    UNIQUE KEY `uk_fingerprint` (`fingerprint`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb3 COMMENT='drama_walker 设备';

CREATE TABLE IF NOT EXISTS `dw_user` (
    `user_id`      BIGINT UNSIGNED NOT NULL COMMENT '用户 ID',
    `account_type` VARCHAR(16) NOT NULL COMMENT 'guest / google / meta',
    `device_id`    VARCHAR(64) NOT NULL DEFAULT '' COMMENT '首次游客登录的设备',
    `status`       TINYINT UNSIGNED NOT NULL DEFAULT 1 COMMENT '1=可用 0=软删除',
    `deleted_at`   BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '软删除时间 unix 秒',
    PRIMARY KEY (`user_id`),
    KEY `idx_device` (`device_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb3 COMMENT='drama_walker 用户';

CREATE TABLE IF NOT EXISTS `dw_oauth_bind` (
    `id`         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    `provider`   VARCHAR(16) NOT NULL COMMENT 'google 或 meta',
    `subject`    VARCHAR(255) NOT NULL COMMENT '三方用户标识',
    `user_id`    BIGINT UNSIGNED NOT NULL COMMENT '绑定的 userID',
    `status`     TINYINT UNSIGNED NOT NULL DEFAULT 1 COMMENT '1=可用 0=软删除',
    `deleted_at` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '软删除时间 unix 秒',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_provider_subject` (`provider`, `subject`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb3 COMMENT='drama_walker 三方绑定';

CREATE TABLE IF NOT EXISTS `dw_session` (
    `id`            BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    `token_hash`    CHAR(64) NOT NULL COMMENT 'access token 哈希',
    `refresh_hash`  CHAR(64) NOT NULL COMMENT 'refresh token 哈希',
    `user_id`       BIGINT UNSIGNED NOT NULL,
    `device_id`     VARCHAR(64) NOT NULL DEFAULT '',
    `expire_at`     BIGINT UNSIGNED NOT NULL COMMENT 'access token 过期 unix 秒',
    `status`        TINYINT UNSIGNED NOT NULL DEFAULT 1 COMMENT '1=可用 0=软删除',
    `deleted_at`    BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '软删除时间 unix 秒',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_refresh` (`refresh_hash`),
    KEY `idx_user` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb3 COMMENT='drama_walker 会话';
