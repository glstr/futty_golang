package growth

import (
	"database/sql"
	"github.com/glstr/futty_golang/back_end/projects/baby-journal/service/identity"
	"github.com/glstr/futty_golang/back_end/projects/common/service/svcerr"
	"sync"
	"time"

	"github.com/glstr/futty_golang/back_end/infra/global"
	data "github.com/glstr/futty_golang/back_end/projects/baby-journal/repo/growth"
)

type MilestoneMarkReq struct {
	UserID         uint64 `json:"-"`
	BabyID         uint64 `json:"baby_id"`
	MilestoneID    uint64 `json:"milestone_id"`
	AchievedAt     uint64 `json:"achieved_at"`
	LinkedRecordID uint64 `json:"linked_record_id"`
}

type MilestoneItem struct {
	ID             uint64 `json:"id"`
	Code           string `json:"code"`
	Title          string `json:"title"`
	Icon           string `json:"icon"`
	Achieved       bool   `json:"achieved"`
	AchievedAt     uint64 `json:"achieved_at,omitempty"`
	LinkedRecordID uint64 `json:"linked_record_id,omitempty"`
}

type MilestoneStage struct {
	Stage string          `json:"stage"`
	Label string          `json:"label"`
	Items []MilestoneItem `json:"items"`
}

type MilestoneListResp struct {
	BabyID uint64           `json:"baby_id"`
	Stages []MilestoneStage `json:"stages"`
}

type MilestoneService interface {
	InitSchema() error
	Mark(req *MilestoneMarkReq) error
	List(userID, babyID uint64) (*MilestoneListResp, error)
}

var (
	milestoneOnce sync.Once
	milestoneSvc  MilestoneService
)

func GetMilestoneService() MilestoneService {
	milestoneOnce.Do(func() {
		db := global.GCliResource.SqlDB
		milestoneSvc = &DefaultMilestoneService{db: db, repo: data.NewMilestoneRepoSql(db)}
	})
	return milestoneSvc
}

type DefaultMilestoneService struct {
	db   *sql.DB
	repo data.MilestoneRepo
}

func (s *DefaultMilestoneService) ready() bool {
	return s != nil && s.db != nil && s.repo != nil
}

func (s *DefaultMilestoneService) InitSchema() error {
	if !s.ready() {
		return svcerr.ErrPictureDBNotReady
	}
	if err := s.repo.CreateTable(); err != nil {
		return err
	}
	return s.repo.Seed(milestoneSeeds, uint64(time.Now().UnixMilli()))
}

func (s *DefaultMilestoneService) Mark(req *MilestoneMarkReq) error {
	if !s.ready() || req == nil {
		return svcerr.ErrPictureDBNotReady
	}
	if _, err := identity.LoadBabyWrite(req.BabyID, req.UserID); err != nil {
		return err
	}
	if req.MilestoneID == 0 {
		return svcerr.ErrParamInvalid
	}
	now := uint64(time.Now().UnixMilli())
	at := req.AchievedAt
	if at == 0 {
		at = now
	}
	return s.repo.UpsertAch(&data.MilestoneAch{
		BabyID: req.BabyID, MilestoneID: req.MilestoneID, AchievedAt: at,
		LinkedRecordID: req.LinkedRecordID, CreatedBy: req.UserID, CreatedAt: now,
	})
}

