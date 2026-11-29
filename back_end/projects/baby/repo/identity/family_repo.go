package identity

import (
	"database/sql"
	"fmt"
)

const (
	FamilyMemberTableName = "family_member"
	InviteTokenTableName  = "invite_token"
)

type FamilyMember struct {
	ID        uint64
	JournalID uint64
	UserID    uint64
	Role      uint8
	Nickname  string
	JoinedAt  uint64
	RemovedAt uint64
	RemovedBy uint64
}

type Invite struct {
	ID         uint64
	JournalID  uint64
	InviteRole uint8
	Token      string
	VerifyCode string
	ExpireAt   uint64
	UsedBy     uint64
	FailCount  uint8
	CreatedBy  uint64
	CreatedAt  uint64
}

const createFamilyMemberTableDDL = `
CREATE TABLE IF NOT EXISTS ` + "`family_member`" + ` (
    ` + "`id`" + `          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    ` + "`journal_id`" + `  BIGINT UNSIGNED NOT NULL,
    ` + "`user_id`" + `     BIGINT UNSIGNED NOT NULL,
    ` + "`role`" + `        TINYINT UNSIGNED NOT NULL COMMENT '1 owner 2 member 3 readonly',
    ` + "`nickname`" + `    VARCHAR(64) NOT NULL,
    ` + "`joined_at`" + `   BIGINT UNSIGNED NOT NULL,
    ` + "`removed_at`" + `  BIGINT UNSIGNED NOT NULL DEFAULT 0,
    ` + "`removed_by`" + `  BIGINT UNSIGNED NOT NULL DEFAULT 0,
    PRIMARY KEY (` + "`id`" + `),
    UNIQUE KEY ` + "`uk_journal_user`" + ` (` + "`journal_id`" + `, ` + "`user_id`" + `, ` + "`removed_at`" + `),
    KEY ` + "`idx_user`" + ` (` + "`user_id`" + `, ` + "`removed_at`" + `)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb3 COMMENT='RD005 F08 家人';
`

const createInviteTokenTableDDL = `
CREATE TABLE IF NOT EXISTS ` + "`invite_token`" + ` (
    ` + "`id`" + `           BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    ` + "`journal_id`" + `   BIGINT UNSIGNED NOT NULL,
    ` + "`invite_role`" + `  TINYINT UNSIGNED NOT NULL,
    ` + "`token`" + `        CHAR(32) NOT NULL,
    ` + "`verify_code`" + `  CHAR(6) NOT NULL,
    ` + "`expire_at`" + `    BIGINT UNSIGNED NOT NULL,
    ` + "`used_by`" + `      BIGINT UNSIGNED NOT NULL DEFAULT 0,
    ` + "`fail_count`" + `   TINYINT UNSIGNED NOT NULL DEFAULT 0,
    ` + "`created_by`" + `   BIGINT UNSIGNED NOT NULL,
    ` + "`created_at`" + `   BIGINT UNSIGNED NOT NULL,
    PRIMARY KEY (` + "`id`" + `),
    UNIQUE KEY ` + "`uk_token`" + ` (` + "`token`" + `),
    KEY ` + "`idx_expire`" + ` (` + "`expire_at`" + `)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb3 COMMENT='RD005 F08 邀请';
`

type FamilyRepo interface {
	CreateTables() error
	InsertMember(m *FamilyMember) error
	GetActive(journalID, userID uint64) (*FamilyMember, error)
	ListActive(journalID uint64) ([]*FamilyMember, error)
	JournalIDsByUser(userID uint64) ([]uint64, error)
	Remove(journalID, userID, by, now uint64) error
	UpdateRole(journalID, userID uint64, role uint8) error
	InsertInvite(inv *Invite) error
	GetInvite(token string) (*Invite, error)
	IncFail(id uint64) (uint8, error)
	MarkUsed(id, userID, now uint64) error
	Expire(id, now uint64) error
	Username(userID uint64) (string, error)
}

type FamilyRepoSql struct {
	db *sql.DB
}

func NewFamilyRepoSql(db *sql.DB) *FamilyRepoSql {
	return &FamilyRepoSql{db: db}
}

func (r *FamilyRepoSql) ok() bool {
	return r != nil && r.db != nil
}

func (r *FamilyRepoSql) CreateTables() error {
	if !r.ok() {
		return fmt.Errorf("family repo db nil")
	}
	if _, err := r.db.Exec(createFamilyMemberTableDDL); err != nil {
		return err
	}
	_, err := r.db.Exec(createInviteTokenTableDDL)
	return err
}

func (r *FamilyRepoSql) InsertMember(m *FamilyMember) error {
	if !r.ok() {
		return fmt.Errorf("family repo db nil")
	}
	_, err := r.db.Exec(
		"INSERT INTO `family_member` (`journal_id`,`user_id`,`role`,`nickname`,`joined_at`,`removed_at`,`removed_by`) VALUES (?,?,?,?,?,0,0)",
		m.JournalID, m.UserID, m.Role, m.Nickname, m.JoinedAt,
	)
	return err
}

