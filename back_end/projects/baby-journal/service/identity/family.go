package identity

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"github.com/glstr/futty_golang/back_end/projects/common/service/svcerr"
	"strings"
	"sync"
	"time"

	"github.com/glstr/futty_golang/back_end/infra/global"
	data "github.com/glstr/futty_golang/back_end/projects/baby-journal/repo/identity"
	"github.com/go-sql-driver/mysql"
)

const (
	RoleOwner     uint8 = 1
	RoleMember    uint8 = 2
	RoleReadonly  uint8 = 3
	inviteHours         = 24
	maxVerifyFail       = 5
)

type FamilyInviteReq struct {
	OwnerUserID uint64 `json:"owner_user_id"`
	Role        uint8  `json:"role"`
}

type FamilyInviteResp struct {
	InviteURL  string `json:"invite_url"`
	Token      string `json:"token"`
	VerifyCode string `json:"verify_code"`
	ExpireAt   uint64 `json:"expire_at"`
	JournalID  uint64 `json:"journal_id"`
}

type FamilyJoinReq struct {
	UserID     uint64 `json:"user_id"`
	Token      string `json:"token"`
	VerifyCode string `json:"verify_code"`
	ClientIP   string `json:"-"`
}

type FamilyJoinResp struct {
	JournalID uint64 `json:"journal_id"`
	Role      uint8  `json:"role"`
}

type FamilyMemberView struct {
	UserID   uint64 `json:"user_id"`
	Nickname string `json:"nickname"`
	Role     uint8  `json:"role"`
	JoinedAt uint64 `json:"joined_at"`
}

type FamilyMembersResp struct {
	JournalID uint64              `json:"journal_id"`
	Role      uint8               `json:"role"`
	List      []*FamilyMemberView `json:"list"`
}

type FamilyUpdateReq struct {
	OwnerUserID uint64 `json:"owner_user_id"`
	UserID      uint64 `json:"user_id"`
	Action      string `json:"action"`
	Role        uint8  `json:"role"`
}

type FamilyService interface {
	InitSchema() error
	EnsureOwner(journalID, userID uint64) error
	HasAny(userID uint64) (bool, error)
	JournalIDs(userID uint64) ([]uint64, error)
	Role(journalID, userID uint64) (uint8, error)
	Invite(req *FamilyInviteReq) (*FamilyInviteResp, error)
	Join(req *FamilyJoinReq) (*FamilyJoinResp, error)
	Members(userID uint64) (*FamilyMembersResp, error)
	UpdateMember(req *FamilyUpdateReq) error
}

var (
	familyOnce sync.Once
	familySvc  FamilyService
)

func GetFamilyService() FamilyService {
	familyOnce.Do(func() {
		db := global.GCliResource.SqlDB
		familySvc = &DefaultFamilyService{
			db:   db,
			repo: data.NewFamilyRepoSql(db),
		}
	})
	return familySvc
}

type DefaultFamilyService struct {
	db      *sql.DB
	repo    data.FamilyRepo
	limitMu sync.Mutex
	hits    map[string][]int64
}

func (s *DefaultFamilyService) ready() bool {
	return s != nil && s.db != nil && s.repo != nil
}

func (s *DefaultFamilyService) InitSchema() error {
	if !s.ready() {
		return svcerr.ErrPictureDBNotReady
	}
	return s.repo.CreateTables()
}

func (s *DefaultFamilyService) username(userID uint64) string {
	name, err := s.repo.Username(userID)
	if err != nil || name == "" {
		return "家人"
	}
	return name
}

func (s *DefaultFamilyService) EnsureOwner(journalID, userID uint64) error {
	if !s.ready() || journalID == 0 || userID == 0 {
		return svcerr.ErrParamInvalid
	}
	exist, err := s.repo.GetActive(journalID, userID)
	if err != nil || exist != nil {
		return err
	}
	err = s.repo.InsertMember(&data.FamilyMember{
		JournalID: journalID,
		UserID:    userID,
		Role:      RoleOwner,
		Nickname:  s.username(userID),
		JoinedAt:  uint64(time.Now().UnixMilli()),
	})
	if me, ok := err.(*mysql.MySQLError); ok && me.Number == 1062 {
		return nil
	}
	return err
}

