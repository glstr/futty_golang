package record

import (
	"database/sql"
	"fmt"
	"github.com/glstr/futty_golang/back_end/infra/sqlkit"
	"strings"
	"time"
)

const (
	RecordTableName        = "record"
	RecordMediaTableName   = "record_media"
	TagDefinitionTableName = "tag_definition"
	RecordTagTableName     = "record_tag"
)

const (
	RecordTypeImageText = 1
	RecordTypeVideo     = 2
	RecordTypeTextOnly  = 3
	RecordTypeAudio     = 8

	MediaTypeImage = 1
	MediaTypeVideo = 2
	MediaTypeAudio = 3
)

type Record struct {
	ID              uint64           `json:"id"                sql_tag:"id"`
	BabyID          uint64           `json:"baby_id"           sql_tag:"baby_id"`
	PublisherUserID uint64           `json:"publisher_user_id" sql_tag:"publisher_user_id"`
	Type            uint8            `json:"type"              sql_tag:"type"`
	Title           string           `json:"title"             sql_tag:"title"`
	Content         string           `json:"content"           sql_tag:"content"`
	Mood            string           `json:"mood"              sql_tag:"mood"`
	Weather         string           `json:"weather"           sql_tag:"weather"`
	Location        string           `json:"location"          sql_tag:"location"`
	LocationLat     float64          `json:"location_lat"      sql_tag:"location_lat"`
	LocationLng     float64          `json:"location_lng"      sql_tag:"location_lng"`
	PublishAtMs     uint64           `json:"publish_at"        sql_tag:"publish_at"`
	MilestoneCode   string           `json:"milestone_code"    sql_tag:"milestone_code"`
	Status          uint8            `json:"status"            sql_tag:"status"`
	CreatedAt       uint64           `json:"created_at"        sql_tag:"created_at"`
	UpdatedAt       uint64           `json:"updated_at"        sql_tag:"updated_at"`
	DeletedAt       uint64           `json:"deleted_at"        sql_tag:"deleted_at"`
	Publisher       *RecordPublisher `json:"publisher,omitempty"`
}

type RecordPublisher struct {
	UserID        uint64 `json:"user_id"`
	Username      string `json:"username"`
	Identity      uint8  `json:"identity"`
	IdentityLabel string `json:"identity_label"`
}

type RecordMedia struct {
	ID              uint64 `json:"id"                sql_tag:"id"`
	RecordID        uint64 `json:"record_id"         sql_tag:"record_id"`
	BabyID          uint64 `json:"baby_id"           sql_tag:"baby_id"`
	MediaType       uint8  `json:"media_type"        sql_tag:"media_type"`
	StorageKey      string `json:"storage_key"       sql_tag:"storage_key"`
	Sha256          string `json:"sha256"            sql_tag:"sha256"`
	SizeBytes       uint64 `json:"size_bytes"        sql_tag:"size_bytes"`
	WidthPx         uint32 `json:"width_px"          sql_tag:"width_px"`
	HeightPx        uint32 `json:"height_px"         sql_tag:"height_px"`
	DurationSeconds uint32 `json:"duration_seconds"  sql_tag:"duration_seconds"`
	Mime            string `json:"mime"              sql_tag:"mime"`
	ExifJSON        string `json:"exif_json"         sql_tag:"exif_json"`
	SortIndex       uint32 `json:"sort_index"        sql_tag:"sort_index"`
	CreatedAt       uint64 `json:"created_at"        sql_tag:"created_at"`
}

type TagDefinition struct {
	ID         uint64 `json:"id"          sql_tag:"id"`
	BabyID     uint64 `json:"baby_id"     sql_tag:"baby_id"`
	TagName    string `json:"tag_name"    sql_tag:"tag_name"`
	PresetCode string `json:"preset_code" sql_tag:"preset_code"`
	UsageCount uint32 `json:"usage_count" sql_tag:"usage_count"`
	CreatedAt  uint64 `json:"created_at"  sql_tag:"created_at"`
}

type RecordTag struct {
	RecordID uint64 `json:"record_id" sql_tag:"record_id"`
	TagID    uint64 `json:"tag_id"    sql_tag:"tag_id"`
}

type RecordListFilter struct {
	BabyID    uint64
	TimeStart string
	TimeEnd   string
	Types     []uint8
	Tags      []string
	TagLogic  string
	Keyword   string
	Page      uint32
	Size      uint32
}

