package content

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"
)

type Device struct {
	ID          string `json:"device_id"`
	Fingerprint string `json:"fingerprint"`
	Platform    string `json:"platform"`
	AppVer      string `json:"app_ver"`
	CreatedAt   int64  `json:"created_at"`
}

type User struct {
	ID           uint64 `json:"user_id"`
	Username     string `json:"username"`
	UsernameKey  string `json:"-"`
	Nickname     string `json:"nickname"`
	PasswordHash string `json:"-"`
	AccountType  string `json:"account_type"` // guest|password|oauth_google|oauth_meta|oauth_tiktok
	Channel      string `json:"channel,omitempty"`
	Platform     string `json:"platform,omitempty"`
	LastActiveAt int64  `json:"last_active_at"`
	CreatedAt    int64  `json:"created_at"`
}

type Session struct {
	Token    string
	UserID   uint64
	ExpireAt int64
}

type History struct {
	UserID      uint64 `json:"user_id,omitempty"`
	DeviceID    string `json:"device_id,omitempty"`
	ContentType string `json:"content_type"`
	ContentID   string `json:"content_id"`
	UnitID      string `json:"unit_id"`
	Title       string `json:"title"`
	Progress    int    `json:"progress"`
	UpdatedAt   int64  `json:"updated_at"`
}

type Favorite struct {
	UserID      uint64 `json:"user_id,omitempty"`
	ContentType string `json:"content_type"`
	ContentID   string `json:"content_id"`
	Title       string `json:"title"`
	CoverURL    string `json:"cover_url"`
	CreatedAt   int64  `json:"created_at"`
}

type Wallet struct {
	UserID    uint64
	Balance   int
	UpdatedAt int64
}

type Ledger struct {
	ID        string `json:"id"`
	UserID    uint64 `json:"user_id,omitempty"`
	Delta     int    `json:"delta"`
	BizType   string `json:"biz_type"`
	BizID     string `json:"biz_id"`
	CreatedAt int64  `json:"created_at"`
}

type VIP struct {
	UserID   uint64
	ExpireAt int64
}

type Unlock struct {
	UserID    uint64
	UnitKey   string // type:content:unit
	Source    string
	CreatedAt int64
}

type Order struct {
	ID         string `json:"order_id"`
	UserID     uint64 `json:"user_id"`
	SkuID      string `json:"sku_id"`
	Status     string `json:"status"`
	CreatedAt  int64  `json:"created_at"`
	Snap       bool   `json:"-"`
	CampaignID string `json:"campaign_id,omitempty"`
	PayCents   int    `json:"pay_cents,omitempty"`
	GrantBonus int    `json:"grant_bonus,omitempty"`
	GrantExtra int    `json:"grant_extra,omitempty"`
	GrantDays  int    `json:"grant_days,omitempty"`
}

type Checkin struct {
	UserID uint64
	Date   string
}

type TaskProgress struct {
	UserID   uint64
	TaskCode string
	Date     string
	Status   string // todo|claimable|done
}

type HomeModule struct {
	Key     string         `json:"key"`
	Enabled bool           `json:"enabled"`
	Order   int            `json:"order"`
	Banners []BannerConfig `json:"banners,omitempty"`
}

type BannerConfig struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	CoverURL  string `json:"cover_url"`
	ContentID string `json:"content_id"`
	Type      string `json:"type"`
	Sort      int    `json:"sort"`
	Enabled   bool   `json:"enabled"`
}

type TabConfig struct {
	Key         string `json:"key"`
	DisplayName string `json:"display_name"`
	Enabled     bool   `json:"enabled"`
	Sort        int    `json:"sort"`
}

type TaskDef struct {
	TaskCode    string `json:"task_code"`
	Title       string `json:"title"`
	Desc        string `json:"desc"`
	RewardType  string `json:"reward_type"` // coins|vip_days
	RewardValue int    `json:"reward_value"`
	Enabled     bool   `json:"enabled"`
}

type CampaignConfig struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Kind     string `json:"kind"`
	Desc     string `json:"desc"`
	SkuIDs   string `json:"sku_ids"` // comma-separated
	StartMs  int64  `json:"start_ms"`
	EndMs    int64  `json:"end_ms"`
	Enabled  bool   `json:"enabled"`
	Priority int    `json:"priority"`
}

type memStore struct {
	mu           sync.RWMutex
	devices      map[string]*Device // id
	fpIndex      map[string]string  // fingerprint -> device_id
	deviceGuest  map[string]uint64  // device_id -> guest user_id
	users        map[uint64]*User
	userByKey    map[string]uint64
	oauthBind    map[string]uint64 // provider:subject -> user_id
	mergeDone    map[string]struct{}
	sessions     map[string]*Session
	histories    map[string]*History // ownerKey+content
	favorites    map[string]*Favorite
	wallets      map[uint64]*Wallet
	ledgers      map[string]*Ledger // bizType+bizID
	ledgerList   []*Ledger
	vips         map[uint64]*VIP
	unlocks      map[string]*Unlock
	orders       map[string]*Order
	checkins     map[string]struct{}
	streaks      map[uint64]*checkinState
	coinPackOnce map[uint64]bool
	vipWeekBonus map[uint64]bool
	adUnlock     map[uint64]*dailyCount
	adCoin       map[uint64]*dailyCount
	shareDay     map[string]struct{}
	pushClaimed  map[uint64]bool
	tasks        map[string]*TaskProgress
	skus         []Sku
	campaigns    []CampaignConfig
	homeModules  []HomeModule
	tabs         []TabConfig
	taskDefs     []TaskDef
	nextUserID   uint64
}