func (s *DefaultFamilyService) HasAny(userID uint64) (bool, error) {
	ids, err := s.JournalIDs(userID)
	return len(ids) > 0, err
}

func (s *DefaultFamilyService) JournalIDs(userID uint64) ([]uint64, error) {
	if !s.ready() || userID == 0 {
		return nil, nil
	}
	return s.repo.JournalIDsByUser(userID)
}

func (s *DefaultFamilyService) Role(journalID, userID uint64) (uint8, error) {
	if !s.ready() || journalID == 0 || userID == 0 {
		return 0, nil
	}
	m, err := s.repo.GetActive(journalID, userID)
	if err != nil || m == nil {
		return 0, err
	}
	return m.Role, nil
}

func (s *DefaultFamilyService) visibleJournal(userID uint64) (uint64, uint8, error) {
	owned, err := GetJournalService().Owned(userID)
	if err != nil {
		return 0, 0, err
	}
	if owned != nil {
		_ = s.EnsureOwner(owned.JournalID, userID)
		return owned.JournalID, RoleOwner, nil
	}
	ids, err := s.JournalIDs(userID)
	if err != nil || len(ids) == 0 {
		return 0, 0, err
	}
	role, err := s.Role(ids[0], userID)
	return ids[0], role, err
}

func (s *DefaultFamilyService) Invite(req *FamilyInviteReq) (*FamilyInviteResp, error) {
	if !s.ready() || req == nil || req.OwnerUserID == 0 {
		return nil, svcerr.ErrUnauthorized
	}
	if req.Role != RoleMember && req.Role != RoleReadonly {
		req.Role = RoleMember
	}
	jid, role, err := s.visibleJournal(req.OwnerUserID)
	if err != nil {
		return nil, err
	}
	if jid == 0 || role != RoleOwner {
		return nil, svcerr.ErrPermissionDenied
	}
	raw := make([]byte, 16)
	if _, err = rand.Read(raw); err != nil {
		return nil, err
	}
	token := hex.EncodeToString(raw)
	code, err := sixDigits()
	if err != nil {
		return nil, err
	}
	now := uint64(time.Now().UnixMilli())
	expire := now + inviteHours*60*60*1000
	if err = s.repo.InsertInvite(&data.Invite{
		JournalID: jid, InviteRole: req.Role, Token: token, VerifyCode: code,
		ExpireAt: expire, CreatedBy: req.OwnerUserID, CreatedAt: now,
	}); err != nil {
		return nil, err
	}
	return &FamilyInviteResp{
		InviteURL: "/baby/invite?token=" + token, Token: token, VerifyCode: code, ExpireAt: expire, JournalID: jid,
	}, nil
}

func (s *DefaultFamilyService) allowJoin(ip, token string) bool {
	s.limitMu.Lock()
	defer s.limitMu.Unlock()
	if s.hits == nil {
		s.hits = map[string][]int64{}
	}
	key := ip + "|" + token
	now := time.Now().UnixMilli()
	cut := now - 60*1000
	kept := s.hits[key][:0]
	for _, t := range s.hits[key] {
		if t >= cut {
			kept = append(kept, t)
		}
	}
	if len(kept) >= maxVerifyFail {
		s.hits[key] = kept
		return false
	}
	s.hits[key] = append(kept, now)
	return true
}

func (s *DefaultFamilyService) deadInvite(inv *data.Invite, now uint64) bool {
	return inv == nil || inv.UsedBy != 0 || inv.FailCount >= maxVerifyFail || inv.ExpireAt <= now
}

