package blog

import (
	"database/sql"
	"fmt"
	"strings"
)

const (
	StatusDraft     = uint8(0)
	StatusPublished = uint8(1)
	MaxRevisions    = 30
)

const (
	BlogPostTableName            = "blog_post"
	BlogPostRevisionTableName    = "blog_post_revision"
	BlogReadingHistoryTableName  = "blog_reading_history"
	BlogViewDailyTableName       = "blog_view_daily"
	BlogViewFingerprintTableName = "blog_view_fingerprint"
)

type Post struct {
	ID          uint64
	AuthorID    uint64
	Slug        string
	Title       string
	Subtitle    string
	CoverURL    string
	ContentJSON string
	Status      uint8
	PublishedAt uint64
	WordCount   int
	PV          uint64
	ContentHash string
	CreatedAt   uint64
	UpdatedAt   uint64
	DeletedAt   uint64
}

type Revision struct {
	ID          uint64
	PostID      uint64
	RevisionNo  int
	Title       string
	Subtitle    string
	CoverURL    string
	ContentJSON string
	ContentHash string
	CreatedAt   uint64
}

type ReadingHistory struct {
	ID           uint64
	UserID       uint64
	DeviceKey    string
	PostID       uint64
	ProgressPct  int
	LastReadAt   uint64
	Title        string
	CoverURL     string
	Status       uint8
}

type ViewDaily struct {
	PostID uint64
	Day    int
	PV     uint64
	UV     uint64
}

type BlogRepo interface {
	CreateTables() error
	InsertPost(p *Post) (uint64, error)
	SavePost(p *Post) error
	GetPost(id uint64) (*Post, error)
	ListPosts(viewerUserID uint64) ([]*Post, error)
	SoftDeletePost(id, now uint64) error
	IncrPV(id uint64) error

	InsertRevision(r *Revision) (uint64, error)
	ListRevisions(postID uint64) ([]*Revision, error)
	GetRevision(id uint64) (*Revision, error)
	MaxRevisionNo(postID uint64) (int, error)
	TrimRevisions(postID uint64, keep int) error

	UpsertReading(userID uint64, deviceKey string, postID uint64, progress int, now uint64) error
	ListReading(userID uint64, deviceKey string, limit int) ([]*ReadingHistory, error)

	UpsertViewDaily(postID uint64, day int, addPV, addUV uint64) error
	TryInsertFingerprint(postID uint64, day int, fp string) (inserted bool, err error)
	GetViewDailyRange(postID uint64, fromDay, toDay int) ([]*ViewDaily, error)
	SumUV(postID uint64, fromDay, toDay int) (uint64, error)
}

const createBlogPostDDL = `
CREATE TABLE IF NOT EXISTS ` + "`blog_post`" + ` (
    ` + "`id`" + `              BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    ` + "`author_id`" + `       BIGINT UNSIGNED NOT NULL,
    ` + "`slug`" + `            VARCHAR(128) NOT NULL DEFAULT '',
    ` + "`title`" + `           VARCHAR(120) NOT NULL DEFAULT '',
    ` + "`subtitle`" + `        VARCHAR(200) NOT NULL DEFAULT '',
    ` + "`cover_url`" + `       VARCHAR(512) NOT NULL DEFAULT '',
    ` + "`content_json`" + `    MEDIUMTEXT NOT NULL,
    ` + "`status`" + `          TINYINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '0draft 1published',
    ` + "`published_at`" + `    BIGINT UNSIGNED NOT NULL DEFAULT 0,
    ` + "`word_count`" + `      INT NOT NULL DEFAULT 0,
    ` + "`pv`" + `              BIGINT UNSIGNED NOT NULL DEFAULT 0,
    ` + "`content_hash`" + `    CHAR(64) NOT NULL DEFAULT '',
    ` + "`created_at`" + `      BIGINT UNSIGNED NOT NULL,
    ` + "`updated_at`" + `      BIGINT UNSIGNED NOT NULL,
    ` + "`deleted_at`" + `      BIGINT UNSIGNED NOT NULL DEFAULT 0,
    PRIMARY KEY (` + "`id`" + `),
    KEY ` + "`idx_author_updated`" + ` (` + "`author_id`" + `, ` + "`updated_at`" + `),
    KEY ` + "`idx_status_updated`" + ` (` + "`status`" + `, ` + "`updated_at`" + `)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='RD028 personal blog post';
`

