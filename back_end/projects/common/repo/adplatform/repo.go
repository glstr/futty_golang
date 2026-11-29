package adplatform

import (
	"database/sql"
	"fmt"
	"strings"
)

const (
	AccountTable = "ad_network_account"
	RevenueTable = "ad_revenue_daily"
)

const createAccountDDL = `
CREATE TABLE IF NOT EXISTS ` + "`ad_network_account`" + ` (
    ` + "`id`" + `               BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    ` + "`network`" + `          VARCHAR(32) NOT NULL,
    ` + "`display_name`" + `     VARCHAR(80) NOT NULL,
    ` + "`external_id`" + `      VARCHAR(128) NOT NULL DEFAULT '',
    ` + "`credential_text`" + `  TEXT NOT NULL,
    ` + "`status`" + `           TINYINT UNSIGNED NOT NULL DEFAULT 1,
    ` + "`deleted_at`" + `       BIGINT UNSIGNED NOT NULL DEFAULT 0,
    ` + "`created_at`" + `       BIGINT UNSIGNED NOT NULL,
    ` + "`updated_at`" + `       BIGINT UNSIGNED NOT NULL,
    ` + "`last_sync_at`" + `     BIGINT UNSIGNED NOT NULL DEFAULT 0,
    ` + "`last_sync_error`" + `  VARCHAR(500) NOT NULL DEFAULT '',
    PRIMARY KEY (` + "`id`" + `),
    KEY ` + "`idx_network`" + ` (` + "`network`" + `, ` + "`deleted_at`" + `)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb3 COMMENT='RD014 ad network account';
`

const createRevenueDDL = `
CREATE TABLE IF NOT EXISTS ` + "`ad_revenue_daily`" + ` (
    ` + "`id`" + `              BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    ` + "`account_id`" + `      BIGINT UNSIGNED NOT NULL,
    ` + "`network`" + `         VARCHAR(32) NOT NULL,
    ` + "`stat_date`" + `       CHAR(10) NOT NULL,
    ` + "`placement`" + `       VARCHAR(128) NOT NULL DEFAULT '',
    ` + "`country`" + `         VARCHAR(8) NOT NULL DEFAULT '',
    ` + "`impressions`" + `     BIGINT UNSIGNED NOT NULL DEFAULT 0,
    ` + "`clicks`" + `          BIGINT UNSIGNED NOT NULL DEFAULT 0,
    ` + "`requests`" + `        BIGINT UNSIGNED NOT NULL DEFAULT 0,
    ` + "`revenue_cents`" + `   BIGINT NOT NULL DEFAULT 0,
    ` + "`currency`" + `        VARCHAR(8) NOT NULL DEFAULT 'USD',
    ` + "`source`" + `          VARCHAR(16) NOT NULL DEFAULT 'api',
    ` + "`status`" + `          TINYINT UNSIGNED NOT NULL DEFAULT 1,
    ` + "`deleted_at`" + `      BIGINT UNSIGNED NOT NULL DEFAULT 0,
    ` + "`created_at`" + `      BIGINT UNSIGNED NOT NULL,
    ` + "`updated_at`" + `      BIGINT UNSIGNED NOT NULL,
    PRIMARY KEY (` + "`id`" + `),
    UNIQUE KEY ` + "`uk_row`" + ` (` + "`account_id`" + `, ` + "`stat_date`" + `, ` + "`placement`" + `, ` + "`country`" + `),
    KEY ` + "`idx_date_network`" + ` (` + "`stat_date`" + `, ` + "`network`" + `)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb3 COMMENT='RD014 daily ad revenue';
`

func CreateAccountTableDDL() string { return createAccountDDL }
func CreateRevenueTableDDL() string { return createRevenueDDL }

type Account struct {
	ID             uint64
	Network        string
	DisplayName    string
	ExternalID     string
	CredentialText string
	Status         uint8
	DeletedAt      uint64
	CreatedAt      uint64
	UpdatedAt      uint64
	LastSyncAt     uint64
	LastSyncError  string
}

