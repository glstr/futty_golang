package identity

import (
	"database/sql"
	"fmt"
)

const JournalTableName = "journal"

type Journal struct {
	ID           uint64
	OwnerUserID  uint64
	Name         string
	MaxBabyCount uint8
	OpeningText  string
	CreatedAt    uint64
	DeletedAt    uint64
}

const createJournalTableDDL = `
CREATE TABLE IF NOT EXISTS ` + "`journal`" + ` (
    ` + "`id`" + `              BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '手账 ID',
    ` + "`owner_user_id`" + `   BIGINT UNSIGNED NOT NULL                COMMENT '创建者',
    ` + "`name`" + `            VARCHAR(64)     NOT NULL                COMMENT '手账名',
    ` + "`max_baby_count`" + `  TINYINT UNSIGNED NOT NULL               COMMENT '最多几个宝宝 1-5',
    ` + "`opening_text`" + `    VARCHAR(255)    NOT NULL                COMMENT '开篇描述',
    ` + "`created_at`" + `      BIGINT UNSIGNED NOT NULL                COMMENT 'unix ms',
    ` + "`deleted_at`" + `      BIGINT UNSIGNED NOT NULL DEFAULT 0      COMMENT '0=有效',
    PRIMARY KEY (` + "`id`" + `),
    UNIQUE KEY ` + "`uk_owner_alive`" + ` (` + "`owner_user_id`" + `, ` + "`deleted_at`" + `)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb3 COMMENT='RD005 F22 手账';
`

type JournalRepo interface {
	CreateTable() error
	Insert(j *Journal) (uint64, error)
	GetByOwner(ownerUserID uint64) (*Journal, error)
	GetByID(id uint64) (*Journal, error)
}

type JournalRepoSql struct {
	db *sql.DB
}

func NewJournalRepoSql(db *sql.DB) *JournalRepoSql {
	return &JournalRepoSql{db: db}
}

func (r *JournalRepoSql) ok() bool {
	return r != nil && r.db != nil
}

func (r *JournalRepoSql) CreateTable() error {
	if !r.ok() {
		return fmt.Errorf("journal repo db nil")
	}
	_, err := r.db.Exec(createJournalTableDDL)
	return err
}

func (r *JournalRepoSql) Insert(j *Journal) (uint64, error) {
	if !r.ok() {
		return 0, fmt.Errorf("journal repo db nil")
	}
	res, err := r.db.Exec(
		"INSERT INTO `journal` (`owner_user_id`,`name`,`max_baby_count`,`opening_text`,`created_at`,`deleted_at`) VALUES (?,?,?,?,?,0)",
		j.OwnerUserID, j.Name, j.MaxBabyCount, j.OpeningText, j.CreatedAt,
	)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil || id <= 0 {
		return 0, err
	}
	return uint64(id), nil
}

func (r *JournalRepoSql) GetByOwner(ownerUserID uint64) (*Journal, error) {
	if !r.ok() {
		return nil, fmt.Errorf("journal repo db nil")
	}
	var j Journal
	err := r.db.QueryRow(
		"SELECT `id`,`owner_user_id`,`name`,`max_baby_count`,`opening_text`,`created_at`,`deleted_at` FROM `journal` WHERE `owner_user_id`=? AND `deleted_at`=0 LIMIT 1",
		ownerUserID,
	).Scan(&j.ID, &j.OwnerUserID, &j.Name, &j.MaxBabyCount, &j.OpeningText, &j.CreatedAt, &j.DeletedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &j, nil
}

func (r *JournalRepoSql) GetByID(id uint64) (*Journal, error) {
	if !r.ok() {
		return nil, fmt.Errorf("journal repo db nil")
	}
	var j Journal
	err := r.db.QueryRow(
		"SELECT `id`,`owner_user_id`,`name`,`max_baby_count`,`opening_text`,`created_at`,`deleted_at` FROM `journal` WHERE `id`=? AND `deleted_at`=0 LIMIT 1",
		id,
	).Scan(&j.ID, &j.OwnerUserID, &j.Name, &j.MaxBabyCount, &j.OpeningText, &j.CreatedAt, &j.DeletedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &j, nil
}
