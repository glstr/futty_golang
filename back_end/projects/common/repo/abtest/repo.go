package abtest

import (
	"database/sql"
	"fmt"
	"strings"
	"time"
)

const (
	LayerTable      = "ab_layer"
	ExperimentTable = "ab_experiment"
	WhitelistTable  = "ab_whitelist"
	EventTable      = "ab_event"
)

func CreateLayerTableDDL() string {
	return `
CREATE TABLE IF NOT EXISTS ` + "`ab_layer`" + ` (
    ` + "`id`" + `            BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    ` + "`layer_key`" + `     VARCHAR(64) NOT NULL,
    ` + "`name`" + `          VARCHAR(80) NOT NULL,
    ` + "`salt`" + `          VARCHAR(64) NOT NULL,
    ` + "`description`" + `   VARCHAR(255) NOT NULL DEFAULT '',
    ` + "`status`" + `        TINYINT UNSIGNED NOT NULL DEFAULT 1,
    ` + "`deleted_at`" + `    BIGINT UNSIGNED NOT NULL DEFAULT 0,
    ` + "`created_at`" + `    BIGINT UNSIGNED NOT NULL,
    ` + "`updated_at`" + `    BIGINT UNSIGNED NOT NULL,
    PRIMARY KEY (` + "`id`" + `),
    UNIQUE KEY ` + "`uk_layer_key`" + ` (` + "`layer_key`" + `, ` + "`deleted_at`" + `)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb3 COMMENT='RD022 ab experiment layer';
`
}

func CreateExperimentTableDDL() string {
	return `
CREATE TABLE IF NOT EXISTS ` + "`ab_experiment`" + ` (
    ` + "`id`" + `                 BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    ` + "`experiment_key`" + `     VARCHAR(64) NOT NULL,
    ` + "`name`" + `               VARCHAR(80) NOT NULL,
    ` + "`layer_key`" + `          VARCHAR(64) NOT NULL,
    ` + "`traffic_percent`" + `    INT UNSIGNED NOT NULL DEFAULT 100,
    ` + "`exp_status`" + `         VARCHAR(16) NOT NULL DEFAULT 'draft',
    ` + "`versions_json`" + `      TEXT NOT NULL,
    ` + "`audience_json`" + `      TEXT NOT NULL,
    ` + "`status`" + `             TINYINT UNSIGNED NOT NULL DEFAULT 1,
    ` + "`deleted_at`" + `         BIGINT UNSIGNED NOT NULL DEFAULT 0,
    ` + "`created_at`" + `         BIGINT UNSIGNED NOT NULL,
    ` + "`updated_at`" + `         BIGINT UNSIGNED NOT NULL,
    PRIMARY KEY (` + "`id`" + `),
    UNIQUE KEY ` + "`uk_exp_key`" + ` (` + "`experiment_key`" + `, ` + "`deleted_at`" + `),
    KEY ` + "`idx_layer`" + ` (` + "`layer_key`" + `, ` + "`deleted_at`" + `)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb3 COMMENT='RD022 ab experiment';
`
}

func CreateWhitelistTableDDL() string {
	return `
CREATE TABLE IF NOT EXISTS ` + "`ab_whitelist`" + ` (
    ` + "`id`" + `               BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    ` + "`experiment_key`" + `   VARCHAR(64) NOT NULL,
    ` + "`decision_id`" + `      VARCHAR(128) NOT NULL,
    ` + "`variant_key`" + `      VARCHAR(64) NOT NULL,
    ` + "`status`" + `           TINYINT UNSIGNED NOT NULL DEFAULT 1,
    ` + "`deleted_at`" + `       BIGINT UNSIGNED NOT NULL DEFAULT 0,
    ` + "`created_at`" + `       BIGINT UNSIGNED NOT NULL,
    ` + "`updated_at`" + `       BIGINT UNSIGNED NOT NULL,
    PRIMARY KEY (` + "`id`" + `),
    UNIQUE KEY ` + "`uk_wl`" + ` (` + "`experiment_key`" + `, ` + "`decision_id`" + `, ` + "`deleted_at`" + `)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb3 COMMENT='RD022 ab whitelist';
`
}

