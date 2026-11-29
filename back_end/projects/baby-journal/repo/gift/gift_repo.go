package gift

import (
	"database/sql"
	"fmt"
	"strings"
)

const createAnniversaryDDL = `
CREATE TABLE IF NOT EXISTS ` + "`anniversary_note`" + ` (
    ` + "`baby_id`" + `     BIGINT UNSIGNED NOT NULL,
    ` + "`code`" + `        VARCHAR(32)     NOT NULL,
    ` + "`message`" + `     VARCHAR(512)    NOT NULL DEFAULT '',
    ` + "`updated_at`" + `  BIGINT UNSIGNED NOT NULL,
    PRIMARY KEY (` + "`baby_id`" + `, ` + "`code`" + `)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='RD005 F10 纪念日寄语';
`

const createCareLogDDL = `
CREATE TABLE IF NOT EXISTS ` + "`care_log`" + ` (
    ` + "`id`" + `          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    ` + "`baby_id`" + `     BIGINT UNSIGNED NOT NULL,
    ` + "`user_id`" + `     BIGINT UNSIGNED NOT NULL,
    ` + "`kind`" + `        VARCHAR(16)     NOT NULL,
    ` + "`subtype`" + `     VARCHAR(16)     NOT NULL DEFAULT '',
    ` + "`started_at`" + `  BIGINT UNSIGNED NOT NULL,
    ` + "`ended_at`" + `    BIGINT UNSIGNED NOT NULL DEFAULT 0,
    ` + "`note`" + `        VARCHAR(256)    NOT NULL DEFAULT '',
    ` + "`created_at`" + `  BIGINT UNSIGNED NOT NULL,
    PRIMARY KEY (` + "`id`" + `),
    KEY ` + "`idx_baby_start`" + ` (` + "`baby_id`" + `, ` + "`started_at`" + `)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='RD005 F11 喂养睡眠尿布';
`

const createCapsuleDDL = `
CREATE TABLE IF NOT EXISTS ` + "`time_capsule`" + ` (
    ` + "`id`" + `          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    ` + "`baby_id`" + `     BIGINT UNSIGNED NOT NULL,
    ` + "`user_id`" + `     BIGINT UNSIGNED NOT NULL,
    ` + "`title`" + `       VARCHAR(64)     NOT NULL DEFAULT '',
    ` + "`body`" + `        MEDIUMTEXT      NOT NULL,
    ` + "`media_key`" + `   VARCHAR(512)    NOT NULL DEFAULT '',
    ` + "`unlock_at`" + `   BIGINT UNSIGNED NOT NULL,
    ` + "`created_at`" + `  BIGINT UNSIGNED NOT NULL,
    ` + "`updated_at`" + `  BIGINT UNSIGNED NOT NULL,
    PRIMARY KEY (` + "`id`" + `),
    KEY ` + "`idx_baby`" + ` (` + "`baby_id`" + `, ` + "`unlock_at`" + `)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='RD005 F12 时光胶囊';
`

const createCommentDDL = `
CREATE TABLE IF NOT EXISTS ` + "`record_comment`" + ` (
    ` + "`id`" + `          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    ` + "`record_id`" + `   BIGINT UNSIGNED NOT NULL,
    ` + "`user_id`" + `     BIGINT UNSIGNED NOT NULL,
    ` + "`content`" + `     VARCHAR(500)    NOT NULL,
    ` + "`created_at`" + `  BIGINT UNSIGNED NOT NULL,
    ` + "`deleted_at`" + `  BIGINT UNSIGNED NOT NULL DEFAULT 0,
    PRIMARY KEY (` + "`id`" + `),
    KEY ` + "`idx_record`" + ` (` + "`record_id`" + `, ` + "`deleted_at`" + `, ` + "`created_at`" + `)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='RD005 F14 评论';
`

