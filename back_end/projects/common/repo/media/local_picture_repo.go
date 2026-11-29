package media

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/glstr/futty_golang/back_end/infra/sqlkit"
)

const (
	LocalPictureTableName = "local_picture_metadata"
)

type LocalPictureInfo struct {
	ID          uint64  `json:"id"            sql_tag:"id"`
	Filename    string  `json:"filename"      sql_tag:"filename"`
	Ext         string  `json:"ext"           sql_tag:"ext"`
	MimeType    string  `json:"mime_type"     sql_tag:"mime_type"`
	SizeBytes   uint64  `json:"size_bytes"    sql_tag:"size_bytes"`
	Width       uint    `json:"width"         sql_tag:"width"`
	Height      uint    `json:"height"        sql_tag:"height"`
	MD5         string  `json:"md5"           sql_tag:"md5"`
	FilePath    string  `json:"file_path"     sql_tag:"file_path"`
	FilePathAbs string  `json:"file_path_abs" sql_tag:"file_path_abs"`
	AccessURL   string  `json:"access_url"    sql_tag:"access_url"`
	AddressInfo string  `json:"address_info"  sql_tag:"address_info"`
	Latitude    float64 `json:"latitude"      sql_tag:"latitude"`
	Longitude   float64 `json:"longitude"     sql_tag:"longitude"`
	Status      uint8   `json:"status"        sql_tag:"status"`
	MtimeMs     uint64  `json:"mtime_ms"      sql_tag:"mtime_ms"`
	CreatedAt   uint64  `json:"created_at"    sql_tag:"created_at"`
	UpdatedAt   uint64  `json:"updated_at"    sql_tag:"updated_at"`
	Remark      string  `json:"remark"        sql_tag:"remark"`
}

const createLocalPictureTableDDL = `
CREATE TABLE IF NOT EXISTS ` + "`" + LocalPictureTableName + "`" + ` (
    ` + "`id`" + `              BIGINT UNSIGNED  NOT NULL AUTO_INCREMENT  COMMENT '主键自增 ID',
    ` + "`filename`" + `        VARCHAR(512)     NOT NULL                 COMMENT '文件名（不含路径）',
    ` + "`ext`" + `             VARCHAR(32)      DEFAULT NULL             COMMENT '扩展名（小写、不带点）',
    ` + "`mime_type`" + `       VARCHAR(128)     DEFAULT NULL             COMMENT 'MIME type',
    ` + "`size_bytes`" + `      BIGINT UNSIGNED  DEFAULT NULL             COMMENT '文件大小（字节）',
    ` + "`width`" + `           INT UNSIGNED     DEFAULT NULL             COMMENT '图片像素宽',
    ` + "`height`" + `          INT UNSIGNED     DEFAULT NULL             COMMENT '图片像素高',
    ` + "`md5`" + `             CHAR(32)         DEFAULT NULL             COMMENT '文件 MD5 十六进制小写（32 位）',
    ` + "`file_path`" + `       VARCHAR(2048)    NOT NULL                 COMMENT '相对项目根路径（唯一键）',
    ` + "`file_path_abs`" + `   VARCHAR(4096)    DEFAULT NULL             COMMENT '导入时的绝对路径',
    ` + "`access_url`" + `      VARCHAR(2048)    DEFAULT NULL             COMMENT '约定访问地址 /static/picture/<filename>',
    ` + "`address_info`" + `    VARCHAR(1024)    DEFAULT NULL             COMMENT '【预留】地址信息',
    ` + "`latitude`" + `        DECIMAL(10,6)    DEFAULT NULL             COMMENT '【预留】纬度',
    ` + "`longitude`" + `       DECIMAL(10,6)    DEFAULT NULL             COMMENT '【预留】经度',
    ` + "`status`" + `          TINYINT UNSIGNED NOT NULL DEFAULT 1       COMMENT '1=可用 0=软删除',
    ` + "`mtime_ms`" + `        BIGINT UNSIGNED  DEFAULT NULL             COMMENT '文件最后修改时间（unix ms）',
    ` + "`created_at`" + `      BIGINT UNSIGNED  NOT NULL                 COMMENT '首次入库时间（unix ms）',
    ` + "`updated_at`" + `      BIGINT UNSIGNED  NOT NULL                 COMMENT '最后更新时间（unix ms）',
    ` + "`remark`" + `          VARCHAR(2048)    DEFAULT NULL             COMMENT '备注',
    PRIMARY KEY (` + "`id`" + `),
    UNIQUE KEY ` + "`uk_file_path`" + ` (` + "`file_path`" + `(768)),
    KEY ` + "`idx_md5`" + `      (` + "`md5`" + `),
    KEY ` + "`idx_filename`" + ` (` + "`filename`" + `(64)),
    KEY ` + "`idx_ext`" + `      (` + "`ext`" + `),
    KEY ` + "`idx_status_mtime`" + ` (` + "`status`" + `, ` + "`mtime_ms`" + `),
    KEY ` + "`idx_created`" + `  (` + "`created_at`" + `)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb3 COMMENT='RD004 本地图片素材元信息';
`

