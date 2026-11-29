package identity

import (
	"database/sql"
	"fmt"
	"github.com/glstr/futty_golang/back_end/infra/sqlkit"
	"strings"

	"github.com/go-sql-driver/mysql"
)

const (
	BabyProfileTableName = "baby_profile"
)

type BabyProfile struct {
	ID            uint64  `json:"id"               sql_tag:"id"`
	JournalID     uint64  `json:"journal_id"       sql_tag:"journal_id"`
	OwnerUserID   uint64  `json:"owner_user_id"    sql_tag:"owner_user_id"`
	Name          string  `json:"name"             sql_tag:"name"`
	Nickname      string  `json:"nickname"         sql_tag:"nickname"`
	Gender        uint8   `json:"gender"           sql_tag:"gender"`
	BirthDate     string  `json:"birth_date"       sql_tag:"birth_date"`
	BirthTime     string  `json:"birth_time"       sql_tag:"birth_time"`
	AvatarMediaID uint64  `json:"avatar_media_id"  sql_tag:"avatar_media_id"`
	ZodiacSign    string  `json:"zodiac_sign"      sql_tag:"zodiac_sign"`
	Constellation string  `json:"constellation"    sql_tag:"constellation"`
	BirthWeightG  uint32  `json:"birth_weight_g"   sql_tag:"birth_weight_g"`
	BirthHeightCm float64 `json:"birth_height_cm"  sql_tag:"birth_height_cm"`
	BirthPlace    string  `json:"birth_place"      sql_tag:"birth_place"`
	Status        uint8   `json:"status"           sql_tag:"status"`
	CreatedAt     uint64  `json:"created_at"       sql_tag:"created_at"`
	UpdatedAt     uint64  `json:"updated_at"       sql_tag:"updated_at"`
	DeletedAt     uint64  `json:"deleted_at"       sql_tag:"deleted_at"`
}

const createBabyProfileTableDDL = `
CREATE TABLE IF NOT EXISTS ` + "`" + BabyProfileTableName + "`" + ` (
    ` + "`id`" + `              BIGINT UNSIGNED   NOT NULL AUTO_INCREMENT  COMMENT '主键自增 ID',
    ` + "`journal_id`" + `      BIGINT UNSIGNED   NOT NULL DEFAULT 0       COMMENT '所属手账 journal.id',
    ` + "`owner_user_id`" + ` BIGINT UNSIGNED   NOT NULL                 COMMENT '主账号用户 ID',
    ` + "`name`" + `            VARCHAR(64)       NOT NULL                 COMMENT '大名',
    ` + "`nickname`" + `        VARCHAR(64)       DEFAULT NULL             COMMENT '小名',
    ` + "`gender`" + `          TINYINT UNSIGNED  NOT NULL DEFAULT 3       COMMENT '1=男 2=女 3=保密',
    ` + "`birth_date`" + `      DATE              NOT NULL                 COMMENT '公历生日 YYYY-MM-DD',
    ` + "`birth_time`" + `      TIME              DEFAULT NULL             COMMENT '精确到分 HH:mm',
    ` + "`avatar_media_id`" + ` BIGINT UNSIGNED   DEFAULT NULL             COMMENT '头像关联 record_media.id (可空)',
    ` + "`zodiac_sign`" + `     VARCHAR(16)       DEFAULT NULL             COMMENT '生肖（冗余，代码按 birth_date 计算写入）',
    ` + "`constellation`" + `   VARCHAR(16)       DEFAULT NULL             COMMENT '星座（冗余，代码按 birth_date 计算写入）',
    ` + "`birth_weight_g`" + `  INT UNSIGNED      DEFAULT NULL             COMMENT '出生体重克',
    ` + "`birth_height_cm`" + ` DECIMAL(4,1)      DEFAULT NULL             COMMENT '出生身长厘米',
    ` + "`birth_place`" + `     VARCHAR(128)      DEFAULT NULL             COMMENT '出生地点',
    ` + "`status`" + `          TINYINT UNSIGNED  NOT NULL DEFAULT 1       COMMENT '1=正常 0=软删除',
    ` + "`created_at`" + `      BIGINT UNSIGNED   NOT NULL                 COMMENT '创建时间（unix ms）',
    ` + "`updated_at`" + `      BIGINT UNSIGNED   NOT NULL                 COMMENT '更新时间（unix ms）',
    ` + "`deleted_at`" + `      BIGINT UNSIGNED   NOT NULL DEFAULT 0       COMMENT '软删除时间（unix ms，0=未删）',
    PRIMARY KEY (` + "`id`" + `),
    UNIQUE KEY ` + "`uk_owner_name_birth`" + ` (` + "`owner_user_id`" + `, ` + "`name`" + `, ` + "`birth_date`" + `, ` + "`deleted_at`" + `),
    KEY ` + "`idx_owner`" + `      (` + "`owner_user_id`" + `, ` + "`status`" + `, ` + "`created_at`" + ` DESC)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb3 COMMENT='RD005 F01 宝宝档案 CRUD';
`

