package identity

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"github.com/glstr/futty_golang/back_end/projects/common/service/svcerr"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/glstr/futty_golang/back_end/infra/global"
	data "github.com/glstr/futty_golang/back_end/projects/baby-journal/repo/identity"
	"github.com/go-sql-driver/mysql"
	"golang.org/x/crypto/bcrypt"
)

const (
	accountSessionDays = 30
	minPasswordRunes   = 8
	minUsernameRunes   = 2
	maxUsernameRunes   = 32
)

type AccountRegisterReq struct {
	Username string `json:"username"`
	Identity uint8  `json:"identity"`
	Password string `json:"password"`
}

type AccountRegisterResp struct {
	UserID   uint64 `json:"user_id"`
	Username string `json:"username"`
	Identity uint8  `json:"identity"`
}

type AccountLoginReq struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type AccountLoginResp struct {
	Token    string `json:"token"`
	UserID   uint64 `json:"user_id"`
	Username string `json:"username"`
	Identity uint8  `json:"identity"`
	ExpireAt uint64 `json:"expire_at"`
}

type AccountMeResp struct {
	UserID           uint64   `json:"user_id"`
	Username         string   `json:"username"`
	Identity         uint8    `json:"identity"`
	OwnedBabyID      uint64   `json:"owned_baby_id"`
	JoinedBabyIDs    []uint64 `json:"joined_baby_ids"`
	JournalID        uint64   `json:"journal_id"`
	Name             string   `json:"name"`
	MaxBabyCount     uint8    `json:"max_baby_count"`
	OpeningText      string   `json:"opening_text"`
	BabyCount        uint64   `json:"baby_count"`
	JoinedJournalIDs []uint64 `json:"joined_journal_ids"`
	Role             uint8    `json:"role"`
}

type AccountService interface {
	InitSchema() error
	Register(req *AccountRegisterReq) (*AccountRegisterResp, error)
	Login(req *AccountLoginReq) (*AccountLoginResp, error)
	Logout(token string) error
	Me(userID uint64) (*AccountMeResp, error)
	Account(userID uint64) (*data.UserAccount, error)
	UserByToken(token string) (*data.UserAccount, error)
}

var (
	accountOnce sync.Once
	accountSvc  AccountService
)

func GetAccountService() AccountService {
	accountOnce.Do(func() {
		db := global.GCliResource.SqlDB
		accountSvc = &DefaultAccountService{
			db:   db,
			repo: data.NewAccountRepoSql(db),
		}
	})
	return accountSvc
}

type DefaultAccountService struct {
	db   *sql.DB
	repo data.AccountRepo
}

func (s *DefaultAccountService) ready() bool {
	return s != nil && s.db != nil && s.repo != nil
}

func (s *DefaultAccountService) InitSchema() error {
	if !s.ready() {
		return svcerr.ErrPictureDBNotReady
	}
	return s.repo.CreateTables()
}

func (s *DefaultAccountService) Account(userID uint64) (*data.UserAccount, error) {
	if !s.ready() || userID == 0 {
		return nil, svcerr.ErrParamInvalid
	}
	return s.repo.GetByID(userID)
}

func NormalizeUsername(raw string) (display, key string, err error) {
	display = strings.TrimSpace(raw)
	n := utf8.RuneCountInString(display)
	if n < minUsernameRunes || n > maxUsernameRunes {
		return "", "", svcerr.ErrParamInvalid
	}
	key = strings.ToLower(display)
	return display, key, nil
}

func validIdentity(v uint8) bool {
	return v >= 1 && v <= 7
}

func IdentityLabel(v uint8) string {
	switch v {
	case 1:
		return "爸爸"
	case 2:
		return "妈妈"
	case 3:
		return "爷爷"
	case 4:
		return "奶奶"
	case 5:
		return "姥姥"
	case 6:
		return "姥爷"
	case 7:
		return "宠物"
	default:
		return ""
	}
}