func (s *DefaultFamilyService) Join(req *FamilyJoinReq) (*FamilyJoinResp, error) {
	if !s.ready() || req == nil || req.UserID == 0 {
		return nil, svcerr.ErrUnauthorized
	}
	token := strings.TrimSpace(req.Token)
	code := strings.TrimSpace(req.VerifyCode)
	if token == "" || len(code) != 6 {
		return nil, svcerr.ErrParamInvalid
	}
	if !s.allowJoin(req.ClientIP, token) {
		return nil, svcerr.ErrRateLimited
	}
	inv, err := s.repo.GetInvite(token)
	if err != nil {
		return nil, err
	}
	now := uint64(time.Now().UnixMilli())
	if s.deadInvite(inv, now) {
		return nil, svcerr.ErrInviteInvalid
	}
	if inv.VerifyCode != code {
		n, ferr := s.repo.IncFail(inv.ID)
		if ferr != nil {
			return nil, ferr
		}
		if n >= maxVerifyFail {
			_ = s.repo.Expire(inv.ID, now)
			return nil, svcerr.ErrInviteInvalid
		}
		return nil, svcerr.ErrVerifyCode
	}
	if own, oerr := GetJournalService().Owned(req.UserID); oerr == nil && own != nil && own.JournalID != inv.JournalID {
		return nil, svcerr.ErrAlreadyMember
	}
	ids, err := s.JournalIDs(req.UserID)
	if err != nil {
		return nil, err
	}
	for _, id := range ids {
		if id == inv.JournalID {
			return &FamilyJoinResp{JournalID: inv.JournalID, Role: RoleMember}, nil
		}
		return nil, svcerr.ErrAlreadyMember
	}
	if err = s.repo.MarkUsed(inv.ID, req.UserID, now); err != nil {
		return nil, svcerr.ErrInviteInvalid
	}
	err = s.repo.InsertMember(&data.FamilyMember{
		JournalID: inv.JournalID,
		UserID:    req.UserID,
		Role:      inv.InviteRole,
		Nickname:  s.username(req.UserID),
		JoinedAt:  now,
	})
	if me, ok := err.(*mysql.MySQLError); ok && me.Number == 1062 {
		return &FamilyJoinResp{JournalID: inv.JournalID, Role: inv.InviteRole}, nil
	}
	if err != nil {
		return nil, err
	}
	return &FamilyJoinResp{JournalID: inv.JournalID, Role: inv.InviteRole}, nil
}

func (s *DefaultFamilyService) Members(userID uint64) (*FamilyMembersResp, error) {
	if !s.ready() || userID == 0 {
		return nil, svcerr.ErrUnauthorized
	}
	jid, role, err := s.visibleJournal(userID)
	if err != nil {
		return nil, err
	}
	if jid == 0 || role == 0 {
		return nil, svcerr.ErrPermissionDenied
	}
	rows, err := s.repo.ListActive(jid)
	if err != nil {
		return nil, err
	}
	resp := &FamilyMembersResp{JournalID: jid, Role: role, List: []*FamilyMemberView{}}
	for _, m := range rows {
		if m == nil {
			continue
		}
		resp.List = append(resp.List, &FamilyMemberView{
			UserID: m.UserID, Nickname: m.Nickname, Role: m.Role, JoinedAt: m.JoinedAt,
		})
	}
	return resp, nil
}

func (s *DefaultFamilyService) UpdateMember(req *FamilyUpdateReq) error {
	if !s.ready() || req == nil || req.OwnerUserID == 0 || req.UserID == 0 {
		return svcerr.ErrParamInvalid
	}
	jid, role, err := s.visibleJournal(req.OwnerUserID)
	if err != nil {
		return err
	}
	if jid == 0 || role != RoleOwner {
		return svcerr.ErrPermissionDenied
	}
	if req.UserID == req.OwnerUserID {
		return svcerr.ErrPermissionDenied
	}
	switch req.Action {
	case "remove":
		err = s.repo.Remove(jid, req.UserID, req.OwnerUserID, uint64(time.Now().UnixMilli()))
	case "role":
		if req.Role != RoleMember && req.Role != RoleReadonly {
			return svcerr.ErrParamInvalid
		}
		err = s.repo.UpdateRole(jid, req.UserID, req.Role)
	default:
		return svcerr.ErrParamInvalid
	}
	if err == sql.ErrNoRows {
		return svcerr.ErrNotFound
	}
	return err
}

func sixDigits() (string, error) {
	buf := make([]byte, 6)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	for i := range buf {
		buf[i] = '0' + buf[i]%10
	}
	return string(buf), nil
}