type Revenue struct {
	ID           uint64
	AccountID    uint64
	Network      string
	StatDate     string
	Placement    string
	Country      string
	Impressions  uint64
	Clicks       uint64
	Requests     uint64
	RevenueCents int64
	Currency     string
	Source       string
	AccountName  string
}

type RevenueQuery struct {
	AccountID uint64
	Network   string
	Start     string
	End       string
}

type RevenueAgg struct {
	StatDate     string
	Network      string
	Impressions  uint64
	Clicks       uint64
	Requests     uint64
	RevenueCents int64
}

type Repo interface {
	CreateTable() error
	InsertAccount(a *Account) (uint64, error)
	UpdateAccount(a *Account) error
	GetAccount(id uint64) (*Account, error)
	FindByExternal(network, externalID string) (*Account, error)
	ListAccounts() ([]*Account, error)
	SoftDeleteAccount(id, now uint64) error
	TouchSync(id, now uint64, errMsg string) error
	UpsertRevenue(rows []Revenue, now uint64) error
	Totals(q RevenueQuery) (RevenueAgg, error)
	ByNetwork(q RevenueQuery) ([]RevenueAgg, error)
	ByDay(q RevenueQuery) ([]RevenueAgg, error)
	Details(q RevenueQuery, limit int) ([]Revenue, error)
	Currencies(q RevenueQuery) ([]string, error)
}

type SqlRepo struct {
	db *sql.DB
}

func NewSqlRepo(db *sql.DB) *SqlRepo { return &SqlRepo{db: db} }

func (r *SqlRepo) ok() bool { return r != nil && r.db != nil }

func (r *SqlRepo) CreateTable() error {
	if !r.ok() {
		return fmt.Errorf("adplatform repo db nil")
	}
	if _, err := r.db.Exec(createAccountDDL); err != nil {
		return err
	}
	_, err := r.db.Exec(createRevenueDDL)
	return err
}

func (r *SqlRepo) InsertAccount(a *Account) (uint64, error) {
	if !r.ok() {
		return 0, fmt.Errorf("adplatform repo db nil")
	}
	res, err := r.db.Exec(
		`INSERT INTO ad_network_account
		 (network, display_name, external_id, credential_text, status, deleted_at, created_at, updated_at, last_sync_at, last_sync_error)
		 VALUES (?, ?, ?, ?, 1, 0, ?, ?, 0, '')`,
		a.Network, a.DisplayName, a.ExternalID, a.CredentialText, a.CreatedAt, a.UpdatedAt,
	)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	return uint64(id), err
}

func (r *SqlRepo) UpdateAccount(a *Account) error {
	if !r.ok() {
		return fmt.Errorf("adplatform repo db nil")
	}
	_, err := r.db.Exec(
		`UPDATE ad_network_account
		 SET network=?, display_name=?, external_id=?, credential_text=?, updated_at=?
		 WHERE id=? AND deleted_at=0`,
		a.Network, a.DisplayName, a.ExternalID, a.CredentialText, a.UpdatedAt, a.ID,
	)
	return err
}

func (r *SqlRepo) GetAccount(id uint64) (*Account, error) {
	if !r.ok() {
		return nil, fmt.Errorf("adplatform repo db nil")
	}
	row := r.db.QueryRow(
		`SELECT id, network, display_name, external_id, credential_text, status, deleted_at, created_at, updated_at, last_sync_at, last_sync_error
		 FROM ad_network_account WHERE id=? AND deleted_at=0`, id)
	return scanAccount(row)
}

func (r *SqlRepo) FindByExternal(network, externalID string) (*Account, error) {
	if !r.ok() {
		return nil, fmt.Errorf("adplatform repo db nil")
	}
	row := r.db.QueryRow(
		`SELECT id, network, display_name, external_id, credential_text, status, deleted_at, created_at, updated_at, last_sync_at, last_sync_error
		 FROM ad_network_account WHERE network=? AND external_id=? AND deleted_at=0 LIMIT 1`,
		network, externalID)
	return scanAccount(row)
}

