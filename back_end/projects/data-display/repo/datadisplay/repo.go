package datadisplay

import (
	"database/sql"
	"fmt"
	"time"
)

const DatasetTable = "dd_dataset"

func CreateDatasetTableDDL() string {
	return `
CREATE TABLE IF NOT EXISTS ` + "`dd_dataset`" + ` (
    ` + "`id`" + `              BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    ` + "`name`" + `            VARCHAR(120) NOT NULL,
    ` + "`source_format`" + `   VARCHAR(16) NOT NULL,
    ` + "`file_name`" + `       VARCHAR(255) NOT NULL DEFAULT '',
    ` + "`row_count`" + `       INT UNSIGNED NOT NULL DEFAULT 0,
    ` + "`col_count`" + `       INT UNSIGNED NOT NULL DEFAULT 0,
    ` + "`columns_json`" + `    TEXT NOT NULL,
    ` + "`data_path`" + `       VARCHAR(255) NOT NULL,
    ` + "`status`" + `          TINYINT UNSIGNED NOT NULL DEFAULT 1,
    ` + "`deleted_at`" + `      BIGINT UNSIGNED NOT NULL DEFAULT 0,
    ` + "`created_at`" + `      BIGINT UNSIGNED NOT NULL,
    ` + "`updated_at`" + `      BIGINT UNSIGNED NOT NULL,
    PRIMARY KEY (` + "`id`" + `),
    KEY ` + "`idx_status`" + ` (` + "`deleted_at`" + `, ` + "`created_at`" + `)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb3 COMMENT='RD023 file data display dataset';
`
}

type Dataset struct {
	ID           uint64
	Name         string
	SourceFormat string
	FileName     string
	RowCount     uint32
	ColCount     uint32
	ColumnsJSON  string
	DataPath     string
	CreatedAt    uint64
	UpdatedAt    uint64
}

type Repo interface {
	CreateTable() error
	Insert(d *Dataset) (uint64, error)
	UpdateMeta(d *Dataset) error
	Get(id uint64) (*Dataset, error)
	List() ([]*Dataset, error)
	SoftDelete(id uint64) error
	FindByName(name string) (*Dataset, error)
}

type SqlRepo struct {
	db *sql.DB
}

func NewSqlRepo(db *sql.DB) *SqlRepo { return &SqlRepo{db: db} }

func (r *SqlRepo) ok() bool { return r != nil && r.db != nil }

func nowMS() uint64 { return uint64(time.Now().UnixMilli()) }

func (r *SqlRepo) CreateTable() error {
	if !r.ok() {
		return fmt.Errorf("datadisplay repo db nil")
	}
	_, err := r.db.Exec(CreateDatasetTableDDL())
	return err
}

func (r *SqlRepo) Insert(d *Dataset) (uint64, error) {
	if !r.ok() {
		return 0, fmt.Errorf("datadisplay repo db nil")
	}
	ts := nowMS()
	res, err := r.db.Exec(`INSERT INTO dd_dataset(name,source_format,file_name,row_count,col_count,columns_json,data_path,status,deleted_at,created_at,updated_at)
		VALUES(?,?,?,?,?,?,?,1,0,?,?)`,
		d.Name, d.SourceFormat, d.FileName, d.RowCount, d.ColCount, d.ColumnsJSON, d.DataPath, ts, ts)
	if err != nil {
		return 0, err
	}
	id, _ := res.LastInsertId()
	return uint64(id), nil
}

func (r *SqlRepo) UpdateMeta(d *Dataset) error {
	if !r.ok() {
		return fmt.Errorf("datadisplay repo db nil")
	}
	_, err := r.db.Exec(`UPDATE dd_dataset SET name=?, row_count=?, col_count=?, columns_json=?, data_path=?, updated_at=? WHERE id=? AND deleted_at=0`,
		d.Name, d.RowCount, d.ColCount, d.ColumnsJSON, d.DataPath, nowMS(), d.ID)
	return err
}

func scanDS(s interface{ Scan(dest ...any) error }) (*Dataset, error) {
	var d Dataset
	err := s.Scan(&d.ID, &d.Name, &d.SourceFormat, &d.FileName, &d.RowCount, &d.ColCount,
		&d.ColumnsJSON, &d.DataPath, &d.CreatedAt, &d.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &d, nil
}

const cols = `id,name,source_format,file_name,row_count,col_count,columns_json,data_path,created_at,updated_at`

func (r *SqlRepo) Get(id uint64) (*Dataset, error) {
	if !r.ok() {
		return nil, fmt.Errorf("datadisplay repo db nil")
	}
	row := r.db.QueryRow(`SELECT `+cols+` FROM dd_dataset WHERE id=? AND status=1 AND deleted_at=0`, id)
	d, err := scanDS(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return d, err
}

func (r *SqlRepo) List() ([]*Dataset, error) {
	if !r.ok() {
		return nil, fmt.Errorf("datadisplay repo db nil")
	}
	rows, err := r.db.Query(`SELECT ` + cols + ` FROM dd_dataset WHERE status=1 AND deleted_at=0 ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Dataset
	for rows.Next() {
		d, err := scanDS(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func (r *SqlRepo) SoftDelete(id uint64) error {
	if !r.ok() {
		return fmt.Errorf("datadisplay repo db nil")
	}
	ts := nowMS()
	_, err := r.db.Exec(`UPDATE dd_dataset SET status=0, deleted_at=?, updated_at=? WHERE id=? AND deleted_at=0`, ts, ts, id)
	return err
}

func (r *SqlRepo) FindByName(name string) (*Dataset, error) {
	if !r.ok() {
		return nil, fmt.Errorf("datadisplay repo db nil")
	}
	row := r.db.QueryRow(`SELECT `+cols+` FROM dd_dataset WHERE name=? AND status=1 AND deleted_at=0 LIMIT 1`, name)
	d, err := scanDS(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return d, err
}