func CreateEventTableDDL() string {
	return `
CREATE TABLE IF NOT EXISTS ` + "`ab_event`" + ` (
    ` + "`id`" + `               BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    ` + "`decision_id`" + `      VARCHAR(128) NOT NULL,
    ` + "`experiment_key`" + `   VARCHAR(64) NOT NULL,
    ` + "`variant_key`" + `      VARCHAR(64) NOT NULL,
    ` + "`event_type`" + `       VARCHAR(16) NOT NULL,
    ` + "`metric_key`" + `       VARCHAR(64) NOT NULL DEFAULT '',
    ` + "`value`" + `            BIGINT NOT NULL DEFAULT 1,
    ` + "`status`" + `           TINYINT UNSIGNED NOT NULL DEFAULT 1,
    ` + "`deleted_at`" + `       BIGINT UNSIGNED NOT NULL DEFAULT 0,
    ` + "`created_at`" + `       BIGINT UNSIGNED NOT NULL,
    PRIMARY KEY (` + "`id`" + `),
    KEY ` + "`idx_exp_type`" + ` (` + "`experiment_key`" + `, ` + "`event_type`" + `, ` + "`created_at`" + `)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb3 COMMENT='RD022 ab event';
`
}

type Layer struct {
	ID          uint64
	LayerKey    string
	Name        string
	Salt        string
	Description string
	CreatedAt   uint64
	UpdatedAt   uint64
}

type Experiment struct {
	ID              uint64
	ExperimentKey   string
	Name            string
	LayerKey        string
	TrafficPercent  uint32
	ExpStatus       string
	VersionsJSON    string
	AudienceJSON    string
	CreatedAt       uint64
	UpdatedAt       uint64
}

type Whitelist struct {
	ID            uint64
	ExperimentKey string
	DecisionID    string
	VariantKey    string
	CreatedAt     uint64
	UpdatedAt     uint64
}

type Event struct {
	ID            uint64
	DecisionID    string
	ExperimentKey string
	VariantKey    string
	EventType     string
	MetricKey     string
	Value         int64
	CreatedAt     uint64
}

type EventAgg struct {
	VariantKey string
	EventType  string
	MetricKey  string
	Total      int64
}

type Repo interface {
	CreateTable() error
	ListLayers() ([]*Layer, error)
	GetLayer(key string) (*Layer, error)
	InsertLayer(l *Layer) (uint64, error)
	UpdateLayer(l *Layer) error
	SoftDeleteLayer(key string) error
	CountExperimentsInLayer(layerKey string) (int, error)

	ListExperiments(layerKey string) ([]*Experiment, error)
	GetExperiment(key string) (*Experiment, error)
	InsertExperiment(e *Experiment) (uint64, error)
	UpdateExperiment(e *Experiment) error
	UpdateExperimentStatus(key, status string) error
	SoftDeleteExperiment(key string) error
	ListRunningByLayer(layerKey string) ([]*Experiment, error)
	ListAssignable() ([]*Experiment, error)

	ListWhitelist(experimentKey string) ([]*Whitelist, error)
	GetWhitelist(experimentKey, decisionID string) (*Whitelist, error)
	UpsertWhitelist(w *Whitelist) error
	SoftDeleteWhitelist(experimentKey, decisionID string) error

	InsertEvent(ev *Event) error
	AggregateEvents(experimentKey string) ([]*EventAgg, error)
}

type SqlRepo struct {
	db *sql.DB
}

func NewSqlRepo(db *sql.DB) *SqlRepo { return &SqlRepo{db: db} }

func (r *SqlRepo) ok() bool { return r != nil && r.db != nil }

func nowMS() uint64 { return uint64(time.Now().UnixMilli()) }