type BabyProfileRepo interface {
	CreateTable() error
	Insert(baby *BabyProfile) (uint64, error)
	Update(baby *BabyProfile, patch map[string]interface{}) error
	List(ownerUserID uint64) ([]*BabyProfile, error)
	ListByJournal(journalID uint64) ([]*BabyProfile, error)
	GetByID(id uint64) (*BabyProfile, error)
	DeleteByID(id uint64, ownerUserID uint64, nowMs uint64) (uint64, error)
	CountByJournal(journalID uint64) (uint64, error)
}

type BabyProfileRepoSql struct {
	db *sql.DB
}

func (r *BabyProfileRepoSql) ok() bool {
	return r != nil && r.db != nil
}

func NewBabyProfileRepoSql(db *sql.DB) *BabyProfileRepoSql {
	return &BabyProfileRepoSql{db: db}
}

func ignoreMySQL(err error, codes ...uint16) error {
	if err == nil {
		return nil
	}
	me, ok := err.(*mysql.MySQLError)
	if !ok {
		return err
	}
	for _, c := range codes {
		if me.Number == c {
			return nil
		}
	}
	return err
}

func (r *BabyProfileRepoSql) CreateTable() error {
	if !r.ok() {
		return sql.ErrNoRows
	}
	if _, err := r.db.Exec(createBabyProfileTableDDL); err != nil {
		return err
	}
	_, err := r.db.Exec("ALTER TABLE `" + BabyProfileTableName + "` ADD COLUMN `journal_id` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '所属手账 journal.id' AFTER `id`")
	if err = ignoreMySQL(err, 1060); err != nil {
		return err
	}
	_, err = r.db.Exec("ALTER TABLE `" + BabyProfileTableName + "` ADD KEY `idx_journal` (`journal_id`)")
	return ignoreMySQL(err, 1061)
}

func babyBabyInsertColsAndValues(baby *BabyProfile) ([]string, []interface{}) {
	cols := []string{
		"journal_id", "owner_user_id", "name", "nickname", "gender",
		"birth_date", "birth_time", "avatar_media_id",
		"zodiac_sign", "constellation", "birth_weight_g", "birth_height_cm", "birth_place",
		"status", "created_at", "updated_at", "deleted_at",
	}
	vals := []interface{}{
		baby.JournalID,
		baby.OwnerUserID,
		baby.Name,
		sqlkit.ToNullIfEmpty(baby.Nickname),
		baby.Gender,
		sqlkit.ToNullIfEmpty(baby.BirthDate),
		sqlkit.ToNullIfEmpty(baby.BirthTime),
		sqlkit.NilIfZero(baby.AvatarMediaID),
		sqlkit.ToNullIfEmpty(baby.ZodiacSign),
		sqlkit.ToNullIfEmpty(baby.Constellation),
		sqlkit.NilIfZeroU32(baby.BirthWeightG),
		sqlkit.NilIfZeroF(baby.BirthHeightCm),
		sqlkit.ToNullIfEmpty(baby.BirthPlace),
		baby.Status,
		baby.CreatedAt,
		baby.UpdatedAt,
		baby.DeletedAt,
	}
	return cols, vals
}

func (r *BabyProfileRepoSql) Insert(baby *BabyProfile) (uint64, error) {
	if !r.ok() {
		return 0, sql.ErrNoRows
	}
	cols, vals := babyBabyInsertColsAndValues(baby)
	ph := sqlkit.BuildInsertPlaceholders(len(cols))
	sqlStr := fmt.Sprintf(
		"INSERT INTO `%s` (`%s`) VALUES (%s)",
		BabyProfileTableName, strings.Join(cols, "`,`"), ph,
	)
	res, err := r.db.Exec(sqlStr, vals...)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	return uint64(id), nil
}

func (r *BabyProfileRepoSql) Update(baby *BabyProfile, patch map[string]interface{}) error {
	if !r.ok() {
		return sql.ErrNoRows
	}
	if baby.ID == 0 {
		return fmt.Errorf("baby id required")
	}
	if len(patch) == 0 {
		return nil
	}
	var (
		set  []string
		vals []interface{}
	)
	for col, val := range patch {
		set = append(set, fmt.Sprintf("`%s` = ?", col))
		vals = append(vals, val)
	}
	vals = append(vals, baby.ID)
	sqlStr := fmt.Sprintf(
		"UPDATE `%s` SET %s WHERE `id` = ? LIMIT 1",
		BabyProfileTableName, strings.Join(set, ","),
	)
	_, err := r.db.Exec(sqlStr, vals...)
	return err
}