func (r *SqlRepo) ListAccounts() ([]*Account, error) {
	if !r.ok() {
		return nil, fmt.Errorf("adplatform repo db nil")
	}
	rows, err := r.db.Query(
		`SELECT id, network, display_name, external_id, credential_text, status, deleted_at, created_at, updated_at, last_sync_at, last_sync_error
		 FROM ad_network_account WHERE deleted_at=0 ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Account
	for rows.Next() {
		a, err := scanAccount(rows)
		if err != nil {
			return nil, err
		}
		if a != nil {
			out = append(out, a)
		}
	}
	return out, rows.Err()
}

func (r *SqlRepo) SoftDeleteAccount(id, now uint64) error {
	if !r.ok() {
		return fmt.Errorf("adplatform repo db nil")
	}
	_, err := r.db.Exec(
		`UPDATE ad_network_account SET status=0, deleted_at=?, updated_at=? WHERE id=? AND deleted_at=0`,
		now, now, id)
	return err
}

func (r *SqlRepo) TouchSync(id, now uint64, errMsg string) error {
	if !r.ok() {
		return fmt.Errorf("adplatform repo db nil")
	}
	if len(errMsg) > 500 {
		errMsg = errMsg[:500]
	}
	_, err := r.db.Exec(
		`UPDATE ad_network_account SET last_sync_at=?, last_sync_error=?, updated_at=? WHERE id=? AND deleted_at=0`,
		now, errMsg, now, id)
	return err
}

func (r *SqlRepo) UpsertRevenue(rows []Revenue, now uint64) error {
	if !r.ok() {
		return fmt.Errorf("adplatform repo db nil")
	}
	if len(rows) == 0 {
		return nil
	}
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	stmt, err := tx.Prepare(`
		INSERT INTO ad_revenue_daily
		 (account_id, network, stat_date, placement, country, impressions, clicks, requests, revenue_cents, currency, source, status, deleted_at, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 1, 0, ?, ?)
		 ON DUPLICATE KEY UPDATE
		   network=VALUES(network), impressions=VALUES(impressions), clicks=VALUES(clicks), requests=VALUES(requests),
		   revenue_cents=VALUES(revenue_cents), currency=VALUES(currency), source=VALUES(source),
		   status=1, deleted_at=0, updated_at=VALUES(updated_at)`)
	if err != nil {
		_ = tx.Rollback()
		return err
	}
	defer stmt.Close()
	for _, row := range rows {
		cur := row.Currency
		if cur == "" {
			cur = "USD"
		}
		src := row.Source
		if src == "" {
			src = "api"
		}
		if _, err := stmt.Exec(row.AccountID, row.Network, row.StatDate, row.Placement, row.Country,
			row.Impressions, row.Clicks, row.Requests, row.RevenueCents, cur, src, now, now); err != nil {
			_ = tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}

func (r *SqlRepo) Totals(q RevenueQuery) (RevenueAgg, error) {
	where, args := revenueWhere(q)
	row := r.db.QueryRow(`SELECT COALESCE(SUM(r.impressions),0), COALESCE(SUM(r.clicks),0), COALESCE(SUM(r.requests),0), COALESCE(SUM(r.revenue_cents),0)
		FROM ad_revenue_daily r JOIN ad_network_account a ON a.id=r.account_id WHERE `+where, args...)
	var agg RevenueAgg
	err := row.Scan(&agg.Impressions, &agg.Clicks, &agg.Requests, &agg.RevenueCents)
	return agg, err
}

func (r *SqlRepo) ByNetwork(q RevenueQuery) ([]RevenueAgg, error) {
	where, args := revenueWhere(q)
	rows, err := r.db.Query(`SELECT r.network, COALESCE(SUM(r.impressions),0), COALESCE(SUM(r.clicks),0), COALESCE(SUM(r.requests),0), COALESCE(SUM(r.revenue_cents),0)
		FROM ad_revenue_daily r JOIN ad_network_account a ON a.id=r.account_id WHERE `+where+` GROUP BY r.network ORDER BY r.network`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []RevenueAgg
	for rows.Next() {
		var agg RevenueAgg
		if err := rows.Scan(&agg.Network, &agg.Impressions, &agg.Clicks, &agg.Requests, &agg.RevenueCents); err != nil {
			return nil, err
		}
		out = append(out, agg)
	}
	return out, rows.Err()
}

func (r *SqlRepo) ByDay(q RevenueQuery) ([]RevenueAgg, error) {
	where, args := revenueWhere(q)
	rows, err := r.db.Query(`SELECT r.stat_date, r.network, COALESCE(SUM(r.impressions),0), COALESCE(SUM(r.clicks),0), COALESCE(SUM(r.requests),0), COALESCE(SUM(r.revenue_cents),0)
		FROM ad_revenue_daily r JOIN ad_network_account a ON a.id=r.account_id WHERE `+where+` GROUP BY r.stat_date, r.network ORDER BY r.stat_date, r.network`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []RevenueAgg
	for rows.Next() {
		var agg RevenueAgg
		if err := rows.Scan(&agg.StatDate, &agg.Network, &agg.Impressions, &agg.Clicks, &agg.Requests, &agg.RevenueCents); err != nil {
			return nil, err
		}
		out = append(out, agg)
	}
	return out, rows.Err()
}

func (r *SqlRepo) Details(q RevenueQuery, limit int) ([]Revenue, error) {
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	where, args := revenueWhere(q)
	args = append(args, limit)
	rows, err := r.db.Query(`SELECT r.id, r.account_id, a.display_name, r.network, r.stat_date, r.placement, r.country,
		r.impressions, r.clicks, r.requests, r.revenue_cents, r.currency, r.source
		FROM ad_revenue_daily r JOIN ad_network_account a ON a.id=r.account_id
		WHERE `+where+` ORDER BY r.stat_date DESC, r.revenue_cents DESC LIMIT ?`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Revenue
	for rows.Next() {
		var row Revenue
		if err := rows.Scan(&row.ID, &row.AccountID, &row.AccountName, &row.Network, &row.StatDate, &row.Placement, &row.Country,
			&row.Impressions, &row.Clicks, &row.Requests, &row.RevenueCents, &row.Currency, &row.Source); err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

func (r *SqlRepo) Currencies(q RevenueQuery) ([]string, error) {
	where, args := revenueWhere(q)
	rows, err := r.db.Query(`SELECT DISTINCT r.currency FROM ad_revenue_daily r JOIN ad_network_account a ON a.id=r.account_id WHERE `+where+` ORDER BY r.currency`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var c string
		if err := rows.Scan(&c); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func revenueWhere(q RevenueQuery) (string, []any) {
	cond := []string{"r.deleted_at=0", "r.status=1", "a.deleted_at=0", "a.status=1"}
	var args []any
	if q.Start != "" {
		cond = append(cond, "r.stat_date>=?")
		args = append(args, q.Start)
	}
	if q.End != "" {
		cond = append(cond, "r.stat_date<=?")
		args = append(args, q.End)
	}
	if q.Network != "" {
		cond = append(cond, "r.network=?")
		args = append(args, q.Network)
	}
	if q.AccountID != 0 {
		cond = append(cond, "r.account_id=?")
		args = append(args, q.AccountID)
	}
	return strings.Join(cond, " AND "), args
}

type scanner interface {
	Scan(dest ...any) error
}

func scanAccount(row scanner) (*Account, error) {
	a := &Account{}
	err := row.Scan(&a.ID, &a.Network, &a.DisplayName, &a.ExternalID, &a.CredentialText, &a.Status, &a.DeletedAt, &a.CreatedAt, &a.UpdatedAt, &a.LastSyncAt, &a.LastSyncError)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return a, nil
}