func (r *FamilyRepoSql) GetActive(journalID, userID uint64) (*FamilyMember, error) {
	if !r.ok() {
		return nil, fmt.Errorf("family repo db nil")
	}
	var m FamilyMember
	err := r.db.QueryRow(
		"SELECT `id`,`journal_id`,`user_id`,`role`,`nickname`,`joined_at`,`removed_at`,`removed_by` FROM `family_member` WHERE `journal_id`=? AND `user_id`=? AND `removed_at`=0 LIMIT 1",
		journalID, userID,
	).Scan(&m.ID, &m.JournalID, &m.UserID, &m.Role, &m.Nickname, &m.JoinedAt, &m.RemovedAt, &m.RemovedBy)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *FamilyRepoSql) ListActive(journalID uint64) ([]*FamilyMember, error) {
	if !r.ok() {
		return nil, fmt.Errorf("family repo db nil")
	}
	rows, err := r.db.Query(
		"SELECT `id`,`journal_id`,`user_id`,`role`,`nickname`,`joined_at`,`removed_at`,`removed_by` FROM `family_member` WHERE `journal_id`=? AND `removed_at`=0 ORDER BY `role` ASC, `joined_at` ASC",
		journalID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*FamilyMember
	for rows.Next() {
		var m FamilyMember
		if err = rows.Scan(&m.ID, &m.JournalID, &m.UserID, &m.Role, &m.Nickname, &m.JoinedAt, &m.RemovedAt, &m.RemovedBy); err != nil {
			return nil, err
		}
		out = append(out, &m)
	}
	return out, rows.Err()
}

func (r *FamilyRepoSql) JournalIDsByUser(userID uint64) ([]uint64, error) {
	if !r.ok() {
		return nil, fmt.Errorf("family repo db nil")
	}
	rows, err := r.db.Query(
		"SELECT `journal_id` FROM `family_member` WHERE `user_id`=? AND `removed_at`=0",
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []uint64
	for rows.Next() {
		var id uint64
		if err = rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (r *FamilyRepoSql) Remove(journalID, userID, by, now uint64) error {
	if !r.ok() {
		return fmt.Errorf("family repo db nil")
	}
	res, err := r.db.Exec(
		"UPDATE `family_member` SET `removed_at`=?, `removed_by`=? WHERE `journal_id`=? AND `user_id`=? AND `removed_at`=0",
		now, by, journalID, userID,
	)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *FamilyRepoSql) UpdateRole(journalID, userID uint64, role uint8) error {
	if !r.ok() {
		return fmt.Errorf("family repo db nil")
	}
	res, err := r.db.Exec(
		"UPDATE `family_member` SET `role`=? WHERE `journal_id`=? AND `user_id`=? AND `removed_at`=0 AND `role`<>1",
		role, journalID, userID,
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

func (r *FamilyRepoSql) InsertInvite(inv *Invite) error {
	if !r.ok() {
		return fmt.Errorf("family repo db nil")
	}
	_, err := r.db.Exec(
		"INSERT INTO `invite_token` (`journal_id`,`invite_role`,`token`,`verify_code`,`expire_at`,`used_by`,`fail_count`,`created_by`,`created_at`) VALUES (?,?,?,?,?,0,0,?,?)",
		inv.JournalID, inv.InviteRole, inv.Token, inv.VerifyCode, inv.ExpireAt, inv.CreatedBy, inv.CreatedAt,
	)
	return err
}

func (r *FamilyRepoSql) GetInvite(token string) (*Invite, error) {
	if !r.ok() {
		return nil, fmt.Errorf("family repo db nil")
	}
	var inv Invite
	err := r.db.QueryRow(
		"SELECT `id`,`journal_id`,`invite_role`,`token`,`verify_code`,`expire_at`,`used_by`,`fail_count`,`created_by`,`created_at` FROM `invite_token` WHERE `token`=? LIMIT 1",
		token,
	).Scan(&inv.ID, &inv.JournalID, &inv.InviteRole, &inv.Token, &inv.VerifyCode, &inv.ExpireAt, &inv.UsedBy, &inv.FailCount, &inv.CreatedBy, &inv.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &inv, nil
}

func (r *FamilyRepoSql) IncFail(id uint64) (uint8, error) {
	if !r.ok() {
		return 0, fmt.Errorf("family repo db nil")
	}
	if _, err := r.db.Exec("UPDATE `invite_token` SET `fail_count`=`fail_count`+1 WHERE `id`=?", id); err != nil {
		return 0, err
	}
	var n uint8
	err := r.db.QueryRow("SELECT `fail_count` FROM `invite_token` WHERE `id`=?", id).Scan(&n)
	return n, err
}

func (r *FamilyRepoSql) MarkUsed(id, userID, now uint64) error {
	if !r.ok() {
		return fmt.Errorf("family repo db nil")
	}
	res, err := r.db.Exec(
		"UPDATE `invite_token` SET `used_by`=?, `expire_at`=? WHERE `id`=? AND `used_by`=0",
		userID, now, id,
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

func (r *FamilyRepoSql) Expire(id, now uint64) error {
	if !r.ok() {
		return fmt.Errorf("family repo db nil")
	}
	_, err := r.db.Exec("UPDATE `invite_token` SET `expire_at`=? WHERE `id`=? AND `expire_at`>?", now, id, now)
	return err
}

func (r *FamilyRepoSql) Username(userID uint64) (string, error) {
	if !r.ok() {
		return "", fmt.Errorf("family repo db nil")
	}
	var name string
	err := r.db.QueryRow("SELECT `username` FROM `user_account` WHERE `id`=? AND `deleted_at`=0", userID).Scan(&name)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return name, err
}
