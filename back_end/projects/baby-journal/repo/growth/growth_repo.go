package growth

import (
	"database/sql"
	"fmt"
	"github.com/glstr/futty_golang/back_end/infra/sqlkit"
)

const GrowthTableName = "growth_record"

type GrowthRow struct {
	ID         uint64
	BabyID     uint64
	RecordDate string
	HeightCm   sql.NullFloat64
	WeightKg   sql.NullFloat64
	HeadCm     sql.NullFloat64
	BMI        sql.NullFloat64
	Source     uint8
	Note       string
}

const createGrowthDDL = `
CREATE TABLE IF NOT EXISTS ` + "`growth_record`" + ` (
    ` + "`id`" + `                     BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    ` + "`baby_id`" + `                BIGINT UNSIGNED NOT NULL,
    ` + "`record_date`" + `            CHAR(10) NOT NULL,
    ` + "`height_cm`" + `              DOUBLE NULL,
    ` + "`weight_kg`" + `              DOUBLE NULL,
    ` + "`head_circumference_cm`" + `  DOUBLE NULL,
    ` + "`bmi_auto`" + `               DOUBLE NULL,
    ` + "`source`" + `                 TINYINT UNSIGNED NOT NULL DEFAULT 1,
    ` + "`note`" + `                   VARCHAR(512) NOT NULL DEFAULT '',
    ` + "`created_at`" + `             BIGINT UNSIGNED NOT NULL,
    ` + "`updated_at`" + `             BIGINT UNSIGNED NOT NULL,
    PRIMARY KEY (` + "`id`" + `),
    UNIQUE KEY ` + "`uk_baby_date`" + ` (` + "`baby_id`" + `, ` + "`record_date`" + `)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='RD005 F07 成长记录';
`

type GrowthRepo interface {
	CreateTable() error
	Upsert(row *GrowthRow, now uint64) error
	List(babyID uint64) ([]GrowthRow, error)
}

type GrowthRepoSql struct{ db *sql.DB }

func NewGrowthRepoSql(db *sql.DB) *GrowthRepoSql { return &GrowthRepoSql{db: db} }

func (r *GrowthRepoSql) ok() bool { return r != nil && r.db != nil }

func (r *GrowthRepoSql) CreateTable() error {
	if !r.ok() {
		return fmt.Errorf("growth repo db nil")
	}
	_, err := r.db.Exec(createGrowthDDL)
	return err
}

func (r *GrowthRepoSql) Upsert(row *GrowthRow, now uint64) error {
	_, err := r.db.Exec(
		"INSERT INTO `growth_record` (`baby_id`,`record_date`,`height_cm`,`weight_kg`,`head_circumference_cm`,`bmi_auto`,`source`,`note`,`created_at`,`updated_at`) VALUES (?,?,?,?,?,?,?,?,?,?) ON DUPLICATE KEY UPDATE `height_cm`=VALUES(`height_cm`), `weight_kg`=VALUES(`weight_kg`), `head_circumference_cm`=VALUES(`head_circumference_cm`), `bmi_auto`=VALUES(`bmi_auto`), `source`=VALUES(`source`), `note`=VALUES(`note`), `updated_at`=VALUES(`updated_at`)",
		row.BabyID, row.RecordDate, sqlkit.NullF(row.HeightCm), sqlkit.NullF(row.WeightKg), sqlkit.NullF(row.HeadCm), sqlkit.NullF(row.BMI), row.Source, row.Note, now, now,
	)
	return err
}

func (r *GrowthRepoSql) List(babyID uint64) ([]GrowthRow, error) {
	rows, err := r.db.Query("SELECT `id`,`baby_id`,`record_date`,`height_cm`,`weight_kg`,`head_circumference_cm`,`bmi_auto`,`source`,`note` FROM `growth_record` WHERE `baby_id`=? ORDER BY `record_date`", babyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []GrowthRow
	for rows.Next() {
		var g GrowthRow
		if err := rows.Scan(&g.ID, &g.BabyID, &g.RecordDate, &g.HeightCm, &g.WeightKg, &g.HeadCm, &g.BMI, &g.Source, &g.Note); err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}