type checkinState struct {
	LastDate string
	Streak   int
}

type dailyCount struct {
	Date string
	N    int
}

func newMemStore() *memStore {
	st := &memStore{
		devices:      map[string]*Device{},
		fpIndex:      map[string]string{},
		deviceGuest:  map[string]uint64{},
		users:        map[uint64]*User{},
		userByKey:    map[string]uint64{},
		oauthBind:    map[string]uint64{},
		mergeDone:    map[string]struct{}{},
		sessions:     map[string]*Session{},
		histories:    map[string]*History{},
		favorites:    map[string]*Favorite{},
		wallets:      map[uint64]*Wallet{},
		ledgers:      map[string]*Ledger{},
		vips:         map[uint64]*VIP{},
		unlocks:      map[string]*Unlock{},
		orders:       map[string]*Order{},
		checkins:     map[string]struct{}{},
		streaks:      map[uint64]*checkinState{},
		coinPackOnce: map[uint64]bool{},
		vipWeekBonus: map[uint64]bool{},
		adUnlock:     map[uint64]*dailyCount{},
		adCoin:       map[uint64]*dailyCount{},
		shareDay:     map[string]struct{}{},
		pushClaimed:  map[uint64]bool{},
		tasks:        map[string]*TaskProgress{},
		nextUserID:   1,
	}
	st.skus = defaultSKUs()
	st.campaigns = defaultCampaignConfigs()
	st.homeModules = defaultHomeModules()
	st.tabs = defaultTabs()
	st.taskDefs = defaultTaskDefs()
	return st
}

func defaultSKUs() []Sku {
	return []Sku{
		{ID: "coin_100", Kind: "coin_pack", Title: "小档 100 金币", PriceCents: 199, Coins: 100, BonusCoins: 20, Desc: "首笔金币包另加 20"},
		{ID: "coin_500", Kind: "coin_pack", Title: "中档 500 金币", PriceCents: 699, Coins: 500, BonusCoins: 100, Desc: "首笔金币包另加 100"},
		{ID: "coin_1200", Kind: "coin_pack", Title: "大档 1200 金币", PriceCents: 1299, Coins: 1200, BonusCoins: 300, Desc: "首笔金币包另加 300"},
		{ID: "vip_week", Kind: "vip", Title: "周卡", PriceCents: 299, VIPDays: 7, Desc: "7 天内畅看短剧。首张周卡另加 3 天"},
		{ID: "vip_month", Kind: "vip", Title: "月卡", PriceCents: 899, VIPDays: 30, Desc: "30 天内畅看短剧付费集"},
		{ID: "vip_year", Kind: "vip", Title: "年卡", PriceCents: 2999, VIPDays: 365, Desc: "365 天内畅看短剧付费集"},
	}
}

func defaultCampaignConfigs() []CampaignConfig {
	return []CampaignConfig{
		{ID: "first_recharge", Title: "首充优惠", Kind: "first_recharge", Desc: "第一笔金币包减价加赠", Enabled: true, Priority: 1},
		{ID: "flash_coin_1200", Title: "大档限时加赠", Kind: "flash", Desc: "大档限时 +80", SkuIDs: "coin_1200", StartMs: flashStart, EndMs: flashEnd, Enabled: true, Priority: 2},
		{ID: "first_week", Title: "首周加赠", Kind: "first_week", Desc: "首张周卡 +3 天", SkuIDs: "vip_week", Enabled: true, Priority: 3},
	}
}

func defaultHomeModules() []HomeModule {
	return []HomeModule{
		{Key: "banner", Enabled: true, Order: 1, Banners: []BannerConfig{
			{ID: "b1", Title: "本周主推", CoverURL: "", ContentID: "", Type: "video", Sort: 1, Enabled: true},
		}},
		{Key: "continue", Enabled: true, Order: 2},
		{Key: "trend", Enabled: true, Order: 3},
		{Key: "feed", Enabled: true, Order: 4},
		{Key: "genre", Enabled: true, Order: 5},
	}
}

func defaultTabs() []TabConfig {
	return []TabConfig{
		{Key: "home", DisplayName: "首页", Enabled: true, Sort: 1},
		{Key: "rank", DisplayName: "排行榜", Enabled: true, Sort: 2},
		{Key: "new", DisplayName: "New", Enabled: true, Sort: 3},
		{Key: "category", DisplayName: "分类", Enabled: true, Sort: 4},
	}
}

func defaultTaskDefs() []TaskDef {
	return []TaskDef{
		{TaskCode: "profile", Title: "完善资料", Desc: "注册或升级即可领取", RewardType: "coins", RewardValue: 20, Enabled: true},
		{TaskCode: "watch", Title: "观看任意内容", Desc: "产生一条播放历史", RewardType: "coins", RewardValue: 15, Enabled: true},
		{TaskCode: "vip_trial", Title: "体验会员一日", Desc: "完成观看后领取 1 日会员", RewardType: "vip_days", RewardValue: 1, Enabled: true},
	}
}

var nowFn = time.Now

func nowMs() int64 { return nowFn().UnixMilli() }

func randToken(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func today() string {
	return nowFn().Format("2006-01-02")
}

func yesterday() string {
	return nowFn().AddDate(0, 0, -1).Format("2006-01-02")
}
