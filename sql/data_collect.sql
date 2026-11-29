-- RD019 数据收集。本版运行时落在 data/data_collect/state.json。
-- 接入 MySQL 时按下面三张表迁移，字段与 JSON 状态一致。

CREATE TABLE IF NOT EXISTS data_collect_record (
  id            BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  category      VARCHAR(32)  NOT NULL,
  kind          VARCHAR(32)  NOT NULL DEFAULT '',
  source        VARCHAR(16)  NOT NULL,
  source_key    VARCHAR(191) NOT NULL DEFAULT '',
  occurred_at   DATETIME     NOT NULL,
  payload       JSON         NOT NULL,
  created_at    DATETIME     NOT NULL,
  updated_at    DATETIME     NOT NULL,
  PRIMARY KEY (id),
  KEY idx_category_time (category, occurred_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS data_collect_schedule (
  category    VARCHAR(32) NOT NULL,
  mode        VARCHAR(8)  NOT NULL DEFAULT 'off',
  product_type VARCHAR(64) NOT NULL DEFAULT '',
  next_run_at DATETIME NULL,
  PRIMARY KEY (category)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS data_collect_run (
  category     VARCHAR(32) NOT NULL,
  ran_at       DATETIME NOT NULL,
  ok           TINYINT  NOT NULL,
  added        INT      NOT NULL DEFAULT 0,
  updated      INT      NOT NULL DEFAULT 0,
  dropped      INT      NOT NULL DEFAULT 0,
  message      VARCHAR(512) NOT NULL DEFAULT '',
  PRIMARY KEY (category)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