func (s *DefaultAccountService) Register(req *AccountRegisterReq) (*AccountRegisterResp, error) {
	if !s.ready() || req == nil {
		return nil, svcerr.ErrPictureDBNotReady
	}
	display, key, err := NormalizeUsername(req.Username)
	if err != nil || !validIdentity(req.Identity) || utf8.RuneCountInString(req.Password) < minPasswordRunes {
		return nil, svcerr.ErrParamInvalid
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	id, err := s.repo.InsertAccount(&data.UserAccount{
		Username:     display,
		UsernameKey:  key,
		Identity:     req.Identity,
		PasswordHash: string(hash),
		CreatedAt:    uint64(time.Now().UnixMilli()),
	})
	if err != nil {
		if me, ok := err.(*mysql.MySQLError); ok && me.Number == 1062 {
			return nil, svcerr.ErrDuplicateUsername
		}
		return nil, err
	}
	return &AccountRegisterResp{UserID: id, Username: display, Identity: req.Identity}, nil
}

func (s *DefaultAccountService) Login(req *AccountLoginReq) (*AccountLoginResp, error) {
	if !s.ready() || req == nil {
		return nil, svcerr.ErrPictureDBNotReady
	}
	_, key, err := NormalizeUsername(req.Username)
	if err != nil {
		return nil, svcerr.ErrAuthFailed
	}
	acc, err := s.repo.GetByUsernameKey(key)
	if err != nil {
		return nil, err
	}
	if acc == nil || bcrypt.CompareHashAndPassword([]byte(acc.PasswordHash), []byte(req.Password)) != nil {
		return nil, svcerr.ErrAuthFailed
	}
	raw := make([]byte, 32)
	if _, err = rand.Read(raw); err != nil {
		return nil, err
	}
	now := uint64(time.Now().UnixMilli())
	expire := now + accountSessionDays*24*60*60*1000
	token := hex.EncodeToString(raw)
	if err = s.repo.InsertSession(&data.UserSession{
		UserID: acc.ID, Token: token, ExpireAt: expire, CreatedAt: now,
	}); err != nil {
		return nil, err
	}
	return &AccountLoginResp{
		Token: token, UserID: acc.ID, Username: acc.Username, Identity: acc.Identity, ExpireAt: expire,
	}, nil
}

func (s *DefaultAccountService) Logout(token string) error {
	if !s.ready() {
		return svcerr.ErrPictureDBNotReady
	}
	token = strings.TrimSpace(token)
	if token == "" {
		return svcerr.ErrUnauthorized
	}
	return s.repo.DeleteSession(token)
}

func (s *DefaultAccountService) UserByToken(token string) (*data.UserAccount, error) {
	if !s.ready() {
		return nil, svcerr.ErrUnauthorized
	}
	token = strings.TrimSpace(token)
	if token == "" {
		return nil, svcerr.ErrUnauthorized
	}
	sess, err := s.repo.GetSession(token, uint64(time.Now().UnixMilli()))
	if err != nil || sess == nil {
		if err != nil {
			return nil, err
		}
		return nil, svcerr.ErrUnauthorized
	}
	acc, err := s.repo.GetByID(sess.UserID)
	if err != nil {
		return nil, err
	}
	if acc == nil {
		return nil, svcerr.ErrUnauthorized
	}
	return acc, nil
}

func (s *DefaultAccountService) Me(userID uint64) (*AccountMeResp, error) {
	if !s.ready() || userID == 0 {
		return nil, svcerr.ErrUnauthorized
	}
	acc, err := s.repo.GetByID(userID)
	if err != nil {
		return nil, err
	}
	if acc == nil {
		return nil, svcerr.ErrUnauthorized
	}
	resp := &AccountMeResp{
		UserID:           acc.ID,
		Username:         acc.Username,
		Identity:         acc.Identity,
		JoinedBabyIDs:    []uint64{},
		JoinedJournalIDs: []uint64{},
	}
	journal, jerr := GetJournalService().Owned(userID)
	if jerr == nil && journal == nil {
		if ids, ferr := GetFamilyService().JournalIDs(userID); ferr == nil && len(ids) > 0 {
			journal, jerr = GetJournalService().Get(ids[0])
			resp.JoinedJournalIDs = ids
			if role, rerr := GetFamilyService().Role(ids[0], userID); rerr == nil {
				resp.Role = role
			}
		}
	} else if journal != nil {
		resp.Role = 1
	}
	if jerr == nil && journal != nil {
		resp.JournalID = journal.JournalID
		resp.Name = journal.Name
		resp.MaxBabyCount = journal.MaxBabyCount
		resp.OpeningText = journal.OpeningText
		if n, cerr := GetBabyService().CountByJournal(journal.JournalID); cerr == nil {
			resp.BabyCount = n
		}
	}
	list, lerr := GetBabyService().List(&BabyListReq{OwnerUserID: userID})
	if lerr == nil && list != nil {
		for _, b := range list.List {
			if b != nil && b.DeletedAt == 0 && b.OwnerUserID == userID {
				resp.OwnedBabyID = b.ID
				break
			}
		}
	}
	return resp, nil
}