func (r *SqlRepo) CreateTable() error {
	if !r.ok() {
		return fmt.Errorf("abtest repo db nil")
	}
	for _, ddl := range []string{
		CreateLayerTableDDL(),
		CreateExperimentTableDDL(),
		CreateWhitelistTableDDL(),
		CreateEventTableDDL(),
	} {
		if _, err := r.db.Exec(ddl); err != nil {
			return err
		}
	}
	return nil
}

func (r *SqlRepo) ListLayers() ([]*Layer, error) {
	if !r.ok() {
		return nil, fmt.Errorf("abtest repo db nil")
	}
	rows, err := r.db.Query(`SELECT id, layer_key, name, salt, description, created_at, updated_at
		FROM ab_layer WHERE status=1 AND deleted_at=0 ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Layer
	for rows.Next() {
		var l Layer
		if err := rows.Scan(&l.ID, &l.LayerKey, &l.Name, &l.Salt, &l.Description, &l.CreatedAt, &l.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, &l)
	}
	return out, rows.Err()
}

func (r *SqlRepo) GetLayer(key string) (*Layer, error) {
	if !r.ok() {
		return nil, fmt.Errorf("abtest repo db nil")
	}
	var l Layer
	err := r.db.QueryRow(`SELECT id, layer_key, name, salt, description, created_at, updated_at
		FROM ab_layer WHERE layer_key=? AND status=1 AND deleted_at=0`, key).
		Scan(&l.ID, &l.LayerKey, &l.Name, &l.Salt, &l.Description, &l.CreatedAt, &l.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &l, nil
}

func (r *SqlRepo) InsertLayer(l *Layer) (uint64, error) {
	if !r.ok() {
		return 0, fmt.Errorf("abtest repo db nil")
	}
	ts := nowMS()
	res, err := r.db.Exec(`INSERT INTO ab_layer(layer_key,name,salt,description,status,deleted_at,created_at,updated_at)
		VALUES(?,?,?,?,1,0,?,?)`, l.LayerKey, l.Name, l.Salt, l.Description, ts, ts)
	if err != nil {
		return 0, err
	}
	id, _ := res.LastInsertId()
	return uint64(id), nil
}

func (r *SqlRepo) UpdateLayer(l *Layer) error {
	if !r.ok() {
		return fmt.Errorf("abtest repo db nil")
	}
	_, err := r.db.Exec(`UPDATE ab_layer SET name=?, description=?, updated_at=? WHERE layer_key=? AND deleted_at=0`,
		l.Name, l.Description, nowMS(), l.LayerKey)
	return err
}

func (r *SqlRepo) SoftDeleteLayer(key string) error {
	if !r.ok() {
		return fmt.Errorf("abtest repo db nil")
	}
	ts := nowMS()
	_, err := r.db.Exec(`UPDATE ab_layer SET status=0, deleted_at=?, updated_at=? WHERE layer_key=? AND deleted_at=0`, ts, ts, key)
	return err
}

func (r *SqlRepo) CountExperimentsInLayer(layerKey string) (int, error) {
	if !r.ok() {
		return 0, fmt.Errorf("abtest repo db nil")
	}
	var n int
	err := r.db.QueryRow(`SELECT COUNT(1) FROM ab_experiment WHERE layer_key=? AND status=1 AND deleted_at=0`, layerKey).Scan(&n)
	return n, err
}

func scanExperiment(rows interface {
	Scan(dest ...any) error
}) (*Experiment, error) {
	var e Experiment
	err := rows.Scan(&e.ID, &e.ExperimentKey, &e.Name, &e.LayerKey, &e.TrafficPercent, &e.ExpStatus,
		&e.VersionsJSON, &e.AudienceJSON, &e.CreatedAt, &e.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &e, nil
}

const expCols = `id, experiment_key, name, layer_key, traffic_percent, exp_status, versions_json, audience_json, created_at, updated_at`

func (r *SqlRepo) ListExperiments(layerKey string) ([]*Experiment, error) {
	if !r.ok() {
		return nil, fmt.Errorf("abtest repo db nil")
	}
	q := `SELECT ` + expCols + ` FROM ab_experiment WHERE status=1 AND deleted_at=0`
	var args []any
	if strings.TrimSpace(layerKey) != "" {
		q += ` AND layer_key=?`
		args = append(args, layerKey)
	}
	q += ` ORDER BY id ASC`
	rows, err := r.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Experiment
	for rows.Next() {
		e, err := scanExperiment(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (r *SqlRepo) GetExperiment(key string) (*Experiment, error) {
	if !r.ok() {
		return nil, fmt.Errorf("abtest repo db nil")
	}
	row := r.db.QueryRow(`SELECT `+expCols+` FROM ab_experiment WHERE experiment_key=? AND status=1 AND deleted_at=0`, key)
	e, err := scanExperiment(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return e, err
}

func (r *SqlRepo) InsertExperiment(e *Experiment) (uint64, error) {
	if !r.ok() {
		return 0, fmt.Errorf("abtest repo db nil")
	}
	ts := nowMS()
	res, err := r.db.Exec(`INSERT INTO ab_experiment(experiment_key,name,layer_key,traffic_percent,exp_status,versions_json,audience_json,status,deleted_at,created_at,updated_at)
		VALUES(?,?,?,?,?,?,?,1,0,?,?)`,
		e.ExperimentKey, e.Name, e.LayerKey, e.TrafficPercent, e.ExpStatus, e.VersionsJSON, e.AudienceJSON, ts, ts)
	if err != nil {
		return 0, err
	}
	id, _ := res.LastInsertId()
	return uint64(id), nil
}

func (r *SqlRepo) UpdateExperiment(e *Experiment) error {
	if !r.ok() {
		return fmt.Errorf("abtest repo db nil")
	}
	_, err := r.db.Exec(`UPDATE ab_experiment SET name=?, layer_key=?, traffic_percent=?, exp_status=?, versions_json=?, audience_json=?, updated_at=?
		WHERE experiment_key=? AND deleted_at=0`,
		e.Name, e.LayerKey, e.TrafficPercent, e.ExpStatus, e.VersionsJSON, e.AudienceJSON, nowMS(), e.ExperimentKey)
	return err
}

func (r *SqlRepo) UpdateExperimentStatus(key, status string) error {
	if !r.ok() {
		return fmt.Errorf("abtest repo db nil")
	}
	_, err := r.db.Exec(`UPDATE ab_experiment SET exp_status=?, updated_at=? WHERE experiment_key=? AND deleted_at=0`,
		status, nowMS(), key)
	return err
}

func (r *SqlRepo) SoftDeleteExperiment(key string) error {
	if !r.ok() {
		return fmt.Errorf("abtest repo db nil")
	}
	ts := nowMS()
	_, err := r.db.Exec(`UPDATE ab_experiment SET status=0, deleted_at=?, updated_at=? WHERE experiment_key=? AND deleted_at=0`, ts, ts, key)
	return err
}

func (r *SqlRepo) ListRunningByLayer(layerKey string) ([]*Experiment, error) {
	if !r.ok() {
		return nil, fmt.Errorf("abtest repo db nil")
	}
	rows, err := r.db.Query(`SELECT `+expCols+` FROM ab_experiment
		WHERE layer_key=? AND exp_status='running' AND status=1 AND deleted_at=0 ORDER BY id ASC`, layerKey)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Experiment
	for rows.Next() {
		e, err := scanExperiment(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (r *SqlRepo) ListAssignable() ([]*Experiment, error) {
	if !r.ok() {
		return nil, fmt.Errorf("abtest repo db nil")
	}
	rows, err := r.db.Query(`SELECT ` + expCols + ` FROM ab_experiment
		WHERE exp_status IN ('running','debug') AND status=1 AND deleted_at=0 ORDER BY layer_key ASC, id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Experiment
	for rows.Next() {
		e, err := scanExperiment(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (r *SqlRepo) ListWhitelist(experimentKey string) ([]*Whitelist, error) {
	if !r.ok() {
		return nil, fmt.Errorf("abtest repo db nil")
	}
	rows, err := r.db.Query(`SELECT id, experiment_key, decision_id, variant_key, created_at, updated_at
		FROM ab_whitelist WHERE experiment_key=? AND status=1 AND deleted_at=0 ORDER BY id ASC`, experimentKey)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Whitelist
	for rows.Next() {
		var w Whitelist
		if err := rows.Scan(&w.ID, &w.ExperimentKey, &w.DecisionID, &w.VariantKey, &w.CreatedAt, &w.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, &w)
	}
	return out, rows.Err()
}

func (r *SqlRepo) GetWhitelist(experimentKey, decisionID string) (*Whitelist, error) {
	if !r.ok() {
		return nil, fmt.Errorf("abtest repo db nil")
	}
	var w Whitelist
	err := r.db.QueryRow(`SELECT id, experiment_key, decision_id, variant_key, created_at, updated_at
		FROM ab_whitelist WHERE experiment_key=? AND decision_id=? AND status=1 AND deleted_at=0`,
		experimentKey, decisionID).
		Scan(&w.ID, &w.ExperimentKey, &w.DecisionID, &w.VariantKey, &w.CreatedAt, &w.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &w, nil
}

func (r *SqlRepo) UpsertWhitelist(w *Whitelist) error {
	if !r.ok() {
		return fmt.Errorf("abtest repo db nil")
	}
	old, err := r.GetWhitelist(w.ExperimentKey, w.DecisionID)
	if err != nil {
		return err
	}
	ts := nowMS()
	if old != nil {
		_, err = r.db.Exec(`UPDATE ab_whitelist SET variant_key=?, updated_at=? WHERE id=?`, w.VariantKey, ts, old.ID)
		return err
	}
	_, err = r.db.Exec(`INSERT INTO ab_whitelist(experiment_key,decision_id,variant_key,status,deleted_at,created_at,updated_at)
		VALUES(?,?,?,1,0,?,?)`, w.ExperimentKey, w.DecisionID, w.VariantKey, ts, ts)
	return err
}

func (r *SqlRepo) SoftDeleteWhitelist(experimentKey, decisionID string) error {
	if !r.ok() {
		return fmt.Errorf("abtest repo db nil")
	}
	ts := nowMS()
	_, err := r.db.Exec(`UPDATE ab_whitelist SET status=0, deleted_at=?, updated_at=?
		WHERE experiment_key=? AND decision_id=? AND deleted_at=0`, ts, ts, experimentKey, decisionID)
	return err
}

func (r *SqlRepo) InsertEvent(ev *Event) error {
	if !r.ok() {
		return fmt.Errorf("abtest repo db nil")
	}
	ts := nowMS()
	_, err := r.db.Exec(`INSERT INTO ab_event(decision_id,experiment_key,variant_key,event_type,metric_key,value,status,deleted_at,created_at)
		VALUES(?,?,?,?,?,?,1,0,?)`,
		ev.DecisionID, ev.ExperimentKey, ev.VariantKey, ev.EventType, ev.MetricKey, ev.Value, ts)
	return err
}

func (r *SqlRepo) AggregateEvents(experimentKey string) ([]*EventAgg, error) {
	if !r.ok() {
		return nil, fmt.Errorf("abtest repo db nil")
	}
	rows, err := r.db.Query(`SELECT variant_key, event_type, metric_key, SUM(value)
		FROM ab_event WHERE experiment_key=? AND status=1 AND deleted_at=0
		GROUP BY variant_key, event_type, metric_key`, experimentKey)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*EventAgg
	for rows.Next() {
		var a EventAgg
		if err := rows.Scan(&a.VariantKey, &a.EventType, &a.MetricKey, &a.Total); err != nil {
			return nil, err
		}
		out = append(out, &a)
	}
	return out, rows.Err()
}