const createBlogRevisionDDL = `
CREATE TABLE IF NOT EXISTS ` + "`blog_post_revision`" + ` (
    ` + "`id`" + `              BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    ` + "`post_id`" + `         BIGINT UNSIGNED NOT NULL,
    ` + "`revision_no`" + `     INT NOT NULL,
    ` + "`title`" + `           VARCHAR(120) NOT NULL DEFAULT '',
    ` + "`subtitle`" + `        VARCHAR(200) NOT NULL DEFAULT '',
    ` + "`cover_url`" + `       VARCHAR(512) NOT NULL DEFAULT '',
    ` + "`content_json`" + `    MEDIUMTEXT NOT NULL,
    ` + "`content_hash`" + `    CHAR(64) NOT NULL DEFAULT '',
    ` + "`created_at`" + `      BIGINT UNSIGNED NOT NULL,
    PRIMARY KEY (` + "`id`" + `),
    KEY ` + "`idx_post_rev`" + ` (` + "`post_id`" + `, ` + "`revision_no`" + `)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='RD028 blog revision';
`

const createBlogReadingDDL = `
CREATE TABLE IF NOT EXISTS ` + "`blog_reading_history`" + ` (
    ` + "`id`" + `              BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    ` + "`user_id`" + `         BIGINT UNSIGNED NOT NULL DEFAULT 0,
    ` + "`device_key`" + `      VARCHAR(64) NOT NULL DEFAULT '',
    ` + "`viewer_key`" + `      VARCHAR(96) NOT NULL,
    ` + "`post_id`" + `         BIGINT UNSIGNED NOT NULL,
    ` + "`progress_pct`" + `    INT NOT NULL DEFAULT 0,
    ` + "`last_read_at`" + `    BIGINT UNSIGNED NOT NULL,
    PRIMARY KEY (` + "`id`" + `),
    UNIQUE KEY ` + "`uk_viewer_post`" + ` (` + "`viewer_key`" + `, ` + "`post_id`" + `),
    KEY ` + "`idx_last_read`" + ` (` + "`last_read_at`" + `)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='RD028 blog reading history';
`

const createBlogViewDailyDDL = `
CREATE TABLE IF NOT EXISTS ` + "`blog_view_daily`" + ` (
    ` + "`post_id`" + `         BIGINT UNSIGNED NOT NULL,
    ` + "`day`" + `             INT NOT NULL COMMENT 'YYYYMMDD',
    ` + "`pv`" + `              BIGINT UNSIGNED NOT NULL DEFAULT 0,
    ` + "`uv`" + `              BIGINT UNSIGNED NOT NULL DEFAULT 0,
    PRIMARY KEY (` + "`post_id`" + `, ` + "`day`" + `)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='RD028 blog daily views';
`

const createBlogViewFPTableDDL = `
CREATE TABLE IF NOT EXISTS ` + "`blog_view_fingerprint`" + ` (
    ` + "`post_id`" + `         BIGINT UNSIGNED NOT NULL,
    ` + "`day`" + `             INT NOT NULL,
    ` + "`fingerprint`" + `     VARCHAR(96) NOT NULL,
    PRIMARY KEY (` + "`post_id`" + `, ` + "`day`" + `, ` + "`fingerprint`" + `)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='RD028 blog view UV fingerprint';
`

func CreateBlogPostTableDDL() string            { return createBlogPostDDL }
func CreateBlogPostRevisionTableDDL() string    { return createBlogRevisionDDL }
func CreateBlogReadingHistoryTableDDL() string  { return createBlogReadingDDL }
func CreateBlogViewDailyTableDDL() string       { return createBlogViewDailyDDL }
func CreateBlogViewFingerprintTableDDL() string { return createBlogViewFPTableDDL }

