package identity

import (
	"database/sql"
	"fmt"
	"github.com/glstr/futty_golang/back_end/projects/common/service/svcerr"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/glstr/futty_golang/back_end/infra/global"
	data "github.com/glstr/futty_golang/back_end/projects/baby-journal/repo/identity"
	"github.com/go-sql-driver/mysql"
)

type JournalCreateReq struct {
	OwnerUserID  uint64 `json:"owner_user_id"`
	Name         string `json:"name"`
	MaxBabyCount uint8  `json:"max_baby_count"`
	OpeningText  string `json:"opening_text"`
}

type JournalCreateResp struct {
	JournalID    uint64 `json:"journal_id"`
	Name         string `json:"name"`
	MaxBabyCount uint8  `json:"max_baby_count"`
	OpeningText  string `json:"opening_text"`
}

type JournalView struct {
	JournalID    uint64
	Name         string
	MaxBabyCount uint8
	OpeningText  string
}

type JournalService interface {
	InitSchema() error
	Create(req *JournalCreateReq) (*JournalCreateResp, error)
	Owned(ownerUserID uint64) (*JournalView, error)
	Get(id uint64) (*JournalView, error)
}

var (
	journalOnce sync.Once
	journalSvc  JournalService
)

func GetJournalService() JournalService {
	journalOnce.Do(func() {
		db := global.GCliResource.SqlDB
		journalSvc = &DefaultJournalService{
			db:   db,
			repo: data.NewJournalRepoSql(db),
		}
	})
	return journalSvc
}

type DefaultJournalService struct {
	db   *sql.DB
	repo data.JournalRepo
}

func (s *DefaultJournalService) ready() bool {
	return s != nil && s.db != nil && s.repo != nil
}

func (s *DefaultJournalService) InitSchema() error {
	if !s.ready() {
		return svcerr.ErrPictureDBNotReady
	}
	return s.repo.CreateTable()
}

func trimRunes(raw string, minN, maxN int) (string, error) {
	s := strings.TrimSpace(raw)
	n := utf8.RuneCountInString(s)
	if n < minN || n > maxN {
		return "", svcerr.ErrParamInvalid
	}
	return s, nil
}

func (s *DefaultJournalService) Create(req *JournalCreateReq) (*JournalCreateResp, error) {
	if !s.ready() || req == nil {
		return nil, svcerr.ErrPictureDBNotReady
	}
	if req.OwnerUserID == 0 {
		return nil, svcerr.ErrUnauthorized
	}
	name, err := trimRunes(req.Name, 1, 20)
	if err != nil {
		return nil, svcerr.ErrParamInvalid
	}
	opening, err := trimRunes(req.OpeningText, 1, 80)
	if err != nil {
		return nil, svcerr.ErrParamInvalid
	}
	if req.MaxBabyCount < 1 || req.MaxBabyCount > 5 {
		return nil, svcerr.ErrParamInvalid
	}
	existing, err := s.repo.GetByOwner(req.OwnerUserID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, svcerr.ErrJournalExists
	}
	if joined, jerr := GetFamilyService().HasAny(req.OwnerUserID); jerr != nil {
		return nil, jerr
	} else if joined {
		return nil, svcerr.ErrAlreadyMember
	}
	id, err := s.repo.Insert(&data.Journal{
		OwnerUserID:  req.OwnerUserID,
		Name:         name,
		MaxBabyCount: req.MaxBabyCount,
		OpeningText:  opening,
		CreatedAt:    uint64(time.Now().UnixMilli()),
	})
	if err != nil {
		if me, ok := err.(*mysql.MySQLError); ok && me.Number == 1062 {
			return nil, svcerr.ErrJournalExists
		}
		return nil, err
	}
	_ = GetFamilyService().EnsureOwner(id, req.OwnerUserID)
	return &JournalCreateResp{
		JournalID: id, Name: name, MaxBabyCount: req.MaxBabyCount, OpeningText: opening,
	}, nil
}

func (s *DefaultJournalService) Owned(ownerUserID uint64) (*JournalView, error) {
	if !s.ready() {
		return nil, svcerr.ErrPictureDBNotReady
	}
	if ownerUserID == 0 {
		return nil, nil
	}
	j, err := s.repo.GetByOwner(ownerUserID)
	if err != nil || j == nil {
		return nil, err
	}
	return &JournalView{
		JournalID: j.ID, Name: j.Name, MaxBabyCount: j.MaxBabyCount, OpeningText: j.OpeningText,
	}, nil
}

func (s *DefaultJournalService) Get(id uint64) (*JournalView, error) {
	if !s.ready() || id == 0 {
		return nil, nil
	}
	j, err := s.repo.GetByID(id)
	if err != nil || j == nil {
		return nil, err
	}
	return &JournalView{
		JournalID: j.ID, Name: j.Name, MaxBabyCount: j.MaxBabyCount, OpeningText: j.OpeningText,
	}, nil
}

type journalBabyLimitError struct {
	n uint8
}

func (e *journalBabyLimitError) Error() string {
	if e == nil {
		return svcerr.ErrJournalBabyLimit.Error()
	}
	return fmt.Sprintf("这本手账最多 %d 个宝宝", e.n)
}

func (e *journalBabyLimitError) Is(target error) bool {
	return target == svcerr.ErrJournalBabyLimit
}

func NewJournalBabyLimit(n uint8) error {
	return &journalBabyLimitError{n: n}
}
