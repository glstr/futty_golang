package backup

import (
	"database/sql"
	"fmt"
	"github.com/glstr/futty_golang/back_end/infra/sqlkit"
)

const createBackupTaskDDL = `
CREATE TABLE IF NOT EXISTS ` + "`backup_task`" + ` (
    ` + "`id`" + `            BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    ` + "`baby_id`" + `       BIGINT UNSIGNED NOT NULL,
    ` + "`owner_user_id`" + ` BIGINT UNSIGNED NOT NULL,
    ` + "`task_type`" + `     VARCHAR(16)     NOT NULL,
    ` + "`status`" + `        VARCHAR(16)     NOT NULL,
    ` + "`progress_pct`" + `  TINYINT UNSIGNED NOT NULL DEFAULT 0,
    ` + "`params_json`" + `   VARCHAR(1024)   NOT NULL DEFAULT '',
    ` + "`result_json`" + `   MEDIUMTEXT      NULL,
    ` + "`error_msg`" + `     VARCHAR(1024)   NOT NULL DEFAULT '',
    ` + "`created_at`" + `    BIGINT UNSIGNED NOT NULL,
    ` + "`finished_at`" + `   BIGINT UNSIGNED NOT NULL DEFAULT 0,
    PRIMARY KEY (` + "`id`" + `),
    KEY ` + "`idx_status`" + ` (` + "`status`" + `),
    KEY ` + "`idx_baby`" + ` (` + "`baby_id`" + `, ` + "`created_at`" + `)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='RD005 F09 备份任务';
`

type BackupTaskRow struct {
	ID         uint64
	BabyID     uint64
	UserID     uint64
	TaskType   string
	Status     string
	Progress   uint8
	ResultJSON string
	ErrorMsg   string
}

type BackupRecord struct {
	ID        uint64
	BabyID    uint64
	Publisher uint64
	Type      uint8
	Title     string
	Content   string
	PublishAt uint64
	Location  string
	Mood      string
	Weather   string
}

type BackupMedia struct {
	ID         uint64
	RecordID   uint64
	MediaType  uint8
	StorageKey string
	Sha256     string
	SizeBytes  uint64
	Mime       string
}

type BackupGrowth struct {
	Date     string
	HeightCm sql.NullFloat64
	WeightKg sql.NullFloat64
	HeadCm   sql.NullFloat64
	Note     string
}

type BackupMilestone struct {
	MilestoneID uint64
	AchievedAt  uint64
	CreatedBy   uint64
}

type BackupRepo interface {
	CreateTable() error
	InsertTask(babyID, userID uint64, taskType, params string, now uint64) (uint64, error)
	UpdateTask(id uint64, status string, progress uint8, result, errMsg string, finished uint64) error
	GetTask(id uint64) (*BackupTaskRow, error)
	ListRecords(babyID, onlyPublisher uint64) ([]BackupRecord, error)
	ListMedia(recordIDs []uint64) ([]BackupMedia, error)
	ListGrowth(babyID uint64) ([]BackupGrowth, error)
	ListMilestones(babyID uint64) ([]BackupMilestone, error)
	RecordBaby(id uint64) (uint64, bool, error)
	InsertRecord(row BackupRecord, now uint64) error
	InsertMedia(babyID, recordID uint64, m BackupMedia, storageKey string, now uint64) error
	GrowthExists(babyID uint64, date string) (bool, error)
	InsertGrowth(babyID uint64, g BackupGrowth, now uint64) error
	MilestoneExists(babyID, milestoneID uint64) (bool, error)
	InsertMilestone(babyID uint64, m BackupMilestone, now uint64) error
}

type BackupRepoSql struct{ db *sql.DB }

func NewBackupRepoSql(db *sql.DB) *BackupRepoSql { return &BackupRepoSql{db: db} }

func (r *BackupRepoSql) ok() bool { return r != nil && r.db != nil }

