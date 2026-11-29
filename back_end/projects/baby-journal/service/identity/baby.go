package identity

import (
	"database/sql"
	"fmt"
	"github.com/glstr/futty_golang/back_end/projects/common/service/svcerr"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/glstr/futty_golang/back_end/infra/global"
	data "github.com/glstr/futty_golang/back_end/projects/baby-journal/repo/identity"
	"github.com/glstr/futty_golang/back_end/infra/utils"
	"github.com/go-sql-driver/mysql"
)

type BabyProfile = data.BabyProfile

type BabyCreateReq struct {
	OwnerUserID   uint64  `json:"owner_user_id"`
	Name          string  `json:"name"`
	Nickname      string  `json:"nickname"`
	Gender        uint8   `json:"gender"`
	BirthDate     string  `json:"birth_date"`
	BirthTime     string  `json:"birth_time"`
	AvatarMediaID uint64  `json:"avatar_media_id"`
	BirthWeightG  uint32  `json:"birth_weight_g"`
	BirthHeightCm float64 `json:"birth_height_cm"`
	BirthPlace    string  `json:"birth_place"`
}

type BabyUpdateReq struct {
	ID            uint64  `json:"id"`
	OwnerUserID   uint64  `json:"owner_user_id"`
	Name          string  `json:"name"`
	Nickname      string  `json:"nickname"`
	Gender        uint8   `json:"gender"`
	BirthDate     string  `json:"birth_date"`
	BirthTime     string  `json:"birth_time"`
	AvatarMediaID uint64  `json:"avatar_media_id"`
	BirthWeightG  uint32  `json:"birth_weight_g"`
	BirthHeightCm float64 `json:"birth_height_cm"`
	BirthPlace    string  `json:"birth_place"`
}

type BabyListReq struct {
	OwnerUserID uint64 `json:"owner_user_id"`
}

type BabyCreateResp struct {
	BabyID uint64 `json:"baby_id"`
}

type BabyListResp struct {
	List []*BabyProfile `json:"list"`
}

type BabyUpdateResp struct {
	Success bool `json:"success"`
}

type BabyDeleteReq struct {
	ID          uint64 `json:"id"`
	OwnerUserID uint64 `json:"owner_user_id"`
}

type BabyDeleteResp struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
}

type BabyService interface {
	InitSchema() error
	Create(req *BabyCreateReq) (*BabyCreateResp, error)
	Update(req *BabyUpdateReq) (*BabyUpdateResp, error)
	Delete(req *BabyDeleteReq) (*BabyDeleteResp, error)
	List(req *BabyListReq) (*BabyListResp, error)
	CountByJournal(journalID uint64) (uint64, error)
	GetByID(id uint64) (*BabyProfile, error)
	Ready() bool
}

var (
	babyOnce sync.Once
	babySvc  BabyService
)

func GetBabyService() BabyService {
	babyOnce.Do(func() {
		db := global.GCliResource.SqlDB
		babySvc = &DefaultBabyService{
			db:   db,
			repo: data.NewBabyProfileRepoSql(db),
		}
	})
	return babySvc
}

type DefaultBabyService struct {
	db   *sql.DB
	repo data.BabyProfileRepo
}

func (s *DefaultBabyService) ready() bool {
	return s != nil && s.db != nil && s.repo != nil
}

func (s *DefaultBabyService) Ready() bool { return s.ready() }

func (s *DefaultBabyService) GetByID(id uint64) (*BabyProfile, error) {
	if !s.ready() {
		return nil, svcerr.ErrPictureDBNotReady
	}
	return s.repo.GetByID(id)
}

func (s *DefaultBabyService) InitSchema() error {
	if !s.ready() {
		return svcerr.ErrPictureDBNotReady
	}
	return s.repo.CreateTable()
}

var dateRegexp = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

func parseDate(s string) (time.Time, error) {
	if !dateRegexp.MatchString(s) {
		return time.Time{}, fmt.Errorf("invalid date format, expect YYYY-MM-DD")
	}
	return time.ParseInLocation("2006-01-02", s, time.Local)
}

type springFestivalEntry struct {
	year int
	date string
}