const createRecordTableDDL = `
CREATE TABLE IF NOT EXISTS ` + "`" + RecordTableName + "`" + ` (
    ` + "`id`" + `                BIGINT UNSIGNED   NOT NULL AUTO_INCREMENT  COMMENT '记录主键 ID',
    ` + "`baby_id`" + `           BIGINT UNSIGNED   NOT NULL                 COMMENT '关联 baby_profile.id',
    ` + "`publisher_user_id`" + ` BIGINT UNSIGNED   NOT NULL                 COMMENT '发布者用户 ID',
    ` + "`type`" + `              TINYINT UNSIGNED  NOT NULL                 COMMENT '1=图文 2=视频 3=纯文 8=音频',
    ` + "`title`" + `             VARCHAR(256)      DEFAULT NULL             COMMENT '标题（冗余，未配置从 content 截断）',
    ` + "`content`" + `           MEDIUMTEXT        DEFAULT NULL             COMMENT '正文纯文本，代码层校验≤200 Unicode 码点',
    ` + "`mood`" + `              VARCHAR(32)       DEFAULT NULL             COMMENT '心情 emoji 或标签（MVP 存 NULL）',
    ` + "`weather`" + `           VARCHAR(32)       DEFAULT NULL             COMMENT '天气（MVP 存 NULL）',
    ` + "`location`" + `          VARCHAR(256)      DEFAULT NULL             COMMENT '地点文案（EXIF/反查/手填）',
    ` + "`location_lat`" + `      DECIMAL(10,7)     DEFAULT NULL             COMMENT 'GPS 纬度 -90~90',
    ` + "`location_lng`" + `      DECIMAL(10,7)     DEFAULT NULL             COMMENT 'GPS 经度 -180~180',
    ` + "`publish_at`" + `        BIGINT UNSIGNED   NOT NULL                 COMMENT '发布时间（unix ms）≤ now+1min',
    ` + "`milestone_code`" + `    VARCHAR(64)       DEFAULT NULL             COMMENT '里程碑 code（F06）',
    ` + "`status`" + `            TINYINT UNSIGNED  NOT NULL DEFAULT 1       COMMENT '1=正常 0=软删除',
    ` + "`created_at`" + `        BIGINT UNSIGNED   NOT NULL                 COMMENT '创建时间 unix ms',
    ` + "`updated_at`" + `        BIGINT UNSIGNED   NOT NULL                 COMMENT '更新时间 unix ms',
    ` + "`deleted_at`" + `        BIGINT UNSIGNED   NOT NULL DEFAULT 0       COMMENT '软删除时间 0=未删',
    PRIMARY KEY (` + "`id`" + `),
    KEY ` + "`idx_baby_publish`" + ` (` + "`baby_id`" + `, ` + "`publish_at`" + ` DESC),
    KEY ` + "`idx_publisher`" + `  (` + "`publisher_user_id`" + `, ` + "`status`" + `, ` + "`created_at`" + ` DESC),
    KEY ` + "`idx_deleted`" + `    (` + "`deleted_at`" + `)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='RD005 F02 成长记录主表';
`

const createRecordMediaTableDDL = `
CREATE TABLE IF NOT EXISTS ` + "`" + RecordMediaTableName + "`" + ` (
    ` + "`id`" + `               BIGINT UNSIGNED   NOT NULL AUTO_INCREMENT  COMMENT '媒体主键 ID',
    ` + "`record_id`" + `        BIGINT UNSIGNED   NOT NULL DEFAULT 0       COMMENT '关联 record.id（上传阶段可为 0，服务端回填）',
    ` + "`baby_id`" + `          BIGINT UNSIGNED   NOT NULL                 COMMENT '冗余 baby_id 方便清理',
    ` + "`media_type`" + `       TINYINT UNSIGNED  NOT NULL                 COMMENT '1=图 2=视频 3=音频',
    ` + "`storage_key`" + `      VARCHAR(512)      NOT NULL                 COMMENT '存储 key（本地 FS 相对路径或 SeaweedFS fid）',
    ` + "`sha256`" + `           CHAR(64)          NOT NULL                 COMMENT '媒体二进制 sha256 去重键',
    ` + "`size_bytes`" + `       BIGINT UNSIGNED   DEFAULT NULL             COMMENT '文件字节大小',
    ` + "`width_px`" + `         INT UNSIGNED      DEFAULT NULL             COMMENT '宽 px',
    ` + "`height_px`" + `        INT UNSIGNED      DEFAULT NULL             COMMENT '高 px',
    ` + "`duration_seconds`" + ` INT UNSIGNED      DEFAULT NULL             COMMENT '音视频时长秒',
    ` + "`mime`" + `             VARCHAR(64)       DEFAULT NULL             COMMENT 'MIME',
    ` + "`exif_json`" + `        JSON              DEFAULT NULL             COMMENT 'EXIF 原始关键字段 JSON',
    ` + "`sort_index`" + `       INT UNSIGNED      NOT NULL DEFAULT 0       COMMENT '同一 record 内的展示顺序 0..N',
    ` + "`created_at`" + `       BIGINT UNSIGNED   NOT NULL                 COMMENT '创建时间 unix ms',
    PRIMARY KEY (` + "`id`" + `),
    UNIQUE KEY ` + "`uk_sha256`" + ` (` + "`sha256`" + `),
    KEY ` + "`idx_record`" + ` (` + "`record_id`" + `, ` + "`sort_index`" + `),
    KEY ` + "`idx_baby`" + `   (` + "`baby_id`" + `, ` + "`media_type`" + `)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='RD005 F02 记录媒体（图+视频+音频，去重按 sha256）';
`