func (r *BackupRepoSql) CreateTable() error {
	if !r.ok() {
		return fmt.Errorf("backup repo db nil")
	}
	_, err := r.db.Exec(createBackupTaskDDL)
	return err
}

func (r *BackupRepoSql) InsertTask(babyID, userID uint64, taskType, params string, now uint64) (uint64, error) {
	res, err := r.db.Exec(
		"INSERT INTO `backup_task` (`baby_id`,`owner_user_id`,`task_type`,`status`,`progress_pct`,`params_json`,`created_at`) VALUES (?,?,?,'pending',0,?,?)",
		babyID, userID, taskType, params, now,
	)
	if err != nil {
		return 0, err
	}
	id, _ := res.LastInsertId()
	return uint64(id), nil
}

func (r *BackupRepoSql) UpdateTask(id uint64, status string, progress uint8, result, errMsg string, finished uint64) error {
	_, err := r.db.Exec(
		"UPDATE `backup_task` SET `status`=?, `progress_pct`=?, `result_json`=?, `error_msg`=?, `finished_at`=? WHERE `id`=?",
		status, progress, result, errMsg, finished, id,
	)
	return err
}

func (r *BackupRepoSql) GetTask(id uint64) (*BackupTaskRow, error) {
	var t BackupTaskRow
	var result sql.NullString
	err := r.db.QueryRow(
		"SELECT `id`,`baby_id`,`owner_user_id`,`task_type`,`status`,`progress_pct`,IFNULL(`result_json`,''),`error_msg` FROM `backup_task` WHERE `id`=?",
		id,
	).Scan(&t.ID, &t.BabyID, &t.UserID, &t.TaskType, &t.Status, &t.Progress, &result, &t.ErrorMsg)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	t.ResultJSON = result.String
	return &t, nil
}

func (r *BackupRepoSql) ListRecords(babyID, onlyPublisher uint64) ([]BackupRecord, error) {
	q := "SELECT `id`,`baby_id`,`publisher_user_id`,`type`,IFNULL(`title`,''),IFNULL(`content`,''),`publish_at`,IFNULL(`location`,''),IFNULL(`mood`,''),IFNULL(`weather`,'') FROM `record` WHERE `baby_id`=? AND `deleted_at`=0"
	args := []any{babyID}
	if onlyPublisher != 0 {
		q += " AND `publisher_user_id`=?"
		args = append(args, onlyPublisher)
	}
	q += " ORDER BY `publish_at`"
	rows, err := r.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []BackupRecord
	for rows.Next() {
		var rec BackupRecord
		if err := rows.Scan(&rec.ID, &rec.BabyID, &rec.Publisher, &rec.Type, &rec.Title, &rec.Content, &rec.PublishAt, &rec.Location, &rec.Mood, &rec.Weather); err != nil {
			return nil, err
		}
		out = append(out, rec)
	}
	return out, rows.Err()
}