func (s *DefaultMilestoneService) List(userID, babyID uint64) (*MilestoneListResp, error) {
	if !s.ready() {
		return nil, svcerr.ErrPictureDBNotReady
	}
	if _, err := identity.LoadBabyRead(babyID, userID); err != nil {
		return nil, err
	}
	defs, err := s.repo.ListDefs()
	if err != nil {
		return nil, err
	}
	achs, err := s.repo.ListAch(babyID)
	if err != nil {
		return nil, err
	}
	got := map[uint64]data.MilestoneAch{}
	for _, a := range achs {
		got[a.MilestoneID] = a
	}
	order := []string{"0-1m", "2-4m", "5-8m", "9-15m", "16-24m", "3y+"}
	labels := map[string]string{
		"0-1m": "0～1个月", "2-4m": "2～4个月", "5-8m": "5～8个月",
		"9-15m": "9～15个月", "16-24m": "16～24个月", "3y+": "3岁+",
	}
	buckets := map[string][]MilestoneItem{}
	for _, d := range defs {
		item := MilestoneItem{ID: d.ID, Code: d.Code, Title: d.Title, Icon: d.Icon}
		if a, ok := got[d.ID]; ok {
			item.Achieved = true
			item.AchievedAt = a.AchievedAt
			item.LinkedRecordID = a.LinkedRecordID
		}
		buckets[d.Stage] = append(buckets[d.Stage], item)
	}
	resp := &MilestoneListResp{BabyID: babyID}
	for _, st := range order {
		items := buckets[st]
		if items == nil {
			items = []MilestoneItem{}
		}
		resp.Stages = append(resp.Stages, MilestoneStage{Stage: st, Label: labels[st], Items: items})
	}
	return resp, nil
}

var milestoneSeeds = []data.MilestoneSeed{
	{"0-1m", "open_eyes", "睁开眼睛", "👀", 1},
	{"0-1m", "first_cry", "第一声啼哭", "😭", 2},
	{"0-1m", "first_feed", "第一次喝奶", "🍼", 3},
	{"0-1m", "first_smile", "第一次微笑", "😊", 4},
	{"0-1m", "lift_head", "俯卧能抬头", "🐣", 5},
	{"0-1m", "track_face", "目光追随人脸", "👁️", 6},
	{"0-1m", "startle", "听见声音会惊一下", "✨", 7},
	{"2-4m", "laugh", "会笑出声", "😄", 8},
	{"2-4m", "hold_head", "头能稳住", "🙂", 9},
	{"2-4m", "grab_rattle", "抓住摇铃", "🔔", 10},
	{"2-4m", "roll_side", "能翻到侧身", "🔄", 11},
	{"2-4m", "coo", "发出啊啊声", "🗣️", 12},
	{"2-4m", "know_parent", "认出爸妈", "💗", 13},
	{"2-4m", "hand_mouth", "手能放进嘴里", "👋", 14},
	{"5-8m", "roll_over", "会翻身", "🤸", 15},
	{"5-8m", "sit_support", "扶着能坐", "🪑", 16},
	{"5-8m", "sit_alone", "能独坐", "🧘", 17},
	{"5-8m", "babble", "咿呀学语", "💬", 18},
	{"5-8m", "transfer", "东西换手", "🤲", 19},
	{"5-8m", "first_tooth", "第一颗牙", "🦷", 20},
	{"5-8m", "stranger", "开始认生", "🙈", 21},
	{"9-15m", "crawl", "会爬", "🐛", 22},
	{"9-15m", "pull_stand", "扶着能站", "🧍", 23},
	{"9-15m", "first_step", "迈出第一步", "👣", 24},
	{"9-15m", "first_word", "说出第一个词", "🗯️", 25},
	{"9-15m", "pincer", "用两指捏起小东西", "🤏", 26},
	{"9-15m", "wave", "挥手再见", "👋", 27},
	{"9-15m", "clap", "会拍手", "👏", 28},
	{"16-24m", "walk", "自己走路", "🚶", 29},
	{"16-24m", "run", "会跑", "🏃", 30},
	{"16-24m", "two_words", "能说两个词", "💬", 31},
	{"16-24m", "scribble", "开始涂鸦", "🖍️", 32},
	{"16-24m", "stairs", "扶着爬楼梯", "🪜", 33},
	{"16-24m", "point", "用手指出想要的", "👉", 34},
	{"16-24m", "pretend", "假装玩游戏", "🧸", 35},
	{"3y+", "jump", "双脚跳起来", "🦘", 36},
	{"3y+", "sentence", "说完整的句子", "🗣️", 37},
	{"3y+", "toilet", "开始自己如厕", "🚽", 38},
	{"3y+", "share", "会把玩具分给别人", "🎁", 39},
	{"3y+", "circle", "能画一个圆", "⭕", 40},
	{"3y+", "dress", "自己穿简单衣服", "👕", 41},
	{"3y+", "kindergarten", "上幼儿园", "🏫", 42},
}