const createTagDefinitionTableDDL = `
CREATE TABLE IF NOT EXISTS ` + "`" + TagDefinitionTableName + "`" + ` (
    ` + "`id`" + `          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '标签定义ID',
    ` + "`baby_id`" + `     BIGINT UNSIGNED NOT NULL                COMMENT '关联宝宝ID',
    ` + "`tag_name`" + `    VARCHAR(20)     NOT NULL                COMMENT '标签名称',
    ` + "`preset_code`" + ` VARCHAR(32)     DEFAULT ''              COMMENT '预设标签代码',
    ` + "`usage_count`" + ` INT UNSIGNED    DEFAULT 0               COMMENT '使用计数',
    ` + "`created_at`" + `  BIGINT UNSIGNED DEFAULT 0               COMMENT '创建时间',
    PRIMARY KEY (` + "`id`" + `),
    UNIQUE KEY ` + "`uk_baby_tag`" + ` (` + "`baby_id`" + `, ` + "`tag_name`" + `)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='RD005 F03 标签定义表';
`

const createRecordTagTableDDL = `
CREATE TABLE IF NOT EXISTS ` + "`" + RecordTagTableName + "`" + ` (
    ` + "`record_id`" + ` BIGINT UNSIGNED NOT NULL COMMENT '记录ID',
    ` + "`tag_id`" + `    BIGINT UNSIGNED NOT NULL COMMENT '标签定义ID',
    PRIMARY KEY (` + "`record_id`" + `, ` + "`tag_id`" + `),
    KEY ` + "`idx_tag_id`" + ` (` + "`tag_id`" + `)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='RD005 F03 记录标签关联表';
`

type RecordRepo interface {
	CreateTable() error
	InsertRecord(record *Record, media []*RecordMedia) (uint64, error)
	GetByID(id uint64) (*Record, error)
	ListMediaByRecordID(recordID uint64) ([]*RecordMedia, error)
	ListMediaByRecordIDs(recordIDs []uint64) (map[uint64][]*RecordMedia, error)
	Update(id uint64, ownerUserID uint64, nowMs uint64, patch map[string]interface{}, media []*RecordMedia) error
	SoftDelete(id uint64, ownerUserID uint64, nowMs uint64) (uint64, error)
	ListByBaby(filter *RecordListFilter) ([]*Record, uint64, error)
	ListMapPoints(babyID uint64, limit uint32) ([]*Record, error)
	// Tag methods
	UpsertTags(babyID uint64, tagNames []string) ([]uint64, error)
	LinkTagsToRecord(recordID uint64, tagIDs []uint64) error
	UnlinkAllTagsByRecordID(recordID uint64) error
	ListTagsByRecordID(recordID uint64) ([]string, error)
	ListTagsByRecordIDs(recordIDs []uint64) (map[uint64][]string, error)
}

type RecordRepoSql struct {
	db *sql.DB
}

func (r *RecordRepoSql) ok() bool {
	return r != nil && r.db != nil
}

func NewRecordRepoSql(db *sql.DB) *RecordRepoSql {
	return &RecordRepoSql{db: db}
}

func ensureUTF8MB4(db *sql.DB, table string) error {
	_, err := db.Exec("ALTER TABLE `" + table + "` CONVERT TO CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci")
	return err
}

func (r *RecordRepoSql) CreateTable() error {
	if !r.ok() {
		return sql.ErrNoRows
	}
	if _, err := r.db.Exec(createRecordTableDDL); err != nil {
		return err
	}
	if _, err := r.db.Exec(createRecordMediaTableDDL); err != nil {
		return err
	}
	if err := ensureUTF8MB4(r.db, RecordTableName); err != nil {
		return err
	}
	if err := ensureUTF8MB4(r.db, RecordMediaTableName); err != nil {
		return err
	}
	if _, err := r.db.Exec(createTagDefinitionTableDDL); err != nil {
		return err
	}
	_, err := r.db.Exec(createRecordTagTableDDL)
	return err
}

func recordColsAndValues(rec *Record) ([]string, []interface{}) {
	cols := []string{
		"baby_id", "publisher_user_id", "type", "title", "content",
		"mood", "weather", "location", "location_lat", "location_lng",
		"publish_at", "milestone_code",
		"status", "created_at", "updated_at", "deleted_at",
	}
	vals := []interface{}{
		rec.BabyID,
		rec.PublisherUserID,
		rec.Type,
		sqlkit.ToNullIfEmpty(rec.Title),
		sqlkit.ToNullIfEmpty(rec.Content),
		sqlkit.ToNullIfEmpty(rec.Mood),
		sqlkit.ToNullIfEmpty(rec.Weather),
		sqlkit.ToNullIfEmpty(rec.Location),
		sqlkit.NilIfZeroF(rec.LocationLat),
		sqlkit.NilIfZeroF(rec.LocationLng),
		rec.PublishAtMs,
		sqlkit.ToNullIfEmpty(rec.MilestoneCode),
		rec.Status,
		rec.CreatedAt,
		rec.UpdatedAt,
		rec.DeletedAt,
	}
	return cols, vals
}