func (r *BackupRepoSql) ListMedia(recordIDs []uint64) ([]BackupMedia, error) {
	if len(recordIDs) == 0 {
		return nil, nil
	}
	holders := ""
	args := make([]any, len(recordIDs))
	for i, id := range recordIDs {
		if i > 0 {
			holders += ","
		}
		holders += "?"
		args[i] = id
	}
	rows, err := r.db.Query(
		"SELECT `id`,`record_id`,`media_type`,`storage_key`,`sha256`,IFNULL(`size_bytes`,0),IFNULL(`mime`,'') FROM `record_media` WHERE `record_id` IN ("+holders+")",
		args...,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []BackupMedia
	for rows.Next() {
		var m BackupMedia
		if err := rows.Scan(&m.ID, &m.RecordID, &m.MediaType, &m.StorageKey, &m.Sha256, &m.SizeBytes, &m.Mime); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (r *BackupRepoSql) ListGrowth(babyID uint64) ([]BackupGrowth, error) {
	rows, err := r.db.Query("SELECT `record_date`,`height_cm`,`weight_kg`,`head_circumference_cm`,`note` FROM `growth_record` WHERE `baby_id`=? ORDER BY `record_date`", babyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []BackupGrowth
	for rows.Next() {
		var g BackupGrowth
		if err := rows.Scan(&g.Date, &g.HeightCm, &g.WeightKg, &g.HeadCm, &g.Note); err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

func (r *BackupRepoSql) ListMilestones(babyID uint64) ([]BackupMilestone, error) {
	rows, err := r.db.Query("SELECT `milestone_id`,`achieved_at`,`created_by` FROM `milestone_achievement` WHERE `baby_id`=?", babyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []BackupMilestone
	for rows.Next() {
		var m BackupMilestone
		if err := rows.Scan(&m.MilestoneID, &m.AchievedAt, &m.CreatedBy); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (r *BackupRepoSql) RecordBaby(id uint64) (uint64, bool, error) {
	var babyID uint64
	err := r.db.QueryRow("SELECT `baby_id` FROM `record` WHERE `id`=?", id).Scan(&babyID)
	if err == sql.ErrNoRows {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	return babyID, true, nil
}

func (r *BackupRepoSql) InsertRecord(row BackupRecord, now uint64) error {
	_, err := r.db.Exec(
		"INSERT INTO `record` (`id`,`baby_id`,`publisher_user_id`,`type`,`title`,`content`,`mood`,`weather`,`location`,`publish_at`,`status`,`created_at`,`updated_at`,`deleted_at`) VALUES (?,?,?,?,?,?,?,?,?,?,1,?,?,0)",
		row.ID, row.BabyID, row.Publisher, row.Type, row.Title, row.Content, row.Mood, row.Weather, row.Location, row.PublishAt, now, now,
	)
	return err
}

func (r *BackupRepoSql) InsertMedia(babyID, recordID uint64, m BackupMedia, storageKey string, now uint64) error {
	_, err := r.db.Exec(
		"INSERT INTO `record_media` (`record_id`,`baby_id`,`media_type`,`storage_key`,`sha256`,`size_bytes`,`mime`,`sort_index`,`created_at`) VALUES (?,?,?,?,?,?,?,0,?)",
		recordID, babyID, m.MediaType, storageKey, m.Sha256, m.SizeBytes, m.Mime, now,
	)
	return err
}

func (r *BackupRepoSql) GrowthExists(babyID uint64, date string) (bool, error) {
	var n int
	err := r.db.QueryRow("SELECT COUNT(*) FROM `growth_record` WHERE `baby_id`=? AND `record_date`=?", babyID, date).Scan(&n)
	return n > 0, err
}

func (r *BackupRepoSql) InsertGrowth(babyID uint64, g BackupGrowth, now uint64) error {
	_, err := r.db.Exec(
		"INSERT INTO `growth_record` (`baby_id`,`record_date`,`height_cm`,`weight_kg`,`head_circumference_cm`,`source`,`note`,`created_at`,`updated_at`) VALUES (?,?,?,?,?,1,?,?,?)",
		babyID, g.Date, sqlkit.NullF(g.HeightCm), sqlkit.NullF(g.WeightKg), sqlkit.NullF(g.HeadCm), g.Note, now, now,
	)
	return err
}

func (r *BackupRepoSql) MilestoneExists(babyID, milestoneID uint64) (bool, error) {
	var n int
	err := r.db.QueryRow("SELECT COUNT(*) FROM `milestone_achievement` WHERE `baby_id`=? AND `milestone_id`=?", babyID, milestoneID).Scan(&n)
	return n > 0, err
}

func (r *BackupRepoSql) InsertMilestone(babyID uint64, m BackupMilestone, now uint64) error {
	_, err := r.db.Exec(
		"INSERT INTO `milestone_achievement` (`baby_id`,`milestone_id`,`achieved_at`,`created_by`,`created_at`) VALUES (?,?,?,?,?)",
		babyID, m.MilestoneID, m.AchievedAt, m.CreatedBy, now,
	)
	return err
}
