package explore

import (
	"database/sql"
	"fmt"
)

const createWeeklyDDL = `
CREATE TABLE IF NOT EXISTS ` + "`ai_weekly`" + ` (
    ` + "`id`" + `          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    ` + "`baby_id`" + `     BIGINT UNSIGNED NOT NULL,
    ` + "`week_start`" + `  CHAR(10)        NOT NULL,
    ` + "`body`" + `        MEDIUMTEXT      NOT NULL,
    ` + "`source`" + `      VARCHAR(16)     NOT NULL DEFAULT 'local',
    ` + "`updated_at`" + `  BIGINT UNSIGNED NOT NULL,
    PRIMARY KEY (` + "`id`" + `),
    UNIQUE KEY ` + "`uk_baby_week`" + ` (` + "`baby_id`" + `, ` + "`week_start`" + `)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='RD005 F16 AI 周记';
`

const createTreeDDL = `
CREATE TABLE IF NOT EXISTS ` + "`family_tree_node`" + ` (
    ` + "`id`" + `          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    ` + "`journal_id`" + `  BIGINT UNSIGNED NOT NULL,
    ` + "`parent_id`" + `   BIGINT UNSIGNED NOT NULL DEFAULT 0,
    ` + "`name`" + `        VARCHAR(64)     NOT NULL,
    ` + "`relation`" + `    VARCHAR(32)     NOT NULL DEFAULT '',
    ` + "`photo_key`" + `   VARCHAR(512)    NOT NULL DEFAULT '',
    ` + "`back_text`" + `   VARCHAR(512)    NOT NULL DEFAULT '',
    ` + "`created_at`" + `  BIGINT UNSIGNED NOT NULL,
    PRIMARY KEY (` + "`id`" + `),
    KEY ` + "`idx_journal`" + ` (` + "`journal_id`" + `, ` + "`parent_id`" + `)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='RD005 F17 家族树';
`

const createPhysicalDDL = `
CREATE TABLE IF NOT EXISTS ` + "`physical_item`" + ` (
    ` + "`id`" + `           BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    ` + "`baby_id`" + `      BIGINT UNSIGNED NOT NULL,
    ` + "`user_id`" + `      BIGINT UNSIGNED NOT NULL,
    ` + "`kind`" + `         VARCHAR(32)     NOT NULL,
    ` + "`title`" + `        VARCHAR(64)     NOT NULL,
    ` + "`note`" + `         VARCHAR(512)    NOT NULL DEFAULT '',
    ` + "`storage_key`" + `  VARCHAR(512)    NOT NULL DEFAULT '',
    ` + "`sha256`" + `       CHAR(64)        NOT NULL DEFAULT '',
    ` + "`created_at`" + `   BIGINT UNSIGNED NOT NULL,
    PRIMARY KEY (` + "`id`" + `),
    KEY ` + "`idx_baby`" + ` (` + "`baby_id`" + `, ` + "`created_at`" + `)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='RD005 F18 实体物';
`

type WeeklyRow struct {
	BabyID    uint64
	WeekStart string
	Body      string
	Source    string
	UpdatedAt uint64
}

type TreeNode struct {
	ID        uint64
	JournalID uint64
	ParentID  uint64
	Name      string
	Relation  string
	PhotoKey  string
	BackText  string
}

type PhysicalRow struct {
	ID         uint64
	BabyID     uint64
	UserID     uint64
	Kind       string
	Title      string
	Note       string
	StorageKey string
	SHA256     string
	CreatedAt  uint64
}

type ExploreRepo interface {
	CreateTable() error
	UpsertWeekly(row WeeklyRow) error
	GetWeekly(babyID uint64, week string) (*WeeklyRow, error)
	InsertNode(n *TreeNode, now uint64) (uint64, error)
	ListNodes(journalID uint64) ([]TreeNode, error)
	InsertPhysical(row *PhysicalRow) error
	ListPhysical(babyID uint64) ([]PhysicalRow, error)
}

type ExploreRepoSql struct{ db *sql.DB }