var springFestivalTable = []springFestivalEntry{
	{2010, "2010-02-14"},
	{2011, "2011-02-03"},
	{2012, "2012-01-23"},
	{2013, "2013-02-10"},
	{2014, "2014-01-31"},
	{2015, "2015-02-19"},
	{2016, "2016-02-08"},
	{2017, "2017-01-28"},
	{2018, "2018-02-16"},
	{2019, "2019-02-05"},
	{2020, "2020-01-25"},
	{2021, "2021-02-12"},
	{2022, "2022-02-01"},
	{2023, "2023-01-22"},
	{2024, "2024-02-10"},
	{2025, "2025-01-29"},
	{2026, "2026-02-17"},
	{2027, "2027-02-06"},
	{2028, "2028-01-26"},
	{2029, "2029-02-13"},
	{2030, "2030-02-03"},
	{2031, "2031-01-23"},
	{2032, "2032-02-11"},
	{2033, "2033-01-31"},
	{2034, "2034-02-19"},
	{2035, "2035-02-08"},
	{2036, "2036-01-28"},
	{2037, "2037-02-15"},
	{2038, "2038-02-04"},
	{2039, "2039-01-24"},
	{2040, "2040-02-12"},
}

var zodiacCycle = []string{
	"鼠", "牛", "虎", "兔", "龙", "蛇",
	"马", "羊", "猴", "鸡", "狗", "猪",
}

func calcZodiac(birthDateStr string) (string, error) {
	birth, err := parseDate(birthDateStr)
	if err != nil {
		return "", err
	}
	by := birth.Year()

	var sfYear int
	var sfDateStr string
	var found bool
	for i := range springFestivalTable {
		if springFestivalTable[i].year == by {
			sfYear = springFestivalTable[i].year
			sfDateStr = springFestivalTable[i].date
			found = true
			break
		}
	}
	if !found {
		if by < springFestivalTable[0].year {
			sfYear = springFestivalTable[0].year
			sfDateStr = springFestivalTable[0].date
		} else {
			last := springFestivalTable[len(springFestivalTable)-1]
			sfYear = last.year
			sfDateStr = last.date
		}
	}
	sfDate, err := parseDate(sfDateStr)
	if err != nil {
		return "", err
	}

	zodiacBaseYear := sfYear
	if birth.Before(sfDate) {
		zodiacBaseYear = sfYear - 1
	}

	offset := (zodiacBaseYear - 1900) % 12
	if offset < 0 {
		offset += 12
	}
	return zodiacCycle[offset], nil
}

type constellationEntry struct {
	name  string
	start int
}

var constellationTable = []constellationEntry{
	{"摩羯座", 101},
	{"水瓶座", 120},
	{"双鱼座", 219},
	{"白羊座", 321},
	{"金牛座", 420},
	{"双子座", 521},
	{"巨蟹座", 622},
	{"狮子座", 723},
	{"处女座", 823},
	{"天秤座", 923},
	{"天蝎座", 1024},
	{"射手座", 1123},
	{"摩羯座", 1222},
}

func calcConstellation(birthDateStr string) (string, error) {
	birth, err := parseDate(birthDateStr)
	if err != nil {
		return "", err
	}
	md := int(birth.Month())*100 + birth.Day()
	result := ""
	for i := 0; i < len(constellationTable); i++ {
		if md >= constellationTable[i].start {
			result = constellationTable[i].name
		}
	}
	if result == "" {
		return "", fmt.Errorf("constellation calc failed")
	}
	return result, nil
}

func isDuplicateEntryErr(err error) bool {
	if err == nil {
		return false
	}
	me, ok := err.(*mysql.MySQLError)
	if !ok {
		lower := strings.ToLower(err.Error())
		return strings.Contains(lower, "duplicate") && strings.Contains(lower, "unique")
	}
	return me.Number == 1062
}