func mediaColsAndValues(m *RecordMedia) ([]string, []interface{}) {
	cols := []string{
		"record_id", "baby_id", "media_type", "storage_key", "sha256",
		"size_bytes", "width_px", "height_px", "duration_seconds",
		"mime", "exif_json", "sort_index", "created_at",
	}
	vals := []interface{}{
		m.RecordID, m.BabyID, m.MediaType, m.StorageKey, m.Sha256,
		sqlkit.NilIfZero(m.SizeBytes), sqlkit.NilIfZeroU32(m.WidthPx), sqlkit.NilIfZeroU32(m.HeightPx), sqlkit.NilIfZeroU32(m.DurationSeconds),
		sqlkit.ToNullIfEmpty(m.Mime), sqlkit.ToNullIfEmpty(m.ExifJSON), m.SortIndex, m.CreatedAt,
	}
	return cols, vals
}

func (r *RecordRepoSql) upsertMediaReturnIDs(media []*RecordMedia) ([]uint64, error) {
	ids := make([]uint64, len(media))
	for i, m := range media {
		if m.Sha256 == "" {
			return nil, fmt.Errorf("media[%d] sha256 required", i)
		}
		row := r.db.QueryRow(
			fmt.Sprintf("SELECT `id`,`storage_key` FROM `%s` WHERE `sha256` = ? LIMIT 1", RecordMediaTableName),
			m.Sha256,
		)
		var existID uint64
		var existStorageKey string
		err := row.Scan(&existID, &existStorageKey)
		if err == nil {
			ids[i] = existID
			if m.StorageKey == "" {
				m.StorageKey = existStorageKey
			}
			continue
		}
		if err != sql.ErrNoRows {
			return nil, err
		}
		cols, vals := mediaColsAndValues(m)
		ph := sqlkit.BuildInsertPlaceholders(len(cols))
		sqlStr := fmt.Sprintf(
			"INSERT INTO `%s` (`%s`) VALUES (%s)",
			RecordMediaTableName, strings.Join(cols, "`,`"), ph,
		)
		res, execErr := r.db.Exec(sqlStr, vals...)
		if execErr != nil {
			dupRow := r.db.QueryRow(
				fmt.Sprintf("SELECT `id` FROM `%s` WHERE `sha256` = ? LIMIT 1", RecordMediaTableName),
				m.Sha256,
			)
			var dupID uint64
			if scanErr := dupRow.Scan(&dupID); scanErr == nil {
				ids[i] = dupID
				continue
			}
			return nil, execErr
		}
		last, idErr := res.LastInsertId()
		if idErr != nil {
			return nil, idErr
		}
		ids[i] = uint64(last)
	}
	return ids, nil
}