type LocalPictureRepo interface {
	CreateTable() error
	Upsert(pics []*LocalPictureInfo) (inserted int64, updated int64, err error)
	GetByFilePath(relPath string) (*LocalPictureInfo, error)
	List(condition map[string]interface{}, keyword string, ext string, orderBy string, page int, pageSize int) ([]*LocalPictureInfo, error)
	Count(condition map[string]interface{}, keyword string, ext string) (int64, error)
}

type LocalPictureRepoSql struct {
	db *sql.DB
}

func (r *LocalPictureRepoSql) ok() bool {
	return r != nil && r.db != nil
}

func NewLocalPictureRepoSql(db *sql.DB) *LocalPictureRepoSql {
	return &LocalPictureRepoSql{db: db}
}

func (r *LocalPictureRepoSql) CreateTable() error {
	if !r.ok() {
		return sql.ErrNoRows
	}
	_, err := r.db.Exec(createLocalPictureTableDDL)
	return err
}

func (r *LocalPictureRepoSql) Upsert(pics []*LocalPictureInfo) (int64, int64, error) {
	if len(pics) == 0 {
		return 0, 0, nil
	}
	if !r.ok() {
		return 0, 0, sql.ErrNoRows
	}
	cols := []string{
		"filename", "ext", "mime_type", "size_bytes", "width", "height", "md5",
		"file_path", "file_path_abs", "access_url", "address_info", "latitude", "longitude",
		"status", "mtime_ms", "created_at", "updated_at", "remark",
	}
	updateCols := []string{
		"filename", "ext", "mime_type", "size_bytes", "width", "height", "md5",
		"file_path_abs", "access_url", "mtime_ms", "updated_at", "remark",
	}
	dupStmt := make([]string, 0, len(updateCols))
	for _, c := range updateCols {
		dupStmt = append(dupStmt, fmt.Sprintf("`%s` = VALUES(`%s`)", c, c))
	}
	sqlStr := fmt.Sprintf(
		"INSERT INTO `%s` (`%s`) VALUES %s ON DUPLICATE KEY UPDATE %s",
		LocalPictureTableName,
		strings.Join(cols, "`,`"),
		sqlkit.BuildInsertPlaceholders(len(cols)),
		strings.Join(dupStmt, ","),
	)

	var inserted, updated int64
	const batchSize = 100
	for i := 0; i < len(pics); i += batchSize {
		end := i + batchSize
		if end > len(pics) {
			end = len(pics)
		}
		batch := pics[i:end]
		var totalVals []interface{}
		var rowPhs []string
		for _, p := range batch {
			rowPhs = append(rowPhs, "("+sqlkit.BuildInsertPlaceholders(len(cols))+")")
			var lat interface{}
			if p.Latitude == 0 {
				lat = nil
			} else {
				lat = p.Latitude
			}
			var lng interface{}
			if p.Longitude == 0 {
				lng = nil
			} else {
				lng = p.Longitude
			}
			totalVals = append(totalVals,
				p.Filename, sqlkit.ToNullIfEmpty(p.Ext), sqlkit.ToNullIfEmpty(p.MimeType),
				sqlkit.NilIfZero(p.SizeBytes), sqlkit.NilIfZeroU(p.Width), sqlkit.NilIfZeroU(p.Height), sqlkit.ToNullIfEmpty(p.MD5),
				p.FilePath, sqlkit.ToNullIfEmpty(p.FilePathAbs), sqlkit.ToNullIfEmpty(p.AccessURL), sqlkit.ToNullIfEmpty(p.AddressInfo),
				lat, lng,
				p.Status, sqlkit.NilIfZero(p.MtimeMs), p.CreatedAt, p.UpdatedAt, sqlkit.ToNullIfEmpty(p.Remark),
			)
		}
		batchSql := fmt.Sprintf(
			"INSERT INTO `%s` (`%s`) VALUES %s ON DUPLICATE KEY UPDATE %s",
			LocalPictureTableName,
			strings.Join(cols, "`,`"),
			strings.Join(rowPhs, ","),
			strings.Join(dupStmt, ","),
		)
		_ = sqlStr
		res, err := r.db.Exec(batchSql, totalVals...)
		if err != nil {
			return inserted, updated, err
		}
		ra, _ := res.RowsAffected()
		ins, upd := classifyRows(ra, int64(len(batch)))
		inserted += ins
		updated += upd
	}
	return inserted, updated, nil
}