func (s *DefaultBabyService) Create(req *BabyCreateReq) (*BabyCreateResp, error) {
	if !s.ready() {
		return nil, svcerr.ErrPictureDBNotReady
	}
	if req == nil {
		return nil, fmt.Errorf("nil request")
	}
	if req.OwnerUserID == 0 {
		return nil, fmt.Errorf("owner_user_id required")
	}
	if strings.TrimSpace(req.Name) == "" {
		return nil, fmt.Errorf("name required")
	}
	if strings.TrimSpace(req.BirthDate) == "" {
		return nil, fmt.Errorf("birth_date required")
	}
	if req.Gender == 0 {
		req.Gender = 3
	}
	journal, jerr := GetJournalService().Owned(req.OwnerUserID)
	if jerr != nil {
		return nil, jerr
	}
	if journal == nil {
		return nil, svcerr.ErrNoJournal
	}
	n, cerr := s.repo.CountByJournal(journal.JournalID)
	if cerr != nil {
		return nil, cerr
	}
	if n >= uint64(journal.MaxBabyCount) {
		return nil, NewJournalBabyLimit(journal.MaxBabyCount)
	}

	zodiac, err := calcZodiac(req.BirthDate)
	if err != nil {
		return nil, err
	}
	constellation, err := calcConstellation(req.BirthDate)
	if err != nil {
		return nil, err
	}

	now := uint64(utils.NowMs())
	baby := &data.BabyProfile{
		JournalID:     journal.JournalID,
		OwnerUserID:   req.OwnerUserID,
		Name:          strings.TrimSpace(req.Name),
		Nickname:      strings.TrimSpace(req.Nickname),
		Gender:        req.Gender,
		BirthDate:     req.BirthDate,
		BirthTime:     strings.TrimSpace(req.BirthTime),
		AvatarMediaID: req.AvatarMediaID,
		ZodiacSign:    zodiac,
		Constellation: constellation,
		BirthWeightG:  req.BirthWeightG,
		BirthHeightCm: req.BirthHeightCm,
		BirthPlace:    strings.TrimSpace(req.BirthPlace),
		Status:        1,
		CreatedAt:     now,
		UpdatedAt:     now,
		DeletedAt:     0,
	}
	id, err := s.repo.Insert(baby)
	if err != nil {
		if isDuplicateEntryErr(err) {
			return nil, svcerr.ErrDuplicateBaby
		}
		return nil, err
	}
	return &BabyCreateResp{BabyID: id}, nil
}

func (s *DefaultBabyService) Update(req *BabyUpdateReq) (*BabyUpdateResp, error) {
	if !s.ready() {
		return nil, svcerr.ErrPictureDBNotReady
	}
	if req == nil {
		return nil, fmt.Errorf("nil request")
	}
	if req.ID == 0 {
		return nil, fmt.Errorf("id required")
	}
	if req.OwnerUserID == 0 {
		return nil, fmt.Errorf("owner_user_id required")
	}
	existing, err := s.repo.GetByID(req.ID)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, svcerr.ErrNotFound
	}
	if existing.OwnerUserID != req.OwnerUserID {
		return nil, svcerr.ErrPermissionDenied
	}

	patch := make(map[string]interface{})
	name := strings.TrimSpace(req.Name)
	if name != "" {
		patch["name"] = name
	}
	if req.Nickname != "" {
		patch["nickname"] = strings.TrimSpace(req.Nickname)
	}
	if req.Gender != 0 {
		patch["gender"] = req.Gender
	}
	newDate := strings.TrimSpace(req.BirthDate)
	if newDate != "" {
		zodiac, zerr := calcZodiac(newDate)
		if zerr != nil {
			return nil, zerr
		}
		constellation, cerr := calcConstellation(newDate)
		if cerr != nil {
			return nil, cerr
		}
		patch["birth_date"] = newDate
		patch["zodiac_sign"] = zodiac
		patch["constellation"] = constellation
	}
	if req.BirthTime != "" {
		patch["birth_time"] = strings.TrimSpace(req.BirthTime)
	}
	if req.AvatarMediaID != 0 {
		patch["avatar_media_id"] = req.AvatarMediaID
	}
	if req.BirthWeightG != 0 {
		patch["birth_weight_g"] = req.BirthWeightG
	}
	if req.BirthHeightCm != 0 {
		patch["birth_height_cm"] = req.BirthHeightCm
	}
	if req.BirthPlace != "" {
		patch["birth_place"] = strings.TrimSpace(req.BirthPlace)
	}
	if len(patch) == 0 {
		return &BabyUpdateResp{Success: true}, nil
	}
	patch["updated_at"] = uint64(utils.NowMs())

	err = s.repo.Update(existing, patch)
	if err != nil {
		if isDuplicateEntryErr(err) {
			return nil, svcerr.ErrDuplicateBaby
		}
		return nil, err
	}
	return &BabyUpdateResp{Success: true}, nil
}

