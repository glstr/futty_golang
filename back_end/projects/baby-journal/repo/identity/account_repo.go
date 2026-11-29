package identity

import (
	"database/sql"
	"fmt"
)

const (
	UserAccountTableName = "user_account"
	UserSessionTableName = "user_session"
)

type UserAccount struct {
	ID           uint64 `json:"id"`
	Username     string `json:"username"`
	UsernameKey  string `json:"username_key"`
	Identity     uint8  `json:"identity"`
	PasswordHash string `json:"-"`
	CreatedAt    uint64 `json:"created_at"`
	DeletedAt    uint64 `json:"deleted_at"`
}

type UserSession struct {
	ID        uint64
	UserID    uint64
	Token     string
	ExpireAt  uint64
	CreatedAt uint64
}

const createUserAccountTableDDL = `
CREATE TABLE IF NOT EXISTS ` + "`user_account`" + ` (
    ` + "`id`" + `            BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '账号唯一 ID',
    ` + "`username`" + `      VARCHAR(32)     NOT NULL                COMMENT '展示用户名',
    ` + "`username_key`" + `  VARCHAR(32)     NOT NULL                COMMENT '小写用户名，用来判重',
    ` + "`identity`" + `      TINYINT UNSIGNED NOT NULL               COMMENT '1爸爸 2妈妈 3爷爷 4奶奶 5姥姥 6姥爷 7宠物',
    ` + "`password_hash`" + ` VARCHAR(128)    NOT NULL                COMMENT 'bcrypt',
    ` + "`created_at`" + `    BIGINT UNSIGNED NOT NULL                COMMENT 'unix ms',
    ` + "`deleted_at`" + `    BIGINT UNSIGNED NOT NULL DEFAULT 0      COMMENT '0=有效',
    PRIMARY KEY (` + "`id`" + `),
    UNIQUE KEY ` + "`uk_username`" + ` (` + "`username_key`" + `)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb3 COMMENT='RD005 F21 账号';
`

const createUserSessionTableDDL = `
CREATE TABLE IF NOT EXISTS ` + "`user_session`" + ` (
    ` + "`id`" + `         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    ` + "`user_id`" + `    BIGINT UNSIGNED NOT NULL,
    ` + "`token`" + `      CHAR(64)        NOT NULL,
    ` + "`expire_at`" + `  BIGINT UNSIGNED NOT NULL,
    ` + "`created_at`" + ` BIGINT UNSIGNED NOT NULL,
    PRIMARY KEY (` + "`id`" + `),
    UNIQUE KEY ` + "`uk_token`" + ` (` + "`token`" + `),
    KEY ` + "`idx_user`" + ` (` + "`user_id`" + `)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb3 COMMENT='RD005 F21 登录态';
`

type AccountRepo interface {
	CreateTables() error
	InsertAccount(a *UserAccount) (uint64, error)
	GetByUsernameKey(key string) (*UserAccount, error)
	GetByID(id uint64) (*UserAccount, error)
	InsertSession(s *UserSession) error
	GetSession(token string, nowMs uint64) (*UserSession, error)
	DeleteSession(token string) error
}

type AccountRepoSql struct {
	db *sql.DB
}

func NewAccountRepoSql(db *sql.DB) *AccountRepoSql {
	return &AccountRepoSql{db: db}
}

func (r *AccountRepoSql) ok() bool {
	return r != nil && r.db != nil
}

func (r *AccountRepoSql) CreateTables() error {
	if !r.ok() {
		return fmt.Errorf("account repo db nil")
	}
	if _, err := r.db.Exec(createUserAccountTableDDL); err != nil {
		return err
	}
	_, err := r.db.Exec(createUserSessionTableDDL)
	return err
}

func (r *AccountRepoSql) InsertAccount(a *UserAccount) (uint64, error) {
	if !r.ok() {
		return 0, fmt.Errorf("account repo db nil")
	}
	res, err := r.db.Exec(
		"INSERT INTO `user_account` (`username`,`username_key`,`identity`,`password_hash`,`created_at`,`deleted_at`) VALUES (?,?,?,?,?,0)",
		a.Username, a.UsernameKey, a.Identity, a.PasswordHash, a.CreatedAt,
	)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil || id <= 0 {
		return 0, err
	}
	return uint64(id), nil
}

func (r *AccountRepoSql) GetByUsernameKey(key string) (*UserAccount, error) {
	return r.scanOne("SELECT `id`,`username`,`username_key`,`identity`,`password_hash`,`created_at`,`deleted_at` FROM `user_account` WHERE `username_key`=? AND `deleted_at`=0 LIMIT 1", key)
}

func (r *AccountRepoSql) GetByID(id uint64) (*UserAccount, error) {
	return r.scanOne("SELECT `id`,`username`,`username_key`,`identity`,`password_hash`,`created_at`,`deleted_at` FROM `user_account` WHERE `id`=? AND `deleted_at`=0 LIMIT 1", id)
}

func (r *AccountRepoSql) scanOne(query string, arg interface{}) (*UserAccount, error) {
	if !r.ok() {
		return nil, fmt.Errorf("account repo db nil")
	}
	var a UserAccount
	err := r.db.QueryRow(query, arg).Scan(&a.ID, &a.Username, &a.UsernameKey, &a.Identity, &a.PasswordHash, &a.CreatedAt, &a.DeletedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *AccountRepoSql) InsertSession(s *UserSession) error {
	if !r.ok() {
		return fmt.Errorf("account repo db nil")
	}
	_, err := r.db.Exec(
		"INSERT INTO `user_session` (`user_id`,`token`,`expire_at`,`created_at`) VALUES (?,?,?,?)",
		s.UserID, s.Token, s.ExpireAt, s.CreatedAt,
	)
	return err
}

func (r *AccountRepoSql) GetSession(token string, nowMs uint64) (*UserSession, error) {
	if !r.ok() {
		return nil, fmt.Errorf("account repo db nil")
	}
	var s UserSession
	err := r.db.QueryRow(
		"SELECT `id`,`user_id`,`token`,`expire_at`,`created_at` FROM `user_session` WHERE `token`=? AND `expire_at`>? LIMIT 1",
		token, nowMs,
	).Scan(&s.ID, &s.UserID, &s.Token, &s.ExpireAt, &s.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *AccountRepoSql) DeleteSession(token string) error {
	if !r.ok() {
		return fmt.Errorf("account repo db nil")
	}
	_, err := r.db.Exec("DELETE FROM `user_session` WHERE `token`=?", token)
	return err
}