func NewExploreRepoSql(db *sql.DB) *ExploreRepoSql { return &ExploreRepoSql{db: db} }

func (r *ExploreRepoSql) ok() bool { return r != nil && r.db != nil }

func (r *ExploreRepoSql) CreateTable() error {
	if !r.ok() {
		return fmt.Errorf("explore repo db nil")
	}
	for _, ddl := range []string{createWeeklyDDL, createTreeDDL, createPhysicalDDL} {
		if _, err := r.db.Exec(ddl); err != nil {
			return err
		}
	}
	return nil
}

func (r *ExploreRepoSql) UpsertWeekly(row WeeklyRow) error {
	_, err := r.db.Exec(
		"INSERT INTO `ai_weekly` (`baby_id`,`week_start`,`body`,`source`,`updated_at`) VALUES (?,?,?,?,?) ON DUPLICATE KEY UPDATE `body`=VALUES(`body`), `source`=VALUES(`source`), `updated_at`=VALUES(`updated_at`)",
		row.BabyID, row.WeekStart, row.Body, row.Source, row.UpdatedAt,
	)
	return err
}

func (r *ExploreRepoSql) GetWeekly(babyID uint64, week string) (*WeeklyRow, error) {
	var row WeeklyRow
	err := r.db.QueryRow(
		"SELECT `baby_id`,`week_start`,`body`,`source`,`updated_at` FROM `ai_weekly` WHERE `baby_id`=? AND `week_start`=?",
		babyID, week,
	).Scan(&row.BabyID, &row.WeekStart, &row.Body, &row.Source, &row.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *ExploreRepoSql) InsertNode(n *TreeNode, now uint64) (uint64, error) {
	res, err := r.db.Exec(
		"INSERT INTO `family_tree_node` (`journal_id`,`parent_id`,`name`,`relation`,`photo_key`,`back_text`,`created_at`) VALUES (?,?,?,?,?,?,?)",
		n.JournalID, n.ParentID, n.Name, n.Relation, n.PhotoKey, n.BackText, now,
	)
	if err != nil {
		return 0, err
	}
	id, _ := res.LastInsertId()
	return uint64(id), nil
}

func (r *ExploreRepoSql) ListNodes(journalID uint64) ([]TreeNode, error) {
	rows, err := r.db.Query(
		"SELECT `id`,`journal_id`,`parent_id`,`name`,`relation`,`photo_key`,`back_text` FROM `family_tree_node` WHERE `journal_id`=? ORDER BY `id`",
		journalID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []TreeNode
	for rows.Next() {
		var n TreeNode
		if err := rows.Scan(&n.ID, &n.JournalID, &n.ParentID, &n.Name, &n.Relation, &n.PhotoKey, &n.BackText); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

func (r *ExploreRepoSql) InsertPhysical(row *PhysicalRow) error {
	res, err := r.db.Exec(
		"INSERT INTO `physical_item` (`baby_id`,`user_id`,`kind`,`title`,`note`,`storage_key`,`sha256`,`created_at`) VALUES (?,?,?,?,?,?,?,?)",
		row.BabyID, row.UserID, row.Kind, row.Title, row.Note, row.StorageKey, row.SHA256, row.CreatedAt,
	)
	if err != nil {
		return err
	}
	id, _ := res.LastInsertId()
	row.ID = uint64(id)
	return nil
}

func (r *ExploreRepoSql) ListPhysical(babyID uint64) ([]PhysicalRow, error) {
	rows, err := r.db.Query(
		"SELECT `id`,`baby_id`,`user_id`,`kind`,`title`,`note`,`storage_key`,`sha256`,`created_at` FROM `physical_item` WHERE `baby_id`=? ORDER BY `created_at` DESC",
		babyID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PhysicalRow
	for rows.Next() {
		var p PhysicalRow
		if err := rows.Scan(&p.ID, &p.BabyID, &p.UserID, &p.Kind, &p.Title, &p.Note, &p.StorageKey, &p.SHA256, &p.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}