func (s *DefaultBabyService) Delete(req *BabyDeleteReq) (*BabyDeleteResp, error) {
	if !s.ready() {
		return nil, svcerr.ErrPictureDBNotReady
	}
	if req == nil {
		return nil, svcerr.ErrParamInvalid
	}
	if req.ID == 0 {
		return nil, svcerr.ErrParamInvalid
	}
	if req.OwnerUserID == 0 {
		return nil, svcerr.ErrParamInvalid
	}

	existing, err := s.repo.GetByID(req.ID)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, svcerr.ErrNotFound
	}
	if existing.OwnerUserID != req.OwnerUserID {
		return nil, svcerr.ErrPermissionDenied
	}

	affected, err := s.repo.DeleteByID(req.ID, req.OwnerUserID, uint64(utils.NowMs()))
	if err != nil {
		return nil, err
	}
	if affected == 0 {
		return nil, svcerr.ErrNotFound
	}
	return &BabyDeleteResp{Success: true, Message: "宝宝档案已删除"}, nil
}

func (s *DefaultBabyService) List(req *BabyListReq) (*BabyListResp, error) {
	if !s.ready() {
		return nil, svcerr.ErrPictureDBNotReady
	}
	if req == nil {
		return nil, fmt.Errorf("nil request")
	}
	if req.OwnerUserID == 0 {
		return nil, fmt.Errorf("owner_user_id required")
	}
	list, err := s.repo.List(req.OwnerUserID)
	if err != nil {
		if err == sql.ErrNoRows {
			list = []*BabyProfile{}
		} else {
			return nil, err
		}
	}
	seen := map[uint64]struct{}{}
	var merged []*BabyProfile
	for _, b := range list {
		if b == nil {
			continue
		}
		seen[b.ID] = struct{}{}
		merged = append(merged, b)
	}
	if ids, ferr := GetFamilyService().JournalIDs(req.OwnerUserID); ferr == nil {
		for _, jid := range ids {
			more, merr := s.repo.ListByJournal(jid)
			if merr != nil {
				continue
			}
			for _, b := range more {
				if b == nil {
					continue
				}
				if _, ok := seen[b.ID]; ok {
					continue
				}
				seen[b.ID] = struct{}{}
				merged = append(merged, b)
			}
		}
	}
	if merged == nil {
		merged = []*BabyProfile{}
	}
	return &BabyListResp{List: merged}, nil
}

func (s *DefaultBabyService) CountByJournal(journalID uint64) (uint64, error) {
	if !s.ready() {
		return 0, svcerr.ErrPictureDBNotReady
	}
	return s.repo.CountByJournal(journalID)
}

func LoadBabyRead(babyID, userID uint64) (*data.BabyProfile, error) {
	return loadBaby(babyID, userID, false)
}

func LoadBabyWrite(babyID, userID uint64) (*data.BabyProfile, error) {
	return loadBaby(babyID, userID, true)
}

func loadBaby(babyID, userID uint64, write bool) (*data.BabyProfile, error) {
	if babyID == 0 || userID == 0 {
		return nil, svcerr.ErrParamInvalid
	}
	svc := GetBabyService()
	if svc == nil || !svc.Ready() {
		return nil, svcerr.ErrPictureDBNotReady
	}
	baby, err := svc.GetByID(babyID)
	if err != nil {
		return nil, err
	}
	if baby == nil {
		return nil, svcerr.ErrNotFound
	}
	if baby.OwnerUserID == userID {
		return baby, nil
	}
	role, err := GetFamilyService().Role(baby.JournalID, userID)
	if err != nil {
		return nil, err
	}
	if write {
		if role == RoleOwner || role == RoleMember {
			return baby, nil
		}
		return nil, svcerr.ErrPermissionDenied
	}
	if role == RoleOwner || role == RoleMember || role == RoleReadonly {
		return baby, nil
	}
	return nil, svcerr.ErrPermissionDenied
}