const createLikeDDL = `
CREATE TABLE IF NOT EXISTS ` + "`record_like`" + ` (
    ` + "`record_id`" + `   BIGINT UNSIGNED NOT NULL,
    ` + "`user_id`" + `     BIGINT UNSIGNED NOT NULL,
    ` + "`created_at`" + `  BIGINT UNSIGNED NOT NULL,
    PRIMARY KEY (` + "`record_id`" + `, ` + "`user_id`" + `)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='RD005 F14 点赞';
`

const createAuditDDL = `
CREATE TABLE IF NOT EXISTS ` + "`comment_audit`" + ` (
    ` + "`id`" + `          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    ` + "`comment_id`" + `  BIGINT UNSIGNED NOT NULL,
    ` + "`record_id`" + `   BIGINT UNSIGNED NOT NULL,
    ` + "`user_id`" + `     BIGINT UNSIGNED NOT NULL,
    ` + "`action`" + `      VARCHAR(16)     NOT NULL,
    ` + "`created_at`" + `  BIGINT UNSIGNED NOT NULL,
    PRIMARY KEY (` + "`id`" + `),
    KEY ` + "`idx_record`" + ` (` + "`record_id`" + `, ` + "`created_at`" + `)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='RD005 F14 评论审计';
`

type CareRow struct {
	ID        uint64
	BabyID    uint64
	UserID    uint64
	Kind      string
	Subtype   string
	StartedAt uint64
	EndedAt   uint64
	Note      string
	CreatedAt uint64
}

type CapsuleRow struct {
	ID        uint64
	BabyID    uint64
	UserID    uint64
	Title     string
	Body      string
	MediaKey  string
	UnlockAt  uint64
	CreatedAt uint64
	UpdatedAt uint64
}

type AlbumPhoto struct {
	ID         uint64
	StorageKey string
	SizeBytes  uint64
	WidthPx    uint32
	HeightPx   uint32
	CreatedAt  uint64
	MediaType  uint8
}

type CommentRow struct {
	ID        uint64
	RecordID  uint64
	UserID    uint64
	Username  string
	Content   string
	CreatedAt uint64
}

type AuditRow struct {
	ID        uint64
	CommentID uint64
	RecordID  uint64
	UserID    uint64
	Username  string
	Action    string
	CreatedAt uint64
}

type PrintRecord struct {
	ID        uint64
	Title     string
	Content   string
	PublishAt uint64
	Type      uint8
	Media     []AlbumPhoto
}

type GiftRepo interface {
	CreateTable() error
	UpsertNote(babyID uint64, code, message string, now uint64) error
	ListNotes(babyID uint64) (map[string]string, error)
	InsertCare(row *CareRow) error
	ListCare(babyID, start, end uint64) ([]CareRow, error)
	InsertCapsule(row *CapsuleRow) (uint64, error)
	UpdateCapsule(row *CapsuleRow) error
	GetCapsule(id uint64) (*CapsuleRow, error)
	ListCapsules(babyID uint64) ([]CapsuleRow, error)
	ListImages(babyID uint64, limit int) ([]AlbumPhoto, error)
	RecordBaby(recordID uint64) (babyID, publisher uint64, err error)
	InsertComment(recordID, userID uint64, content string, now uint64) (uint64, error)
	GetComment(id uint64) (*CommentRow, error)
	SoftDeleteComment(id, now uint64) error
	ListComments(recordID uint64) ([]CommentRow, error)
	InsertAudit(commentID, recordID, userID uint64, action string, now uint64) error
	ListAudits(recordID uint64) ([]AuditRow, error)
	ToggleLike(recordID, userID, now uint64) (liked bool, count int, err error)
	LikeState(recordID, userID uint64) (count int, liked bool, err error)
	ListPrint(babyID, start, end uint64) ([]PrintRecord, error)
}

type GiftRepoSql struct{ db *sql.DB }

func NewGiftRepoSql(db *sql.DB) *GiftRepoSql { return &GiftRepoSql{db: db} }

func (r *GiftRepoSql) ok() bool { return r != nil && r.db != nil }

