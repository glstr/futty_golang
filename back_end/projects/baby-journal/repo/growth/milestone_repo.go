package growth

import (
	"database/sql"
	"fmt"
)

const MilestoneDefTable = "milestone_definition"
const MilestoneAchTable = "milestone_achievement"

type MilestoneDef struct {
	ID          uint64
	Stage       string
	Code        string
	Title       string
	Description string
	Icon        string
	SortOrder   int
}

type MilestoneAch struct {
	ID             uint64
	BabyID         uint64
	MilestoneID    uint64
	AchievedAt     uint64
	LinkedRecordID uint64
	CreatedBy      uint64
	CreatedAt      uint64
}

const createMilestoneDefDDL = `
CREATE TABLE IF NOT EXISTS ` + "`milestone_definition`" + ` (
    ` + "`id`" + `          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    ` + "`scope`" + `       TINYINT UNSIGNED NOT NULL DEFAULT 1 COMMENT '1=preset',
    ` + "`baby_id`" + `     BIGINT UNSIGNED NOT NULL DEFAULT 0,
    ` + "`stage`" + `       VARCHAR(16) NOT NULL,
    ` + "`code`" + `        VARCHAR(32) NOT NULL,
    ` + "`title`" + `       VARCHAR(64) NOT NULL,
    ` + "`description`" + ` VARCHAR(512) NOT NULL DEFAULT '',
    ` + "`icon`" + `        VARCHAR(16) NOT NULL DEFAULT '',
    ` + "`sort_order`" + `  INT NOT NULL DEFAULT 0,
    ` + "`created_at`" + `  BIGINT UNSIGNED NOT NULL,
    PRIMARY KEY (` + "`id`" + `),
    UNIQUE KEY ` + "`uk_code`" + ` (` + "`code`" + `)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='RD005 F06 里程碑库';
`

const createMilestoneAchDDL = `
CREATE TABLE IF NOT EXISTS ` + "`milestone_achievement`" + ` (
    ` + "`id`" + `               BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    ` + "`baby_id`" + `          BIGINT UNSIGNED NOT NULL,
    ` + "`milestone_id`" + `     BIGINT UNSIGNED NOT NULL,
    ` + "`achieved_at`" + `      BIGINT UNSIGNED NOT NULL,
    ` + "`linked_record_id`" + ` BIGINT UNSIGNED NOT NULL DEFAULT 0,
    ` + "`created_by`" + `       BIGINT UNSIGNED NOT NULL,
    ` + "`created_at`" + `       BIGINT UNSIGNED NOT NULL,
    PRIMARY KEY (` + "`id`" + `),
    UNIQUE KEY ` + "`uk_baby_milestone`" + ` (` + "`baby_id`" + `, ` + "`milestone_id`" + `)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='RD005 F06 里程碑达成';
`

type MilestoneSeed struct {
	Stage, Code, Title, Icon string
	Sort                     int
}

type MilestoneRepo interface {
	CreateTable() error
	Seed(items []MilestoneSeed, now uint64) error
	ListDefs() ([]MilestoneDef, error)
	UpsertAch(a *MilestoneAch) error
	ListAch(babyID uint64) ([]MilestoneAch, error)
}

type MilestoneRepoSql struct{ db *sql.DB }

func NewMilestoneRepoSql(db *sql.DB) *MilestoneRepoSql { return &MilestoneRepoSql{db: db} }

func (r *MilestoneRepoSql) ok() bool { return r != nil && r.db != nil }

func (r *MilestoneRepoSql) CreateTable() error {
	if !r.ok() {
		return fmt.Errorf("milestone repo db nil")
	}
	if _, err := r.db.Exec(createMilestoneDefDDL); err != nil {
		return err
	}
	_, err := r.db.Exec(createMilestoneAchDDL)
	return err
}

func (r *MilestoneRepoSql) Seed(items []MilestoneSeed, now uint64) error {
	if !r.ok() {
		return fmt.Errorf("milestone repo db nil")
	}
	for _, it := range items {
		_, err := r.db.Exec(
			"INSERT IGNORE INTO `milestone_definition` (`scope`,`baby_id`,`stage`,`code`,`title`,`description`,`icon`,`sort_order`,`created_at`) VALUES (1,0,?,?,?,'',?,?,?)",
			it.Stage, it.Code, it.Title, it.Icon, it.Sort, now,
		)
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *MilestoneRepoSql) ListDefs() ([]MilestoneDef, error) {
	rows, err := r.db.Query("SELECT `id`,`stage`,`code`,`title`,`icon`,`sort_order` FROM `milestone_definition` WHERE `scope`=1 ORDER BY `sort_order`, `id`")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []MilestoneDef
	for rows.Next() {
		var d MilestoneDef
		if err := rows.Scan(&d.ID, &d.Stage, &d.Code, &d.Title, &d.Icon, &d.SortOrder); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func (r *MilestoneRepoSql) UpsertAch(a *MilestoneAch) error {
	_, err := r.db.Exec(
		"INSERT INTO `milestone_achievement` (`baby_id`,`milestone_id`,`achieved_at`,`linked_record_id`,`created_by`,`created_at`) VALUES (?,?,?,?,?,?) ON DUPLICATE KEY UPDATE `achieved_at`=VALUES(`achieved_at`), `linked_record_id`=VALUES(`linked_record_id`), `created_by`=VALUES(`created_by`)",
		a.BabyID, a.MilestoneID, a.AchievedAt, a.LinkedRecordID, a.CreatedBy, a.CreatedAt,
	)
	return err
}

func (r *MilestoneRepoSql) ListAch(babyID uint64) ([]MilestoneAch, error) {
	rows, err := r.db.Query("SELECT `id`,`baby_id`,`milestone_id`,`achieved_at`,`linked_record_id`,`created_by` FROM `milestone_achievement` WHERE `baby_id`=?", babyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []MilestoneAch
	for rows.Next() {
		var a MilestoneAch
		if err := rows.Scan(&a.ID, &a.BabyID, &a.MilestoneID, &a.AchievedAt, &a.LinkedRecordID, &a.CreatedBy); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}