func (r *RecordRepoSql) InsertRecord(rec *Record, media []*RecordMedia) (uint64, error) {
	if !r.ok() {
		return 0, sql.ErrNoRows
	}
	if rec == nil {
		return 0, fmt.Errorf("record required")
	}
	mediaIDs, err := r.upsertMediaReturnIDs(media)
	if err != nil {
		return 0, err
	}
	tx, err := r.db.Begin()
	if err != nil {
		return 0, err
	}
	defer func() {
		_ = tx.Rollback()
	}()
	rcols, rvals := recordColsAndValues(rec)
	ph := sqlkit.BuildInsertPlaceholders(len(rcols))
	sqlStr := fmt.Sprintf(
		"INSERT INTO `%s` (`%s`) VALUES (%s)",
		RecordTableName, strings.Join(rcols, "`,`"), ph,
	)
	res, execErr := tx.Exec(sqlStr, rvals...)
	if execErr != nil {
		return 0, execErr
	}
	recordID, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	rid := uint64(recordID)
	if len(mediaIDs) > 0 {
		caseStmt := new(strings.Builder)
		caseWHENVals := make([]interface{}, 0, len(mediaIDs)*2)
		inVals := make([]interface{}, 0, len(mediaIDs))
		caseStmt.WriteString("CASE `id` ")
		for _, mid := range mediaIDs {
			caseStmt.WriteString("WHEN ? THEN ? ")
			caseWHENVals = append(caseWHENVals, mid, rid)
			inVals = append(inVals, mid)
		}
		caseStmt.WriteString("ELSE `record_id` END")
		updateSQL := fmt.Sprintf(
			"UPDATE `%s` SET `record_id` = %s, `baby_id` = ? WHERE `id` IN (%s)",
			RecordMediaTableName, caseStmt.String(), buildInPlaceholders(len(mediaIDs)),
		)
		updateArgs := make([]interface{}, 0, len(caseWHENVals)+1+len(inVals))
		updateArgs = append(updateArgs, caseWHENVals...)
		updateArgs = append(updateArgs, rec.BabyID)
		updateArgs = append(updateArgs, inVals...)
		if _, err := tx.Exec(updateSQL, updateArgs...); err != nil {
			return 0, err
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return rid, nil
}

func buildInPlaceholders(n int) string {
	if n <= 0 {
		return ""
	}
	parts := make([]string, n)
	for i := 0; i < n; i++ {
		parts[i] = "?"
	}
	return strings.Join(parts, ",")
}

func dateToUnixMs(dateStr string, startOfDay bool) uint64 {
	t, err := time.ParseInLocation("2006-01-02", dateStr, time.UTC)
	if err != nil {
		return 0
	}
	if !startOfDay {
		t = t.Add(24*time.Hour - 1*time.Millisecond)
	}
	return uint64(t.UnixNano() / 1e6)
}

func (r *RecordRepoSql) GetByID(id uint64) (*Record, error) {
	if !r.ok() {
		return nil, sql.ErrNoRows
	}
	if id == 0 {
		return nil, nil
	}
	dummy := &Record{}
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
		strings.Join(cols, ","), RecordTableName,
	)
	row := r.db.QueryRow(sqlStr, id)
	var p Record
	tagToPtr, order := sqlkit.StructTagNullablePointers(&p)
	ptArr := make([]interface{}, len(cols))
	colIdx := make(map[string]int, len(tagOrder))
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

func (r *RecordRepoSql) ListMediaByRecordID(recordID uint64) ([]*RecordMedia, error) {
	if !r.ok() {
		return nil, sql.ErrNoRows
	}
	dummy := &RecordMedia{}
	tagOrder, err := sqlkit.StructTagFieldOrder(dummy)
	if err != nil {
		return nil, err
	}
	var cols []string
	for _, t := range tagOrder {
		cols = append(cols, "`"+t+"`")
	}
	sqlStr := fmt.Sprintf(
		"SELECT %s FROM `%s` WHERE `record_id` = ? ORDER BY `sort_index` ASC, `id` ASC",
		strings.Join(cols, ","), RecordMediaTableName,
	)
	rows, err := r.db.Query(sqlStr, recordID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	colNames, _ := rows.Columns()
	colIdx := make(map[string]int, len(colNames))
	for i, c := range colNames {
		colIdx[c] = i
	}
	var results []*RecordMedia
	for rows.Next() {
		var p RecordMedia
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

// ListMediaByRecordIDs fetches media for multiple records at once.
func (r *RecordRepoSql) ListMediaByRecordIDs(recordIDs []uint64) (map[uint64][]*RecordMedia, error) {
	if !r.ok() {
		return nil, sql.ErrNoRows
	}
	if len(recordIDs) == 0 {
		return map[uint64][]*RecordMedia{}, nil
	}
	dummy := &RecordMedia{}
	tagOrder, err := sqlkit.StructTagFieldOrder(dummy)
	if err != nil {
		return nil, err
	}
	var cols []string
	for _, t := range tagOrder {
		cols = append(cols, "`"+t+"`")
	}
	inPh := buildInPlaceholders(len(recordIDs))
	sqlStr := fmt.Sprintf(
		"SELECT %s FROM `%s` WHERE `record_id` IN (%s) ORDER BY `sort_index` ASC, `id` ASC",
		strings.Join(cols, ","), RecordMediaTableName, inPh,
	)
	args := make([]interface{}, len(recordIDs))
	for i, id := range recordIDs {
		args[i] = id
	}
	rows, err := r.db.Query(sqlStr, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	colNames, _ := rows.Columns()
	colIdx := make(map[string]int, len(colNames))
	for i, c := range colNames {
		colIdx[c] = i
	}
	result := make(map[uint64][]*RecordMedia)
	for rows.Next() {
		var p RecordMedia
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
		result[p.RecordID] = append(result[p.RecordID], &p)
	}
	return result, nil
}

// UpsertTags inserts tag names if they don't exist for the baby, returns their IDs.
func (r *RecordRepoSql) UpsertTags(babyID uint64, tagNames []string) ([]uint64, error) {
	if !r.ok() {
		return nil, sql.ErrNoRows
	}
	if len(tagNames) == 0 {
		return nil, nil
	}
	nowMsU := uint64(time.Now().UnixNano() / 1e6)

	// INSERT IGNORE all tag names
	cols := "`baby_id`,`tag_name`,`created_at`"
	phs := sqlkit.BuildInsertPlaceholders(3)
	for _, tn := range tagNames {
		sqlStr := fmt.Sprintf("INSERT IGNORE INTO `%s` (%s) VALUES (%s)",
			TagDefinitionTableName, cols, phs)
		if _, err := r.db.Exec(sqlStr, babyID, tn, nowMsU); err != nil {
			return nil, err
		}
	}

	// SELECT back all IDs
	if len(tagNames) == 0 {
		return nil, nil
	}
	inPh := buildInPlaceholders(len(tagNames))
	selSQL := fmt.Sprintf(
		"SELECT `id`,`tag_name` FROM `%s` WHERE `baby_id` = ? AND `tag_name` IN (%s)",
		TagDefinitionTableName, inPh,
	)
	selArgs := make([]interface{}, 0, 1+len(tagNames))
	selArgs = append(selArgs, babyID)
	for _, tn := range tagNames {
		selArgs = append(selArgs, tn)
	}
	rows, err := r.db.Query(selSQL, selArgs...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	nameToID := make(map[string]uint64, len(tagNames))
	for rows.Next() {
		var id uint64
		var name string
		if err := rows.Scan(&id, &name); err != nil {
			return nil, err
		}
		nameToID[name] = id
	}

	ids := make([]uint64, 0, len(tagNames))
	for _, tn := range tagNames {
		if id, ok := nameToID[tn]; ok {
			ids = append(ids, id)
		}
	}
	return ids, nil
}

// LinkTagsToRecord links tags to a record (non-transactional).
func (r *RecordRepoSql) LinkTagsToRecord(recordID uint64, tagIDs []uint64) error {
	if !r.ok() {
		return sql.ErrNoRows
	}
	if recordID == 0 || len(tagIDs) == 0 {
		return nil
	}
	for _, tid := range tagIDs {
		sqlStr := fmt.Sprintf("INSERT IGNORE INTO `%s` (`record_id`,`tag_id`) VALUES (?, ?)", RecordTagTableName)
		if _, err := r.db.Exec(sqlStr, recordID, tid); err != nil {
			return err
		}
	}
	return nil
}

// UnlinkAllTagsByRecordID removes all tag links for a record.
func (r *RecordRepoSql) UnlinkAllTagsByRecordID(recordID uint64) error {
	if !r.ok() {
		return sql.ErrNoRows
	}
	if recordID == 0 {
		return nil
	}
	sqlStr := fmt.Sprintf("DELETE FROM `%s` WHERE `record_id` = ?", RecordTagTableName)
	_, err := r.db.Exec(sqlStr, recordID)
	return err
}

// ListTagsByRecordID returns tag names for a single record.
func (r *RecordRepoSql) ListTagsByRecordID(recordID uint64) ([]string, error) {
	if !r.ok() {
		return nil, sql.ErrNoRows
	}
	if recordID == 0 {
		return nil, nil
	}
	sqlStr := fmt.Sprintf(
		"SELECT `td`.`tag_name` FROM `%s` AS `rt` JOIN `%s` AS `td` ON `rt`.`tag_id` = `td`.`id` WHERE `rt`.`record_id` = ?",
		RecordTagTableName, TagDefinitionTableName,
	)
	rows, err := r.db.Query(sqlStr, recordID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var names []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			return nil, err
		}
		names = append(names, n)
	}
	return names, nil
}

// ListTagsByRecordIDs returns tag names grouped by record ID.
func (r *RecordRepoSql) ListTagsByRecordIDs(recordIDs []uint64) (map[uint64][]string, error) {
	if !r.ok() {
		return nil, sql.ErrNoRows
	}
	if len(recordIDs) == 0 {
		return map[uint64][]string{}, nil
	}
	inPh := buildInPlaceholders(len(recordIDs))
	sqlStr := fmt.Sprintf(
		"SELECT `rt`.`record_id`,`td`.`tag_name` FROM `%s` AS `rt` JOIN `%s` AS `td` ON `rt`.`tag_id` = `td`.`id` WHERE `rt`.`record_id` IN (%s)",
		RecordTagTableName, TagDefinitionTableName, inPh,
	)
	args := make([]interface{}, len(recordIDs))
	for i, id := range recordIDs {
		args[i] = id
	}
	rows, err := r.db.Query(sqlStr, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make(map[uint64][]string, len(recordIDs))
	for rows.Next() {
		var rid uint64
		var tn string
		if err := rows.Scan(&rid, &tn); err != nil {
			return nil, err
		}
		result[rid] = append(result[rid], tn)
	}
	return result, nil
}

func (r *RecordRepoSql) Update(id uint64, ownerUserID uint64, nowMs uint64, patch map[string]interface{}, media []*RecordMedia) error {
	if !r.ok() {
		return sql.ErrNoRows
	}
	if id == 0 {
		return fmt.Errorf("record id required")
	}
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback()
	}()
	existing, err := scanRecordTx(tx, id)
	if err != nil {
		return err
	}
	if existing == nil {
		return sql.ErrNoRows
	}
	if ownerUserID != 0 && existing.PublisherUserID != ownerUserID {
		return fmt.Errorf("permission denied")
	}
	if len(patch) > 0 {
		var sets []string
		var vals []interface{}
		for col, val := range patch {
			sets = append(sets, fmt.Sprintf("`%s` = ?", col))
			vals = append(vals, val)
		}
		sets = append(sets, "`updated_at` = ?")
		vals = append(vals, nowMs, id)
		sqlStr := fmt.Sprintf("UPDATE `%s` SET %s WHERE `id` = ? LIMIT 1", RecordTableName, strings.Join(sets, ","))
		if _, err := tx.Exec(sqlStr, vals...); err != nil {
			return err
		}
	}
	if media != nil {
		if _, err := tx.Exec(fmt.Sprintf("UPDATE `%s` SET `record_id` = 0 WHERE `record_id` = ?", RecordMediaTableName), id); err != nil {
			return err
		}
		for i, m := range media {
			if m.SortIndex == 0 {
				m.SortIndex = uint32(i)
			}
		}
		ids, err := r.upsertMediaReturnIDs(media)
		if err != nil {
			return err
		}
		for i, mid := range ids {
			if _, err := tx.Exec(
				fmt.Sprintf("UPDATE `%s` SET `record_id` = ?, `baby_id` = ?, `sort_index` = ? WHERE `id` = ? LIMIT 1", RecordMediaTableName),
				id, existing.BabyID, media[i].SortIndex, mid,
			); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}

func scanRecordTx(tx *sql.Tx, id uint64) (*Record, error) {
	dummy := &Record{}
	tagOrder, err := sqlkit.StructTagFieldOrder(dummy)
	if err != nil {
		return nil, err
	}
	var cols []string
	for _, t := range tagOrder {
		cols = append(cols, "`"+t+"`")
	}
	sqlStr := fmt.Sprintf(
		"SELECT %s FROM `%s` WHERE `id` = ? AND `status` = 1 AND `deleted_at` = 0 LIMIT 1 FOR UPDATE",
		strings.Join(cols, ","), RecordTableName,
	)
	row := tx.QueryRow(sqlStr, id)
	var p Record
	tagToPtr, order := sqlkit.StructTagNullablePointers(&p)
	ptArr := make([]interface{}, len(cols))
	colIdx := make(map[string]int, len(tagOrder))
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

func (r *RecordRepoSql) SoftDelete(id uint64, ownerUserID uint64, nowMs uint64) (uint64, error) {
	if !r.ok() {
		return 0, sql.ErrNoRows
	}
	if id == 0 {
		return 0, fmt.Errorf("record id required")
	}
	sqlStr := fmt.Sprintf(
		"UPDATE `%s` SET `status` = 0, `deleted_at` = ?, `updated_at` = ? WHERE `id` = ? AND `publisher_user_id` = ? AND `status` = 1 AND `deleted_at` = 0 LIMIT 1",
		RecordTableName,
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

func (r *RecordRepoSql) ListByBaby(filter *RecordListFilter) ([]*Record, uint64, error) {
	if !r.ok() {
		return nil, 0, sql.ErrNoRows
	}
	if filter == nil {
		return nil, 0, fmt.Errorf("filter required")
	}
	size := filter.Size
	if size == 0 || size > 100 {
		size = 20
	}
	page := filter.Page
	if page == 0 {
		page = 1
	}
	offset := (uint64(page) - 1) * uint64(size)

	dummy := &Record{}
	tagOrder, err := sqlkit.StructTagFieldOrder(dummy)
	if err != nil {
		return nil, 0, err
	}
	var cols []string
	for _, t := range tagOrder {
		cols = append(cols, "`"+t+"`")
	}
	selectCols := strings.Join(cols, ",")

	needsTagJoin := len(filter.Tags) > 0
	baseSelect := fmt.Sprintf("SELECT %s FROM `%s` AS `r`", selectCols, RecordTableName)
	baseCount := fmt.Sprintf("SELECT COUNT(*) FROM `%s` AS `r`", RecordTableName)

	whereClause := " WHERE `r`.`baby_id` = ? AND `r`.`status` = 1 AND `r`.`deleted_at` = 0"
	var args []interface{}
	args = append(args, filter.BabyID)

	if filter.TimeStart != "" {
		whereClause += " AND `r`.`publish_at` >= ?"
		args = append(args, dateToUnixMs(filter.TimeStart, true))
	}
	if filter.TimeEnd != "" {
		whereClause += " AND `r`.`publish_at` <= ?"
		args = append(args, dateToUnixMs(filter.TimeEnd, false))
	}
	if len(filter.Types) > 0 {
		phs := buildInPlaceholders(len(filter.Types))
		whereClause += " AND `r`.`type` IN (" + phs + ")"
		for _, t := range filter.Types {
			args = append(args, t)
		}
	}
	if filter.Keyword != "" {
		whereClause += " AND `r`.`content` LIKE ?"
		args = append(args, "%"+filter.Keyword+"%")
	}

	var sqlStr string
	var countSqlStr string
	var queryArgs []interface{}

	if needsTagJoin {
		joinClause := " JOIN `" + RecordTagTableName + "` AS `rt` ON `r`.`id` = `rt`.`record_id`" +
			" JOIN `" + TagDefinitionTableName + "` AS `td` ON `rt`.`tag_id` = `td`.`id`"
		whereClause += " AND `td`.`tag_name` IN (" + buildInPlaceholders(len(filter.Tags)) + ")"
		for _, t := range filter.Tags {
			args = append(args, t)
		}

		queryArgs = make([]interface{}, len(args))
		copy(queryArgs, args)

		if filter.TagLogic == "OR" {
			baseSelect = "SELECT DISTINCT " + selectCols + " FROM `" + RecordTableName + "` AS `r`"
			baseCount = "SELECT COUNT(DISTINCT `r`.`id`) FROM `" + RecordTableName + "` AS `r`"
			sqlStr = baseSelect + joinClause + whereClause +
				" ORDER BY `r`.`publish_at` DESC, `r`.`id` DESC LIMIT ? OFFSET ?"
			countSqlStr = baseCount + joinClause + whereClause
			queryArgs = append(queryArgs, size, offset)
		} else {
			sqlStr = baseSelect + joinClause + whereClause +
				" GROUP BY `r`.`id` HAVING COUNT(DISTINCT `td`.`tag_name`) = ?" +
				" ORDER BY `r`.`publish_at` DESC, `r`.`id` DESC LIMIT ? OFFSET ?"
			queryArgs = append(queryArgs, len(filter.Tags), size, offset)
			countSqlStr = "SELECT COUNT(*) FROM (" + baseCount + joinClause + whereClause +
				" GROUP BY `r`.`id` HAVING COUNT(DISTINCT `td`.`tag_name`) = ?" + ") AS `sub`"
		}
	} else {
		sqlStr = baseSelect + whereClause + " ORDER BY `r`.`publish_at` DESC, `r`.`id` DESC LIMIT ? OFFSET ?"
		countSqlStr = baseCount + whereClause
		queryArgs = make([]interface{}, len(args))
		copy(queryArgs, args)
		queryArgs = append(queryArgs, size, offset)
	}

	rows, err := r.db.Query(sqlStr, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	results, err := r.scanRecords(rows)
	if err != nil {
		return nil, 0, err
	}

	var total uint64
	var cntArgs []interface{}
	if needsTagJoin && filter.TagLogic != "OR" {
		cntArgs = make([]interface{}, len(args))
		copy(cntArgs, args)
		cntArgs = append(cntArgs, len(filter.Tags))
	} else {
		cntArgs = make([]interface{}, len(args))
		copy(cntArgs, args)
	}
	cntRow := r.db.QueryRow(countSqlStr, cntArgs...)
	if err := cntRow.Scan(&total); err != nil {
		return nil, 0, err
	}
	return results, total, nil
}

func (r *RecordRepoSql) ListMapPoints(babyID uint64, limit uint32) ([]*Record, error) {
	if !r.ok() {
		return nil, sql.ErrNoRows
	}
	if babyID == 0 {
		return nil, fmt.Errorf("baby_id required")
	}
	if limit == 0 || limit > 500 {
		limit = 500
	}
	dummy := &Record{}
	tagOrder, err := sqlkit.StructTagFieldOrder(dummy)
	if err != nil {
		return nil, err
	}
	var cols []string
	for _, t := range tagOrder {
		cols = append(cols, "`"+t+"`")
	}
	selectCols := strings.Join(cols, ",")
	sqlStr := fmt.Sprintf(
		"SELECT %s FROM `%s` WHERE `baby_id` = ? AND `status` = 1 AND `deleted_at` = 0 "+
			"AND `location_lat` IS NOT NULL AND `location_lng` IS NOT NULL "+
			"AND `location_lat` <> 0 AND `location_lng` <> 0 "+
			"AND `location_lat` BETWEEN -90 AND 90 AND `location_lng` BETWEEN -180 AND 180 "+
			"ORDER BY `publish_at` DESC LIMIT ?",
		selectCols, RecordTableName,
	)
	rows, err := r.db.Query(sqlStr, babyID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return r.scanRecords(rows)
}

func (r *RecordRepoSql) scanRecords(rows *sql.Rows) ([]*Record, error) {
	colNames, _ := rows.Columns()
	colIdx := make(map[string]int, len(colNames))
	for i, c := range colNames {
		colIdx[c] = i
	}
	var results []*Record
	for rows.Next() {
		var p Record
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

func CreateRecordTableDDL() string        { return createRecordTableDDL }
func CreateRecordMediaTableDDL() string   { return createRecordMediaTableDDL }
func CreateTagDefinitionTableDDL() string { return createTagDefinitionTableDDL }
func CreateRecordTagTableDDL() string     { return createRecordTagTableDDL }