func (r *GiftRepoSql) CreateTable() error {
	if !r.ok() {
		return fmt.Errorf("gift repo db nil")
	}
	for _, ddl := range []string{createAnniversaryDDL, createCareLogDDL, createCapsuleDDL, createCommentDDL, createLikeDDL, createAuditDDL} {
		if _, err := r.db.Exec(ddl); err != nil {
			return err
		}
	}
	return nil
}

func (r *GiftRepoSql) UpsertNote(babyID uint64, code, message string, now uint64) error {
	_, err := r.db.Exec(
		"INSERT INTO `anniversary_note` (`baby_id`,`code`,`message`,`updated_at`) VALUES (?,?,?,?) ON DUPLICATE KEY UPDATE `message`=VALUES(`message`), `updated_at`=VALUES(`updated_at`)",
		babyID, code, message, now,
	)
	return err
}

func (r *GiftRepoSql) ListNotes(babyID uint64) (map[string]string, error) {
	rows, err := r.db.Query("SELECT `code`,`message` FROM `anniversary_note` WHERE `baby_id`=?", babyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var code, msg string
		if err := rows.Scan(&code, &msg); err != nil {
			return nil, err
		}
		out[code] = msg
	}
	return out, rows.Err()
}

func (r *GiftRepoSql) InsertCare(row *CareRow) error {
	res, err := r.db.Exec(
		"INSERT INTO `care_log` (`baby_id`,`user_id`,`kind`,`subtype`,`started_at`,`ended_at`,`note`,`created_at`) VALUES (?,?,?,?,?,?,?,?)",
		row.BabyID, row.UserID, row.Kind, row.Subtype, row.StartedAt, row.EndedAt, row.Note, row.CreatedAt,
	)
	if err != nil {
		return err
	}
	id, _ := res.LastInsertId()
	row.ID = uint64(id)
	return nil
}