func classifyRows(affected int64, batchLen int64) (inserted int64, updated int64) {
	if affected == batchLen {
		return batchLen, 0
	}
	if affected == 0 {
		return 0, 0
	}
	if affected > batchLen {
		updated = affected - batchLen
		inserted = batchLen - updated
		if inserted < 0 {
			inserted = 0
		}
		return inserted, updated
	}
	return affected, 0
}

func (r *LocalPictureRepoSql) GetByFilePath(relPath string) (*LocalPictureInfo, error) {
	if !r.ok() {
		return nil, sql.ErrNoRows
	}
	cond := map[string]interface{}{"file_path": relPath}
	list, err := r.List(cond, "", "", "id_asc", 1, 1)
	if err != nil {
		return nil, err
	}
	if len(list) == 0 {
		return nil, nil
	}
	return list[0], nil
}

func orderByClause(orderBy string) string {
	switch orderBy {
	case "id_asc":
		return " ORDER BY id ASC"
	case "id_desc":
		return " ORDER BY id DESC"
	case "mtime_asc":
		return " ORDER BY mtime_ms ASC"
	case "size_asc":
		return " ORDER BY size_bytes ASC"
	case "size_desc":
		return " ORDER BY size_bytes DESC"
	case "created_at_asc":
		return " ORDER BY created_at ASC"
	case "created_at_desc":
		return " ORDER BY created_at DESC"
	default:
		return " ORDER BY mtime_ms DESC"
	}
}

func (r *LocalPictureRepoSql) List(condition map[string]interface{}, keyword string, ext string, orderBy string, page int, pageSize int) ([]*LocalPictureInfo, error) {
	if !r.ok() {
		return nil, sql.ErrNoRows
	}
	var (
		where []string
		vals  []interface{}
	)
	for k, v := range condition {
		where = append(where, fmt.Sprintf("`%s` = ?", k))
		vals = append(vals, v)
	}
	if keyword != "" {
		where = append(where, "filename LIKE ?")
		vals = append(vals, "%"+keyword+"%")
	}
	if ext != "" {
		where = append(where, "ext = ?")
		vals = append(vals, strings.ToLower(ext))
	}

	var cols []string
	dummy := &LocalPictureInfo{}
	tagOrder, err := sqlkit.StructTagFieldOrder(dummy)
	if err != nil {
		return nil, err
	}
	for _, t := range tagOrder {
		cols = append(cols, "`"+t+"`")
	}
	orderStr := orderByClause(orderBy)
	var whereStr string
	if len(where) > 0 {
		whereStr = " WHERE " + strings.Join(where, " AND ")
	}
	limitOffset := (page - 1) * pageSize
	sqlStr := fmt.Sprintf(
		"SELECT %s FROM `%s`%s%s LIMIT %d, %d",
		strings.Join(cols, ","), LocalPictureTableName, whereStr, orderStr, limitOffset, pageSize,
	)
	rows, err := r.db.Query(sqlStr, vals...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []*LocalPictureInfo
	colNames, _ := rows.Columns()
	colNameToIndex := make(map[string]int, len(colNames))
	for i, c := range colNames {
		colNameToIndex[c] = i
	}
	for rows.Next() {
		var p LocalPictureInfo
		tagToPtr, order := sqlkit.StructTagNullablePointers(&p)
		ptArr := make([]interface{}, len(colNames))
		filled := make([]bool, len(colNames))
		for _, tag := range order {
			idx, ok := colNameToIndex[tag]
			if !ok {
				continue
			}
			ptArr[idx] = tagToPtr[tag]
			filled[idx] = true
		}
		for i := range ptArr {
			if !filled[i] {
				var tmp interface{}
				ptArr[i] = &tmp
			}
		}
		if err := rows.Scan(ptArr...); err != nil {
			return nil, err
		}
		results = append(results, &p)
	}
	return results, nil
}

func (r *LocalPictureRepoSql) Count(condition map[string]interface{}, keyword string, ext string) (int64, error) {
	if !r.ok() {
		return 0, sql.ErrNoRows
	}
	var (
		where []string
		vals  []interface{}
	)
	for k, v := range condition {
		where = append(where, fmt.Sprintf("`%s` = ?", k))
		vals = append(vals, v)
	}
	if keyword != "" {
		where = append(where, "filename LIKE ?")
		vals = append(vals, "%"+keyword+"%")
	}
	if ext != "" {
		where = append(where, "ext = ?")
		vals = append(vals, strings.ToLower(ext))
	}
	var whereStr string
	if len(where) > 0 {
		whereStr = " WHERE " + strings.Join(where, " AND ")
	}
	sqlStr := fmt.Sprintf("SELECT COUNT(1) FROM `%s`%s", LocalPictureTableName, whereStr)
	var total int64
	err := r.db.QueryRow(sqlStr, vals...).Scan(&total)
	return total, err
}

func CreateLocalPictureTableDDL() string { return createLocalPictureTableDDL }