type BlogRepoSql struct {
	db *sql.DB
}

func NewBlogRepoSql(db *sql.DB) *BlogRepoSql {
	return &BlogRepoSql{db: db}
}

func (r *BlogRepoSql) ok() bool { return r != nil && r.db != nil }

func (r *BlogRepoSql) CreateTables() error {
	if !r.ok() {
		return fmt.Errorf("blog repo db nil")
	}
	for _, ddl := range []string{
		createBlogPostDDL,
		createBlogRevisionDDL,
		createBlogReadingDDL,
		createBlogViewDailyDDL,
		createBlogViewFPTableDDL,
	} {
		if _, err := r.db.Exec(ddl); err != nil {
			return err
		}
	}
	return nil
}

func (r *BlogRepoSql) InsertPost(p *Post) (uint64, error) {
	if !r.ok() {
		return 0, fmt.Errorf("blog repo db nil")
	}
	res, err := r.db.Exec(
		`INSERT INTO blog_post (author_id, slug, title, subtitle, cover_url, content_json, status, published_at, word_count, pv, content_hash, created_at, updated_at, deleted_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 0)`,
		p.AuthorID, p.Slug, p.Title, p.Subtitle, p.CoverURL, p.ContentJSON, p.Status, p.PublishedAt, p.WordCount, p.PV, p.ContentHash, p.CreatedAt, p.UpdatedAt,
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

func (r *BlogRepoSql) SavePost(p *Post) error {
	if !r.ok() {
		return fmt.Errorf("blog repo db nil")
	}
	_, err := r.db.Exec(
		`UPDATE blog_post SET slug=?, title=?, subtitle=?, cover_url=?, content_json=?, status=?, published_at=?, word_count=?, content_hash=?, updated_at=?
		 WHERE id=? AND deleted_at=0`,
		p.Slug, p.Title, p.Subtitle, p.CoverURL, p.ContentJSON, p.Status, p.PublishedAt, p.WordCount, p.ContentHash, p.UpdatedAt, p.ID,
	)
	return err
}

func scanPost(row interface{ Scan(dest ...any) error }) (*Post, error) {
	p := &Post{}
	err := row.Scan(
		&p.ID, &p.AuthorID, &p.Slug, &p.Title, &p.Subtitle, &p.CoverURL, &p.ContentJSON,
		&p.Status, &p.PublishedAt, &p.WordCount, &p.PV, &p.ContentHash, &p.CreatedAt, &p.UpdatedAt, &p.DeletedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return p, nil
}

const postCols = `id, author_id, slug, title, subtitle, cover_url, content_json, status, published_at, word_count, pv, content_hash, created_at, updated_at, deleted_at`

func (r *BlogRepoSql) GetPost(id uint64) (*Post, error) {
	if !r.ok() {
		return nil, fmt.Errorf("blog repo db nil")
	}
	return scanPost(r.db.QueryRow(`SELECT `+postCols+` FROM blog_post WHERE id=? AND deleted_at=0`, id))
}

func (r *BlogRepoSql) ListPosts(viewerUserID uint64) ([]*Post, error) {
	if !r.ok() {
		return nil, fmt.Errorf("blog repo db nil")
	}
	var (
		rows *sql.Rows
		err  error
	)
	if viewerUserID > 0 {
		rows, err = r.db.Query(
			`SELECT `+postCols+` FROM blog_post WHERE deleted_at=0 AND (status=? OR author_id=?) ORDER BY updated_at DESC LIMIT 200`,
			StatusPublished, viewerUserID,
		)
	} else {
		rows, err = r.db.Query(
			`SELECT `+postCols+` FROM blog_post WHERE deleted_at=0 AND status=? ORDER BY updated_at DESC LIMIT 200`,
			StatusPublished,
		)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*Post, 0)
	for rows.Next() {
		p, serr := scanPost(rows)
		if serr != nil {
			return nil, serr
		}
		if p != nil {
			out = append(out, p)
		}
	}
	return out, rows.Err()
}

func (r *BlogRepoSql) SoftDeletePost(id, now uint64) error {
	if !r.ok() {
		return fmt.Errorf("blog repo db nil")
	}
	_, err := r.db.Exec(`UPDATE blog_post SET deleted_at=?, updated_at=? WHERE id=? AND deleted_at=0`, now, now, id)
	return err
}

func (r *BlogRepoSql) IncrPV(id uint64) error {
	if !r.ok() {
		return fmt.Errorf("blog repo db nil")
	}
	_, err := r.db.Exec(`UPDATE blog_post SET pv=pv+1 WHERE id=? AND deleted_at=0`, id)
	return err
}

func (r *BlogRepoSql) InsertRevision(rev *Revision) (uint64, error) {
	if !r.ok() {
		return 0, fmt.Errorf("blog repo db nil")
	}
	res, err := r.db.Exec(
		`INSERT INTO blog_post_revision (post_id, revision_no, title, subtitle, cover_url, content_json, content_hash, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		rev.PostID, rev.RevisionNo, rev.Title, rev.Subtitle, rev.CoverURL, rev.ContentJSON, rev.ContentHash, rev.CreatedAt,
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

func (r *BlogRepoSql) ListRevisions(postID uint64) ([]*Revision, error) {
	if !r.ok() {
		return nil, fmt.Errorf("blog repo db nil")
	}
	rows, err := r.db.Query(
		`SELECT id, post_id, revision_no, title, subtitle, cover_url, content_json, content_hash, created_at
		 FROM blog_post_revision WHERE post_id=? ORDER BY revision_no DESC LIMIT 50`, postID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*Revision, 0)
	for rows.Next() {
		rev := &Revision{}
		if err := rows.Scan(&rev.ID, &rev.PostID, &rev.RevisionNo, &rev.Title, &rev.Subtitle, &rev.CoverURL, &rev.ContentJSON, &rev.ContentHash, &rev.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, rev)
	}
	return out, rows.Err()
}

func (r *BlogRepoSql) GetRevision(id uint64) (*Revision, error) {
	if !r.ok() {
		return nil, fmt.Errorf("blog repo db nil")
	}
	rev := &Revision{}
	err := r.db.QueryRow(
		`SELECT id, post_id, revision_no, title, subtitle, cover_url, content_json, content_hash, created_at
		 FROM blog_post_revision WHERE id=?`, id,
	).Scan(&rev.ID, &rev.PostID, &rev.RevisionNo, &rev.Title, &rev.Subtitle, &rev.CoverURL, &rev.ContentJSON, &rev.ContentHash, &rev.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return rev, nil
}

func (r *BlogRepoSql) MaxRevisionNo(postID uint64) (int, error) {
	if !r.ok() {
		return 0, fmt.Errorf("blog repo db nil")
	}
	var n sql.NullInt64
	err := r.db.QueryRow(`SELECT MAX(revision_no) FROM blog_post_revision WHERE post_id=?`, postID).Scan(&n)
	if err != nil {
		return 0, err
	}
	if !n.Valid {
		return 0, nil
	}
	return int(n.Int64), nil
}

func (r *BlogRepoSql) TrimRevisions(postID uint64, keep int) error {
	if !r.ok() {
		return fmt.Errorf("blog repo db nil")
	}
	if keep <= 0 {
		keep = MaxRevisions
	}
	_, err := r.db.Exec(
		`DELETE FROM blog_post_revision WHERE post_id=? AND id NOT IN (
			SELECT id FROM (
				SELECT id FROM blog_post_revision WHERE post_id=? ORDER BY revision_no DESC LIMIT ?
			) t
		)`, postID, postID, keep,
	)
	return err
}

func ViewerKey(userID uint64, deviceKey string) string {
	if userID > 0 {
		return fmt.Sprintf("u:%d", userID)
	}
	return "d:" + strings.TrimSpace(deviceKey)
}

func (r *BlogRepoSql) UpsertReading(userID uint64, deviceKey string, postID uint64, progress int, now uint64) error {
	if !r.ok() {
		return fmt.Errorf("blog repo db nil")
	}
	deviceKey = strings.TrimSpace(deviceKey)
	if userID == 0 && deviceKey == "" {
		return fmt.Errorf("need user or device")
	}
	vk := ViewerKey(userID, deviceKey)
	dk := deviceKey
	if userID > 0 {
		dk = ""
	}
	_, err := r.db.Exec(
		`INSERT INTO blog_reading_history (user_id, device_key, viewer_key, post_id, progress_pct, last_read_at)
		 VALUES (?, ?, ?, ?, ?, ?)
		 ON DUPLICATE KEY UPDATE progress_pct=VALUES(progress_pct), last_read_at=VALUES(last_read_at), user_id=VALUES(user_id), device_key=VALUES(device_key)`,
		userID, dk, vk, postID, progress, now,
	)
	return err
}

func (r *BlogRepoSql) ListReading(userID uint64, deviceKey string, limit int) ([]*ReadingHistory, error) {
	if !r.ok() {
		return nil, fmt.Errorf("blog repo db nil")
	}
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	vk := ViewerKey(userID, deviceKey)
	if userID == 0 && strings.TrimSpace(deviceKey) == "" {
		return []*ReadingHistory{}, nil
	}
	rows, err := r.db.Query(
		`SELECT h.id, h.user_id, h.device_key, h.post_id, h.progress_pct, h.last_read_at,
		        COALESCE(p.title,''), COALESCE(p.cover_url,''), COALESCE(p.status,0)
		 FROM blog_reading_history h
		 LEFT JOIN blog_post p ON p.id=h.post_id AND p.deleted_at=0
		 WHERE h.viewer_key=?
		 ORDER BY h.last_read_at DESC LIMIT ?`, vk, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*ReadingHistory, 0)
	for rows.Next() {
		h := &ReadingHistory{}
		if err := rows.Scan(&h.ID, &h.UserID, &h.DeviceKey, &h.PostID, &h.ProgressPct, &h.LastReadAt, &h.Title, &h.CoverURL, &h.Status); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

func (r *BlogRepoSql) UpsertViewDaily(postID uint64, day int, addPV, addUV uint64) error {
	if !r.ok() {
		return fmt.Errorf("blog repo db nil")
	}
	_, err := r.db.Exec(
		`INSERT INTO blog_view_daily (post_id, day, pv, uv) VALUES (?, ?, ?, ?)
		 ON DUPLICATE KEY UPDATE pv=pv+VALUES(pv), uv=uv+VALUES(uv)`,
		postID, day, addPV, addUV,
	)
	return err
}

func (r *BlogRepoSql) TryInsertFingerprint(postID uint64, day int, fp string) (bool, error) {
	if !r.ok() {
		return false, fmt.Errorf("blog repo db nil")
	}
	res, err := r.db.Exec(
		`INSERT IGNORE INTO blog_view_fingerprint (post_id, day, fingerprint) VALUES (?, ?, ?)`,
		postID, day, fp,
	)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

func (r *BlogRepoSql) GetViewDailyRange(postID uint64, fromDay, toDay int) ([]*ViewDaily, error) {
	if !r.ok() {
		return nil, fmt.Errorf("blog repo db nil")
	}
	rows, err := r.db.Query(
		`SELECT post_id, day, pv, uv FROM blog_view_daily WHERE post_id=? AND day>=? AND day<=? ORDER BY day DESC`,
		postID, fromDay, toDay,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*ViewDaily, 0)
	for rows.Next() {
		v := &ViewDaily{}
		if err := rows.Scan(&v.PostID, &v.Day, &v.PV, &v.UV); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func (r *BlogRepoSql) SumUV(postID uint64, fromDay, toDay int) (uint64, error) {
	if !r.ok() {
		return 0, fmt.Errorf("blog repo db nil")
	}
	var n sql.NullInt64
	err := r.db.QueryRow(
		`SELECT COALESCE(SUM(uv),0) FROM blog_view_daily WHERE post_id=? AND day>=? AND day<=?`,
		postID, fromDay, toDay,
	).Scan(&n)
	if err != nil {
		return 0, err
	}
	if !n.Valid {
		return 0, nil
	}
	return uint64(n.Int64), nil
}