func (r *GiftRepoSql) ListCare(babyID, start, end uint64) ([]CareRow, error) {
	rows, err := r.db.Query(
		"SELECT `id`,`baby_id`,`user_id`,`kind`,`subtype`,`started_at`,`ended_at`,`note`,`created_at` FROM `care_log` WHERE `baby_id`=? AND `started_at`>=? AND `started_at`<? ORDER BY `started_at`",
		babyID, start, end,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []CareRow
	for rows.Next() {
		var c CareRow
		if err := rows.Scan(&c.ID, &c.BabyID, &c.UserID, &c.Kind, &c.Subtype, &c.StartedAt, &c.EndedAt, &c.Note, &c.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *GiftRepoSql) InsertCapsule(row *CapsuleRow) (uint64, error) {
	res, err := r.db.Exec(
		"INSERT INTO `time_capsule` (`baby_id`,`user_id`,`title`,`body`,`media_key`,`unlock_at`,`created_at`,`updated_at`) VALUES (?,?,?,?,?,?,?,?)",
		row.BabyID, row.UserID, row.Title, row.Body, row.MediaKey, row.UnlockAt, row.CreatedAt, row.UpdatedAt,
	)
	if err != nil {
		return 0, err
	}
	id, _ := res.LastInsertId()
	return uint64(id), nil
}

func (r *GiftRepoSql) UpdateCapsule(row *CapsuleRow) error {
	res, err := r.db.Exec(
		"UPDATE `time_capsule` SET `title`=?, `body`=?, `media_key`=?, `unlock_at`=?, `updated_at`=? WHERE `id`=? AND `user_id`=?",
		row.Title, row.Body, row.MediaKey, row.UnlockAt, row.UpdatedAt, row.ID, row.UserID,
	)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *GiftRepoSql) GetCapsule(id uint64) (*CapsuleRow, error) {
	var c CapsuleRow
	err := r.db.QueryRow(
		"SELECT `id`,`baby_id`,`user_id`,`title`,`body`,`media_key`,`unlock_at`,`created_at`,`updated_at` FROM `time_capsule` WHERE `id`=?",
		id,
	).Scan(&c.ID, &c.BabyID, &c.UserID, &c.Title, &c.Body, &c.MediaKey, &c.UnlockAt, &c.CreatedAt, &c.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *GiftRepoSql) ListCapsules(babyID uint64) ([]CapsuleRow, error) {
	rows, err := r.db.Query(
		"SELECT `id`,`baby_id`,`user_id`,`title`,`body`,`media_key`,`unlock_at`,`created_at`,`updated_at` FROM `time_capsule` WHERE `baby_id`=? ORDER BY `unlock_at`",
		babyID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []CapsuleRow
	for rows.Next() {
		var c CapsuleRow
		if err := rows.Scan(&c.ID, &c.BabyID, &c.UserID, &c.Title, &c.Body, &c.MediaKey, &c.UnlockAt, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *GiftRepoSql) ListImages(babyID uint64, limit int) ([]AlbumPhoto, error) {
	if limit <= 0 {
		limit = 400
	}
	rows, err := r.db.Query(
		"SELECT `id`,`storage_key`,IFNULL(`size_bytes`,0),IFNULL(`width_px`,0),IFNULL(`height_px`,0),`created_at`,`media_type` FROM `record_media` WHERE `baby_id`=? AND `media_type`=1 ORDER BY `created_at` DESC LIMIT ?",
		babyID, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanPhotos(rows)
}

func scanPhotos(rows *sql.Rows) ([]AlbumPhoto, error) {
	var out []AlbumPhoto
	for rows.Next() {
		var p AlbumPhoto
		if err := rows.Scan(&p.ID, &p.StorageKey, &p.SizeBytes, &p.WidthPx, &p.HeightPx, &p.CreatedAt, &p.MediaType); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *GiftRepoSql) RecordBaby(recordID uint64) (uint64, uint64, error) {
	var babyID, publisher uint64
	err := r.db.QueryRow("SELECT `baby_id`,`publisher_user_id` FROM `record` WHERE `id`=? AND `deleted_at`=0", recordID).Scan(&babyID, &publisher)
	if err == sql.ErrNoRows {
		return 0, 0, nil
	}
	return babyID, publisher, err
}

func (r *GiftRepoSql) InsertComment(recordID, userID uint64, content string, now uint64) (uint64, error) {
	res, err := r.db.Exec(
		"INSERT INTO `record_comment` (`record_id`,`user_id`,`content`,`created_at`,`deleted_at`) VALUES (?,?,?,?,0)",
		recordID, userID, content, now,
	)
	if err != nil {
		return 0, err
	}
	id, _ := res.LastInsertId()
	return uint64(id), nil
}

func (r *GiftRepoSql) GetComment(id uint64) (*CommentRow, error) {
	var c CommentRow
	err := r.db.QueryRow(
		"SELECT `id`,`record_id`,`user_id`,`content`,`created_at` FROM `record_comment` WHERE `id`=? AND `deleted_at`=0",
		id,
	).Scan(&c.ID, &c.RecordID, &c.UserID, &c.Content, &c.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *GiftRepoSql) SoftDeleteComment(id, now uint64) error {
	_, err := r.db.Exec("UPDATE `record_comment` SET `deleted_at`=? WHERE `id`=? AND `deleted_at`=0", now, id)
	return err
}

func (r *GiftRepoSql) ListComments(recordID uint64) ([]CommentRow, error) {
	rows, err := r.db.Query(
		"SELECT c.`id`,c.`record_id`,c.`user_id`,IFNULL(a.`username`,''),c.`content`,c.`created_at` FROM `record_comment` c LEFT JOIN `user_account` a ON a.`id`=c.`user_id` WHERE c.`record_id`=? AND c.`deleted_at`=0 ORDER BY c.`created_at`",
		recordID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []CommentRow
	for rows.Next() {
		var c CommentRow
		if err := rows.Scan(&c.ID, &c.RecordID, &c.UserID, &c.Username, &c.Content, &c.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *GiftRepoSql) InsertAudit(commentID, recordID, userID uint64, action string, now uint64) error {
	_, err := r.db.Exec(
		"INSERT INTO `comment_audit` (`comment_id`,`record_id`,`user_id`,`action`,`created_at`) VALUES (?,?,?,?,?)",
		commentID, recordID, userID, action, now,
	)
	return err
}

func (r *GiftRepoSql) ListAudits(recordID uint64) ([]AuditRow, error) {
	rows, err := r.db.Query(
		"SELECT d.`id`,d.`comment_id`,d.`record_id`,d.`user_id`,IFNULL(a.`username`,''),d.`action`,d.`created_at` FROM `comment_audit` d LEFT JOIN `user_account` a ON a.`id`=d.`user_id` WHERE d.`record_id`=? ORDER BY d.`created_at`",
		recordID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AuditRow
	for rows.Next() {
		var a AuditRow
		if err := rows.Scan(&a.ID, &a.CommentID, &a.RecordID, &a.UserID, &a.Username, &a.Action, &a.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (r *GiftRepoSql) ToggleLike(recordID, userID, now uint64) (bool, int, error) {
	res, err := r.db.Exec("DELETE FROM `record_like` WHERE `record_id`=? AND `user_id`=?", recordID, userID)
	if err != nil {
		return false, 0, err
	}
	n, _ := res.RowsAffected()
	liked := false
	if n == 0 {
		if _, err := r.db.Exec("INSERT INTO `record_like` (`record_id`,`user_id`,`created_at`) VALUES (?,?,?)", recordID, userID, now); err != nil {
			return false, 0, err
		}
		liked = true
	}
	var count int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM `record_like` WHERE `record_id`=?", recordID).Scan(&count); err != nil {
		return liked, 0, err
	}
	return liked, count, nil
}

func (r *GiftRepoSql) LikeState(recordID, userID uint64) (int, bool, error) {
	var count int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM `record_like` WHERE `record_id`=?", recordID).Scan(&count); err != nil {
		return 0, false, err
	}
	var one int
	err := r.db.QueryRow("SELECT 1 FROM `record_like` WHERE `record_id`=? AND `user_id`=? LIMIT 1", recordID, userID).Scan(&one)
	if err == sql.ErrNoRows {
		return count, false, nil
	}
	if err != nil {
		return count, false, err
	}
	return count, true, nil
}

func (r *GiftRepoSql) ListPrint(babyID, start, end uint64) ([]PrintRecord, error) {
	rows, err := r.db.Query(
		"SELECT `id`,IFNULL(`title`,''),IFNULL(`content`,''),`publish_at`,`type` FROM `record` WHERE `baby_id`=? AND `deleted_at`=0 AND `publish_at`>=? AND `publish_at`<? ORDER BY `publish_at` LIMIT 200",
		babyID, start, end,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PrintRecord
	var ids []uint64
	for rows.Next() {
		var p PrintRecord
		if err := rows.Scan(&p.ID, &p.Title, &p.Content, &p.PublishAt, &p.Type); err != nil {
			return nil, err
		}
		out = append(out, p)
		ids = append(ids, p.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return out, nil
	}
	holders := strings.Repeat("?,", len(ids))
	holders = holders[:len(holders)-1]
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	mrows, err := r.db.Query(
		"SELECT `record_id`,`id`,`storage_key`,IFNULL(`size_bytes`,0),IFNULL(`width_px`,0),IFNULL(`height_px`,0),`created_at`,`media_type` FROM `record_media` WHERE `record_id` IN ("+holders+") ORDER BY `sort_index`",
		args...,
	)
	if err != nil {
		return nil, err
	}
	defer mrows.Close()
	by := map[uint64][]AlbumPhoto{}
	for mrows.Next() {
		var rid uint64
		var p AlbumPhoto
		if err := mrows.Scan(&rid, &p.ID, &p.StorageKey, &p.SizeBytes, &p.WidthPx, &p.HeightPx, &p.CreatedAt, &p.MediaType); err != nil {
			return nil, err
		}
		by[rid] = append(by[rid], p)
	}
	if err := mrows.Err(); err != nil {
		return nil, err
	}
	for i := range out {
		out[i].Media = by[out[i].ID]
	}
	return out, nil
}