func (r *BabyProfileRepoSql) List(ownerUserID uint64) ([]*BabyProfile, error) {
	return r.listBy("owner_user_id", ownerUserID)
}

func (r *BabyProfileRepoSql) ListByJournal(journalID uint64) ([]*BabyProfile, error) {
	return r.listBy("journal_id", journalID)
}

func (r *BabyProfileRepoSql) listBy(col string, id uint64) ([]*BabyProfile, error) {
	if col != "owner_user_id" && col != "journal_id" {
		return nil, fmt.Errorf("bad list column")
	}
	if !r.ok() {
		return nil, sql.ErrNoRows
	}
	dummy := &BabyProfile{}
	tagOrder, err := sqlkit.StructTagFieldOrder(dummy)
	if err != nil {
		return nil, err
	}
	var cols []string
	for _, t := range tagOrder {
		cols = append(cols, "`"+t+"`")
	}
	sqlStr := fmt.Sprintf(
		"SELECT %s FROM `%s` WHERE `"+col+"` = ? AND `status` = 1 AND `deleted_at` = 0 ORDER BY `created_at` DESC",
		strings.Join(cols, ","), BabyProfileTableName,
	)
	rows, err := r.db.Query(sqlStr, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var results []*BabyProfile
	colNames, _ := rows.Columns()
	colIdx := make(map[string]int, len(colNames))
	for i, c := range colNames {
		colIdx[c] = i
	}
	for rows.Next() {
		var p BabyProfile
		tagToPtr, order := sqlkit.StructTagNullablePointers(&p)
		ptArr := make([]interface{}, len(colNames))
		filled := make([]bool, len(colNames))
		for _, tag := range order {
			if i, ok := colIdx[tag]; ok {
				ptArr[i] = tagToPtr[tag]
				filled[i] = true
			}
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

func (r *BabyProfileRepoSql) GetByID(id uint64) (*BabyProfile, error) {
	if !r.ok() {
		return nil, sql.ErrNoRows
	}
	dummy := &BabyProfile{}
	tagOrder, err := sqlkit.StructTagFieldOrder(dummy)
	if err != nil {
		return nil, err
	}
	var cols []string
	for _, t := range tagOrder {
		cols = append(cols, "`"+t+"`")
	}
	sqlStr := fmt.Sprintf(
		"SELECT %s FROM `%s` WHERE `id` = ? AND `status` = 1 AND `deleted_at` = 0 LIMIT 1",
		strings.Join(cols, ","), BabyProfileTableName,
	)
	row := r.db.QueryRow(sqlStr, id)
	var p BabyProfile
	tagToPtr, order := sqlkit.StructTagNullablePointers(&p)
	dummyCols := cols
	_ = dummyCols
	ptArr := make([]interface{}, len(cols))
	colIdx := make(map[string]int)
	for i, t := range tagOrder {
		colIdx[t] = i
	}
	filled := make([]bool, len(cols))
	for _, tag := range order {
		if i, ok := colIdx[tag]; ok {
			ptArr[i] = tagToPtr[tag]
			filled[i] = true
		}
	}
	for i := range ptArr {
		if !filled[i] {
			var tmp interface{}
			ptArr[i] = &tmp
		}
	}
	err = row.Scan(ptArr...)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *BabyProfileRepoSql) DeleteByID(id uint64, ownerUserID uint64, nowMs uint64) (uint64, error) {
	if !r.ok() {
		return 0, sql.ErrNoRows
	}
	if id == 0 {
		return 0, fmt.Errorf("baby id required")
	}
	if ownerUserID == 0 {
		return 0, fmt.Errorf("owner_user_id required")
	}
	sqlStr := fmt.Sprintf(
		"UPDATE `%s` SET `status` = 0, `deleted_at` = ?, `updated_at` = ? WHERE `id` = ? AND `owner_user_id` = ? AND `status` = 1 AND `deleted_at` = 0 LIMIT 1",
		BabyProfileTableName,
	)
	res, err := r.db.Exec(sqlStr, nowMs, nowMs, id, ownerUserID)
	if err != nil {
		return 0, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}
	if n < 0 {
		return 0, nil
	}
	return uint64(n), nil
}

func (r *BabyProfileRepoSql) CountByJournal(journalID uint64) (uint64, error) {
	if !r.ok() {
		return 0, sql.ErrNoRows
	}
	if journalID == 0 {
		return 0, nil
	}
	var n uint64
	err := r.db.QueryRow(
		"SELECT COUNT(*) FROM `"+BabyProfileTableName+"` WHERE `journal_id`=? AND `status`=1 AND `deleted_at`=0",
		journalID,
	).Scan(&n)
	return n, err
}

func CreateBabyProfileTableDDL() string { return createBabyProfileTableDDL }
