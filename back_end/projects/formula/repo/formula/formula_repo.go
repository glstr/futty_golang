package formula

import (
	"database/sql"
	"fmt"
)

const (
	VisibilityPrivate = uint8(0)
	VisibilityPublic  = uint8(1)
)

const WallFormulaTableName = "wall_formula"

type Formula struct {
	ID           uint64
	OwnerUserID  uint64
	Title        string
	Expression   string
	Note         string
	OutputVar    string
	Visibility   uint8
	RelationJSON string
	CreatedAt    uint64
	UpdatedAt    uint64
	DeletedAt    uint64
}

type FormulaRepo interface {
	CreateTable() error
	Insert(f *Formula) (uint64, error)
	Save(f *Formula) error
	Get(id uint64) (*Formula, error)
	ListAll() ([]*Formula, error)
	SoftDelete(id, now uint64) error
}

const createWallFormulaTableDDL = `
CREATE TABLE IF NOT EXISTS ` + "`wall_formula`" + ` (
    ` + "`id`" + `              BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    ` + "`owner_user_id`" + `   BIGINT UNSIGNED NOT NULL,
    ` + "`title`" + `           VARCHAR(80) NOT NULL,
    ` + "`expression`" + `      MEDIUMTEXT NOT NULL,
    ` + "`note`" + `            VARCHAR(500) NOT NULL DEFAULT '',
    ` + "`output_var`" + `      VARCHAR(64) NOT NULL,
    ` + "`visibility`" + `      TINYINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '0private 1public',
    ` + "`relation_json`" + `   JSON NOT NULL,
    ` + "`created_at`" + `      BIGINT UNSIGNED NOT NULL,
    ` + "`updated_at`" + `      BIGINT UNSIGNED NOT NULL,
    ` + "`deleted_at`" + `      BIGINT UNSIGNED NOT NULL DEFAULT 0,
    PRIMARY KEY (` + "`id`" + `),
    KEY ` + "`idx_owner_updated`" + ` (` + "`owner_user_id`" + `, ` + "`updated_at`" + `),
    KEY ` + "`idx_public_updated`" + ` (` + "`visibility`" + `, ` + "`updated_at`" + `)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='RD010 作品墙公式';
`

func CreateWallFormulaTableDDL() string { return createWallFormulaTableDDL }

type FormulaRepoSql struct {
	db *sql.DB
}

func NewFormulaRepoSql(db *sql.DB) *FormulaRepoSql {
	return &FormulaRepoSql{db: db}
}

func (r *FormulaRepoSql) ok() bool { return r != nil && r.db != nil }

func (r *FormulaRepoSql) CreateTable() error {
	if !r.ok() {
		return fmt.Errorf("formula repo db nil")
	}
	if _, err := r.db.Exec(createWallFormulaTableDDL); err != nil {
		return err
	}
	// 存量库从 VARCHAR(512) 扩到 MEDIUMTEXT，便于多公式组
	_, _ = r.db.Exec("ALTER TABLE `wall_formula` MODIFY COLUMN `expression` MEDIUMTEXT NOT NULL")
	return nil
}

func (r *FormulaRepoSql) Insert(f *Formula) (uint64, error) {
	if !r.ok() {
		return 0, fmt.Errorf("formula repo db nil")
	}
	res, err := r.db.Exec(
		`INSERT INTO wall_formula (owner_user_id, title, expression, note, output_var, visibility, relation_json, created_at, updated_at, deleted_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, 0)`,
		f.OwnerUserID, f.Title, f.Expression, f.Note, f.OutputVar, f.Visibility, f.RelationJSON, f.CreatedAt, f.UpdatedAt,
	)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	return uint64(id), nil
}

func (r *FormulaRepoSql) Save(f *Formula) error {
	if !r.ok() {
		return fmt.Errorf("formula repo db nil")
	}
	_, err := r.db.Exec(
		`UPDATE wall_formula SET title=?, expression=?, note=?, output_var=?, visibility=?, relation_json=?, updated_at=?
		 WHERE id=? AND deleted_at=0`,
		f.Title, f.Expression, f.Note, f.OutputVar, f.Visibility, f.RelationJSON, f.UpdatedAt, f.ID,
	)
	return err
}

func scanFormula(row interface{ Scan(dest ...any) error }) (*Formula, error) {
	f := &Formula{}
	err := row.Scan(
		&f.ID, &f.OwnerUserID, &f.Title, &f.Expression, &f.Note, &f.OutputVar,
		&f.Visibility, &f.RelationJSON, &f.CreatedAt, &f.UpdatedAt, &f.DeletedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return f, nil
}

const formulaSelectCols = `id, owner_user_id, title, expression, note, output_var, visibility, CAST(relation_json AS CHAR), created_at, updated_at, deleted_at`

func (r *FormulaRepoSql) Get(id uint64) (*Formula, error) {
	if !r.ok() {
		return nil, fmt.Errorf("formula repo db nil")
	}
	row := r.db.QueryRow(
		`SELECT `+formulaSelectCols+` FROM wall_formula WHERE id=? AND deleted_at=0`,
		id,
	)
	return scanFormula(row)
}

func (r *FormulaRepoSql) ListAll() ([]*Formula, error) {
	if !r.ok() {
		return nil, fmt.Errorf("formula repo db nil")
	}
	rows, err := r.db.Query(
		`SELECT `+formulaSelectCols+` FROM wall_formula
		 WHERE deleted_at=0
		 ORDER BY updated_at DESC, id DESC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*Formula, 0)
	for rows.Next() {
		f, serr := scanFormula(rows)
		if serr != nil {
			return nil, serr
		}
		if f != nil {
			out = append(out, f)
		}
	}
	return out, rows.Err()
}

func (r *FormulaRepoSql) SoftDelete(id, now uint64) error {
	if !r.ok() {
		return fmt.Errorf("formula repo db nil")
	}
	res, err := r.db.Exec(
		`UPDATE wall_formula SET deleted_at=?, updated_at=? WHERE id=? AND deleted_at=0`,
		now, now, id,
	)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}
