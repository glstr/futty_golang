package account

import (
	"fmt"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"

	catalogrepo "github.com/glstr/futty_golang/back_end/projects/drama_walker/content/repo"
)

const (
	sessionDays    = 30
	signupBonus    = 50
	minPasswordLen = 6
	minUsernameLen = 2
	maxUsernameLen = 32
)

var checkinTable = []int{10, 15, 20, 25, 30, 40, 50}

type Service interface {
	RegisterDevice(platform, appVer, fingerprint string) (*Device, error)
	IssueGuest(deviceID, platform, channel string) (token string, u *User, expireAt int64, err error)
	Register(username, password, nickname string) (*User, error)
	Login(username, password string) (token string, u *User, expireAt int64, err error)
	LoginMerge(username, password string, guestToken string) (token string, u *User, expireAt int64, err error)
	OAuthMock(provider, mockIDToken, guestToken, deviceID, platform, channel string) (token string, u *User, expireAt int64, err error)
	Logout(token string) error
	UserByToken(token string) (*User, error)
	Me(userID uint64, deviceID string) (*MeResp, error)
	UpdateNickname(userID uint64, nickname string) (*User, error)
	SetAvatarURL(userID uint64, avatarURL string) error
	SetThirdPartyProfile(userID uint64, nickname, avatarURL string) error
	Bindings(userID uint64) ([]Binding, error)
	NotifyEnabled(userID uint64) (bool, error)
	SetNotify(userID uint64, enabled bool) (notify bool, reward int, coins int, err error)

	HistoryList(userID uint64, deviceID string) ([]History, error)
	HistoryUpsert(userID uint64, deviceID string, h History) error
	FavoriteList(userID uint64) ([]Favorite, error)
	FavoriteAdd(userID uint64, contentType, contentID string) error
	FavoriteRemove(userID uint64, contentType, contentID string) error

	WalletBalance(userID uint64) (int, error)
	WalletLedger(userID uint64) ([]Ledger, error)
	VIPStatus(userID uint64) (bool, int64, error)
	UnlockCoin(userID uint64, contentType, contentID, unitID string) (int, error)
	RemainingPackQuote(userID uint64, contentType, contentID string) (*RemainingPackQuote, error)
	UnlockRemainingPack(userID uint64, contentType, contentID string) (balance, charged, unlocked int, err error)
	PlayTicket(userID uint64, contentType, contentID, unitID string) (*TicketResp, error)
	CatalogDetailView(userID uint64, contentType, contentID, unitID string) (*DetailView, error)
	Search(q string) ([]SearchHit, error)

	PaywallList() []Sku
	PaywallFor(userID uint64) []Sku
	CampaignList() []Campaign
	Checkout(userID uint64, skuID string) (*Order, string, bool, error)
	ConfirmMock(userID uint64, orderID string) error
	GetSKUs() []Sku
	SaveSKUs(skus []Sku) error
	GetCampaignConfigs() []CampaignConfig
	SaveCampaignConfigs(list []CampaignConfig) error

	GetHomeLayout() []HomeModule
	SaveHomeLayout(mods []HomeModule) error
	GetTabs() []TabConfig
	SaveTabs(tabs []TabConfig) error
	GetTaskDefs() []TaskDef
	SaveTaskDefs(defs []TaskDef) error
	FilterUsers(f UserFilter) []UserView

	RewardHome(userID uint64) (*RewardHomeResp, error)
	Checkin(userID uint64) (balance, reward int, err error)
	ClaimTask(userID uint64, taskCode string) (balance, reward int, err error)
	AdUnlock(userID uint64, contentType, contentID, unitID string) (left int, err error)
	AdCoin(userID uint64) (balance, reward, left int, err error)
	ShareReward(userID uint64) (balance, reward int, err error)
	PushReward(userID uint64) (balance, reward int, err error)
}

type Binding struct {
	Method   string `json:"method"`
	Username string `json:"username,omitempty"`
}

type MeResp struct {
	UserID        uint64    `json:"user_id"`
	Username      string    `json:"username"`
	Nickname      string    `json:"nickname"`
	AccountType   string    `json:"account_type"`
	Coins         int       `json:"coins"`
	VIP           bool      `json:"vip"`
	VIPExpireAt   int64     `json:"vip_expire_at"`
	DeviceID      string    `json:"device_id"`
	AvatarURL     string    `json:"avatar_url"`
	Bindings      []Binding `json:"bindings"`
	NotifyEnabled bool      `json:"notify_enabled"`
}

type DetailView struct {
	Item       interface{} `json:"item"`
	ContentURL string      `json:"content_url"`
	PlayURL    string      `json:"play_url,omitempty"`
	LockReason string      `json:"lock_reason,omitempty"`
	Allowed    bool        `json:"allowed"`
}

type SearchHit struct {
	ID               string   `json:"id"`
	Type             string   `json:"type"`
	Title            string   `json:"title"`
	Summary          string   `json:"summary"`
	CoverURL         string   `json:"cover_url"`
	TitleHighlight   string   `json:"title_highlight"`
	SummaryHighlight string   `json:"summary_highlight"`
	Heat             int      `json:"heat,omitempty"`
	ReleasedAt       string   `json:"released_at,omitempty"`
	Tags             []string `json:"tags,omitempty"`
}

type UserFilter struct {
	Channel          string
	Platform         string
	AccountType      string
	IsVIP            *bool
	CoinMin          *int
	CoinMax          *int
	ActiveWithinDays *int
}

type UserView struct {
	UserID       uint64 `json:"user_id"`
	Nickname     string `json:"nickname"`
	AccountType  string `json:"account_type"`
	Channel      string `json:"channel"`
	Platform     string `json:"platform"`
	Coins        int    `json:"coins"`
	VIP          bool   `json:"vip"`
	VIPExpireAt  int64  `json:"vip_expire_at"`
	LastActiveAt int64  `json:"last_active_at"`
}

type TicketResp struct {
	Allowed   bool   `json:"allowed"`
	PlayURL   string `json:"play_url,omitempty"`
	Reason    string `json:"reason,omitempty"`
	CoinPrice int    `json:"coin_price,omitempty"`
	Access    string `json:"access,omitempty"`
}

type RemainingPackQuote struct {
	ContentID   string   `json:"content_id"`
	UnitIDs     []string `json:"unit_ids"`
	UnitCount   int      `json:"unit_count"`
	SumPrice    int      `json:"sum_price"`
	PackPrice   int      `json:"pack_price"`
	AlreadyDone bool     `json:"already_done"`
}

type RewardTaskView struct {
	TaskCode    string `json:"task_code"`
	Title       string `json:"title"`
	RewardCoins int    `json:"reward_coins"`
	RewardType  string `json:"reward_type"`
	RewardValue int    `json:"reward_value"`
	Status      string `json:"status"`
	Desc        string `json:"desc"`
}

type RewardHomeResp struct {
	CheckedInToday bool             `json:"checked_in_today"`
	CheckinReward  int              `json:"checkin_reward"`
	Streak         int              `json:"streak"`
	Schedule       []int            `json:"schedule"`
	Tasks          []RewardTaskView `json:"tasks"`
	Balance        int              `json:"balance"`
	AdUnlockLeft   int              `json:"ad_unlock_left"`
	AdCoinLeft     int              `json:"ad_coin_left"`
	PushClaimed    bool             `json:"push_claimed"`
}

type unitMeta struct {
	Access    string
	CoinPrice int
	PlayURL   string
	Title     string
	CoverURL  string
}

var (
	svcOnce sync.Once
	svcInst Service
)

func GetService() Service {
	svcOnce.Do(func() {
		svcInst = &DefaultService{store: newMemStore()}
	})
	return svcInst
}

// UserIDOccupied 判断账号表是否已有该 userID，供 RD006 游客发号避开正式账号。
func (s *DefaultService) UserIDOccupied(userID uint64) bool {
	if s == nil || s.store == nil || userID == 0 {
		return false
	}
	st := s.store
	st.mu.RLock()
	defer st.mu.RUnlock()
	_, ok := st.users[userID]
	return ok
}

// AccountStillGuest 账号表没有该用户，或账号类型仍是游客时返回 true。
// 游客签发用它判断设备映射用户是否还能回到原游客。
func (s *DefaultService) AccountStillGuest(userID uint64) bool {
	if s == nil || s.store == nil || userID == 0 {
		return true
	}
	st := s.store
	st.mu.RLock()
	defer st.mu.RUnlock()
	u := st.users[userID]
	if u == nil {
		return true
	}
	return u.AccountType == "" || u.AccountType == "guest"
}

// MirrorRDSession 把 RD006 签发的会话写入既有内存账号表，使历史、钱包等仍认这枚 bearer。
// dropToken 非空时删掉上一枚 access token。
func (s *DefaultService) MirrorRDSession(userID uint64, deviceID, fingerprint, os, appVer, accountType, token string, expireUnix int64, dropToken string) {
	if s == nil || s.store == nil || userID == 0 || token == "" {
		return
	}
	st := s.store
	st.mu.Lock()
	defer st.mu.Unlock()
	now := nowMs()
	if _, ok := st.devices[deviceID]; !ok && deviceID != "" {
		st.devices[deviceID] = &Device{
			ID: deviceID, Fingerprint: fingerprint, Platform: os, AppVer: appVer, CreatedAt: now,
		}
		if fingerprint != "" {
			st.fpIndex[fingerprint] = deviceID
		}
	}
	u := st.users[userID]
	if u == nil {
		u = &User{
			ID: userID, Nickname: fmt.Sprintf("游客%d", userID), AccountType: accountType,
			LastActiveAt: now, CreatedAt: now,
		}
		st.users[userID] = u
		if st.wallets[userID] == nil {
			st.wallets[userID] = &Wallet{UserID: userID, Balance: 0, UpdatedAt: now}
		}
	} else if accountType != "" {
		incomingGuest := accountType == "guest"
		existingFormal := u.AccountType != "" && u.AccountType != "guest"
		if incomingGuest && existingFormal {
			// 游客镜像不得把正式账号改成 guest，也不得把该 token 绑到原账号资料上。
			return
		}
		u.AccountType = accountType
		u.LastActiveAt = now
	}
	if deviceID != "" && (accountType == "" || accountType == "guest") {
		st.deviceGuest[deviceID] = userID
	}
	if st.nextUserID <= userID {
		st.nextUserID = userID + 1
	}
	if dropToken != "" {
		delete(st.sessions, dropToken)
	}
	exp := expireUnix * 1000
	if exp <= now {
		exp = now + int64(sessionDays)*24*int64(time.Hour/time.Millisecond)
	}
	st.sessions[token] = &Session{Token: token, UserID: userID, ExpireAt: exp}
}

type DefaultService struct {
	store *memStore
}

func (s *DefaultService) RegisterDevice(platform, appVer, fingerprint string) (*Device, error) {
	fingerprint = strings.TrimSpace(fingerprint)
	if fingerprint == "" {
		return nil, ErrParamInvalid
	}
	st := s.store
	st.mu.Lock()
	defer st.mu.Unlock()
	if id, ok := st.fpIndex[fingerprint]; ok {
		return st.devices[id], nil
	}
	id := "dev_" + randToken(8)
	d := &Device{
		ID:          id,
		Fingerprint: fingerprint,
		Platform:    platform,
		AppVer:      appVer,
		CreatedAt:   nowMs(),
	}
	st.devices[id] = d
	st.fpIndex[fingerprint] = id
	return d, nil
}

func (s *DefaultService) Register(username, password, nickname string) (*User, error) {
	display, key, err := normalizeUsername(username)
	if err != nil {
		return nil, err
	}
	if utf8.RuneCountInString(password) < minPasswordLen {
		return nil, ErrParamInvalid
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(nickname) == "" {
		nickname = display
	}
	st := s.store
	st.mu.Lock()
	defer st.mu.Unlock()
	if _, ok := st.userByKey[key]; ok {
		return nil, ErrUserExists
	}
	id := st.nextUserID
	st.nextUserID++
	u := &User{
		ID:           id,
		Username:     display,
		UsernameKey:  key,
		Nickname:     nickname,
		PasswordHash: string(hash),
		AccountType:  "password",
		LastActiveAt: nowMs(),
		CreatedAt:    nowMs(),
	}
	st.users[id] = u
	st.userByKey[key] = id
	st.wallets[id] = &Wallet{UserID: id, Balance: signupBonus, UpdatedAt: nowMs()}
	lid := fmt.Sprintf("signup:%d", id)
	st.ledgers[lid] = &Ledger{
		ID: lid, UserID: id, Delta: signupBonus, BizType: "signup", BizID: lid, CreatedAt: nowMs(),
	}
	st.ledgerList = append(st.ledgerList, st.ledgers[lid])
	// 注册即完成「完善资料」任务为可领
	tpKey := fmt.Sprintf("%d:profile:%s", id, today())
	st.tasks[tpKey] = &TaskProgress{UserID: id, TaskCode: "profile", Date: today(), Status: "claimable"}
	return u, nil
}

func (s *DefaultService) Login(username, password string) (string, *User, int64, error) {
	_, key, err := normalizeUsername(username)
	if err != nil {
		return "", nil, 0, err
	}
	st := s.store
	st.mu.Lock()
	defer st.mu.Unlock()
	uid, ok := st.userByKey[key]
	if !ok {
		return "", nil, 0, ErrNotFound
	}
	u := st.users[uid]
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)) != nil {
		return "", nil, 0, ErrWrongPassword
	}
	token := randToken(24)
	exp := time.Now().Add(sessionDays * 24 * time.Hour).UnixMilli()
	st.sessions[token] = &Session{Token: token, UserID: uid, ExpireAt: exp}
	return token, u, exp, nil
}

func (s *DefaultService) Logout(token string) error {
	if token == "" {
		return nil
	}
	st := s.store
	st.mu.Lock()
	defer st.mu.Unlock()
	delete(st.sessions, token)
	return nil
}

func (s *DefaultService) UserByToken(token string) (*User, error) {
	if token == "" {
		return nil, ErrUnauthorized
	}
	st := s.store
	st.mu.RLock()
	defer st.mu.RUnlock()
	sess, ok := st.sessions[token]
	if !ok || sess.ExpireAt < nowMs() {
		return nil, ErrUnauthorized
	}
	u := st.users[sess.UserID]
	if u == nil {
		return nil, ErrUnauthorized
	}
	cp := *u
	return &cp, nil
}

func (s *DefaultService) Me(userID uint64, deviceID string) (*MeResp, error) {
	st := s.store
	st.mu.RLock()
	defer st.mu.RUnlock()
	u := st.users[userID]
	if u == nil {
		return nil, ErrNotFound
	}
	bal := 0
	if w := st.wallets[userID]; w != nil {
		bal = w.Balance
	}
	vip, exp := vipLocked(st, userID)
	return &MeResp{
		UserID: u.ID, Username: u.Username, Nickname: u.Nickname, AccountType: u.AccountType,
		Coins: bal, VIP: vip, VIPExpireAt: exp, DeviceID: deviceID,
		AvatarURL: u.AvatarURL, Bindings: bindingsLocked(st, u), NotifyEnabled: notifyEnabledLocked(st, userID),
	}, nil
}

func (s *DefaultService) UpdateNickname(userID uint64, nickname string) (*User, error) {
	nickname = strings.TrimSpace(nickname)
	n := utf8.RuneCountInString(nickname)
	if n < 1 || n > 20 {
		return nil, ErrParamInvalid
	}
	st := s.store
	st.mu.Lock()
	defer st.mu.Unlock()
	u := st.users[userID]
	if u == nil {
		return nil, ErrNotFound
	}
	u.Nickname = nickname
	u.LastActiveAt = nowMs()
	cp := *u
	return &cp, nil
}

func (s *DefaultService) SetAvatarURL(userID uint64, avatarURL string) error {
	st := s.store
	st.mu.Lock()
	defer st.mu.Unlock()
	u := st.users[userID]
	if u == nil {
		return ErrNotFound
	}
	u.AvatarURL = avatarURL
	u.LastActiveAt = nowMs()
	return nil
}

func (s *DefaultService) SetThirdPartyProfile(userID uint64, nickname, avatarURL string) error {
	st := s.store
	st.mu.Lock()
	defer st.mu.Unlock()
	u := st.users[userID]
	if u == nil {
		return ErrNotFound
	}
	if strings.TrimSpace(nickname) != "" {
		u.Nickname = nickname
	}
	u.AvatarURL = avatarURL
	u.LastActiveAt = nowMs()
	return nil
}

func (s *DefaultService) Bindings(userID uint64) ([]Binding, error) {
	st := s.store
	st.mu.RLock()
	defer st.mu.RUnlock()
	u := st.users[userID]
	if u == nil {
		return nil, ErrNotFound
	}
	return bindingsLocked(st, u), nil
}

func (s *DefaultService) NotifyEnabled(userID uint64) (bool, error) {
	st := s.store
	st.mu.RLock()
	defer st.mu.RUnlock()
	if st.users[userID] == nil {
		return false, ErrNotFound
	}
	return notifyEnabledLocked(st, userID), nil
}

func (s *DefaultService) SetNotify(userID uint64, enabled bool) (bool, int, int, error) {
	if userID == 0 {
		return false, 0, 0, ErrNeedLogin
	}
	st := s.store
	st.mu.Lock()
	u := st.users[userID]
	if u == nil {
		st.mu.Unlock()
		return false, 0, 0, ErrNotFound
	}
	if u.AccountType == "guest" {
		st.mu.Unlock()
		return false, 0, 0, ErrForbidden
	}
	hadSet := st.notifySet[userID]
	prevOn := st.notifyOn[userID]
	st.notifySet[userID] = true
	st.notifyOn[userID] = enabled
	needReward := enabled && !st.pushClaimed[userID]
	st.mu.Unlock()

	reward := 0
	if needReward {
		_, got, err := s.PushReward(userID)
		if err != nil && err != ErrAlreadyDone {
			st.mu.Lock()
			if hadSet {
				st.notifySet[userID] = true
				st.notifyOn[userID] = prevOn
			} else {
				delete(st.notifySet, userID)
				delete(st.notifyOn, userID)
			}
			st.mu.Unlock()
			return false, 0, 0, err
		}
		reward = got
	}
	st.mu.RLock()
	defer st.mu.RUnlock()
	bal := 0
	if w := st.wallets[userID]; w != nil {
		bal = w.Balance
	}
	return enabled, reward, bal, nil
}

func notifyEnabledLocked(st *memStore, userID uint64) bool {
	if st.notifySet[userID] {
		return st.notifyOn[userID]
	}
	return st.pushClaimed[userID]
}

func bindingsLocked(st *memStore, u *User) []Binding {
	out := make([]Binding, 0)
	if u == nil || u.AccountType == "guest" || u.AccountType == "" {
		return out
	}
	if u.AccountType == "password" {
		out = append(out, Binding{Method: "password", Username: u.Username})
	}
	seen := map[string]struct{}{}
	add := func(method string) {
		if method == "" {
			return
		}
		if _, ok := seen[method]; ok {
			return
		}
		seen[method] = struct{}{}
		out = append(out, Binding{Method: method})
	}
	switch u.AccountType {
	case "google", "oauth_google":
		add("google")
	case "meta", "oauth_meta":
		add("meta")
	case "tiktok", "oauth_tiktok":
		add("tiktok")
	}
	for key, uid := range st.oauthBind {
		if uid != u.ID {
			continue
		}
		provider, _, _ := strings.Cut(key, ":")
		switch provider {
		case "google", "meta", "tiktok":
			add(provider)
		}
	}
	return out
}

func (s *DefaultService) HistoryList(userID uint64, deviceID string) ([]History, error) {
	st := s.store
	st.mu.RLock()
	defer st.mu.RUnlock()
	out := make([]History, 0)
	for _, h := range st.histories {
		if userID > 0 && h.UserID == userID {
			out = append(out, *h)
			continue
		}
		if userID == 0 && deviceID != "" && h.DeviceID == deviceID && h.UserID == 0 {
			out = append(out, *h)
		}
	}
	return out, nil
}

func (s *DefaultService) HistoryUpsert(userID uint64, deviceID string, h History) error {
	if h.ContentType == "" || h.ContentID == "" {
		return ErrParamInvalid
	}
	owner := fmt.Sprintf("u:%d", userID)
	if userID == 0 {
		if deviceID == "" {
			return ErrParamInvalid
		}
		owner = "d:" + deviceID
	}
	key := owner + ":" + h.ContentType + ":" + h.ContentID
	st := s.store
	st.mu.Lock()
	defer st.mu.Unlock()
	h.UserID = userID
	h.DeviceID = deviceID
	h.UpdatedAt = nowMs()
	st.histories[key] = &h
	if userID > 0 {
		markTaskClaimable(st, userID, "watch")
	}
	return nil
}

func (s *DefaultService) FavoriteList(userID uint64) ([]Favorite, error) {
	if userID == 0 {
		return nil, ErrNeedLogin
	}
	st := s.store
	st.mu.RLock()
	defer st.mu.RUnlock()
	out := make([]Favorite, 0)
	for _, f := range st.favorites {
		if f.UserID == userID {
			out = append(out, *f)
		}
	}
	return out, nil
}

func (s *DefaultService) FavoriteAdd(userID uint64, contentType, contentID string) error {
	if userID == 0 {
		return ErrNeedLogin
	}
	meta, err := resolveUnit(contentType, contentID, "")
	if err != nil {
		return err
	}
	key := fmt.Sprintf("%d:%s:%s", userID, contentType, contentID)
	st := s.store
	st.mu.Lock()
	defer st.mu.Unlock()
	st.favorites[key] = &Favorite{
		UserID: userID, ContentType: contentType, ContentID: contentID,
		Title: meta.Title, CoverURL: meta.CoverURL, CreatedAt: nowMs(),
	}
	return nil
}

func (s *DefaultService) FavoriteRemove(userID uint64, contentType, contentID string) error {
	if userID == 0 {
		return ErrNeedLogin
	}
	key := fmt.Sprintf("%d:%s:%s", userID, contentType, contentID)
	st := s.store
	st.mu.Lock()
	defer st.mu.Unlock()
	delete(st.favorites, key)
	return nil
}

func (s *DefaultService) WalletBalance(userID uint64) (int, error) {
	if userID == 0 {
		return 0, ErrNeedLogin
	}
	st := s.store
	st.mu.RLock()
	defer st.mu.RUnlock()
	if w := st.wallets[userID]; w != nil {
		return w.Balance, nil
	}
	return 0, nil
}

func (s *DefaultService) WalletLedger(userID uint64) ([]Ledger, error) {
	if userID == 0 {
		return nil, ErrNeedLogin
	}
	st := s.store
	st.mu.RLock()
	defer st.mu.RUnlock()
	out := make([]Ledger, 0)
	for _, l := range st.ledgerList {
		if l.UserID == userID {
			out = append(out, *l)
		}
	}
	return out, nil
}

func (s *DefaultService) VIPStatus(userID uint64) (bool, int64, error) {
	if userID == 0 {
		return false, 0, ErrNeedLogin
	}
	st := s.store
	st.mu.RLock()
	defer st.mu.RUnlock()
	vip, exp := vipLocked(st, userID)
	return vip, exp, nil
}

func (s *DefaultService) UnlockCoin(userID uint64, contentType, contentID, unitID string) (int, error) {
	if userID == 0 {
		return 0, ErrNeedLogin
	}
	meta, err := resolveUnit(contentType, contentID, unitID)
	if err != nil {
		return 0, err
	}
	if meta.Access != "coin" {
		return 0, ErrParamInvalid
	}
	price := meta.CoinPrice
	if price <= 0 {
		price = 10
	}
	unitKey := contentType + ":" + contentID + ":" + unitID
	bizID := fmt.Sprintf("unlock:%d:%s", userID, unitKey)

	st := s.store
	st.mu.Lock()
	defer st.mu.Unlock()
	if _, ok := st.unlocks[fmt.Sprintf("%d:%s", userID, unitKey)]; ok {
		bal := 0
		if w := st.wallets[userID]; w != nil {
			bal = w.Balance
		}
		return bal, nil
	}
	if _, ok := st.ledgers[bizID]; ok {
		bal := 0
		if w := st.wallets[userID]; w != nil {
			bal = w.Balance
		}
		return bal, nil
	}
	w := st.wallets[userID]
	if w == nil {
		w = &Wallet{UserID: userID}
		st.wallets[userID] = w
	}
	if w.Balance < price {
		return w.Balance, ErrInsufficient
	}
	w.Balance -= price
	w.UpdatedAt = nowMs()
	st.ledgers[bizID] = &Ledger{
		ID: bizID, UserID: userID, Delta: -price, BizType: "unlock", BizID: bizID, CreatedAt: nowMs(),
	}
	st.ledgerList = append(st.ledgerList, st.ledgers[bizID])
	st.unlocks[fmt.Sprintf("%d:%s", userID, unitKey)] = &Unlock{
		UserID: userID, UnitKey: unitKey, Source: "coin", CreatedAt: nowMs(),
	}
	return w.Balance, nil
}

func remainingLockedEpisodes(st *memStore, userID uint64, contentType, contentID string) (ids []string, sum int, err error) {
	item, err := catalogrepo.NewCatalog().Detail(contentType, contentID)
	if err != nil {
		return nil, 0, err
	}
	if contentType != "video" || len(item.Episodes) == 0 {
		return nil, 0, ErrParamInvalid
	}
	for _, ep := range item.Episodes {
		if ep.Access != "coin" {
			continue
		}
		unitKey := contentType + ":" + contentID + ":" + ep.ID
		if _, ok := st.unlocks[fmt.Sprintf("%d:%s", userID, unitKey)]; ok {
			continue
		}
		price := ep.CoinPrice
		if price <= 0 {
			price = 10
		}
		ids = append(ids, ep.ID)
		sum += price
	}
	return ids, sum, nil
}

func packPriceFromSum(sum int) int {
	if sum <= 0 {
		return 0
	}
	p := sum * 80 / 100
	if p >= sum {
		p = sum - 1
	}
	if p < 1 {
		p = 1
	}
	return p
}

func (s *DefaultService) RemainingPackQuote(userID uint64, contentType, contentID string) (*RemainingPackQuote, error) {
	if userID == 0 {
		return nil, ErrNeedLogin
	}
	st := s.store
	st.mu.RLock()
	defer st.mu.RUnlock()
	ids, sum, err := remainingLockedEpisodes(st, userID, contentType, contentID)
	if err != nil {
		return nil, err
	}
	q := &RemainingPackQuote{
		ContentID: contentID, UnitIDs: ids, UnitCount: len(ids), SumPrice: sum, PackPrice: packPriceFromSum(sum),
		AlreadyDone: len(ids) == 0,
	}
	return q, nil
}

func (s *DefaultService) UnlockRemainingPack(userID uint64, contentType, contentID string) (int, int, int, error) {
	if userID == 0 {
		return 0, 0, 0, ErrNeedLogin
	}
	st := s.store
	st.mu.Lock()
	defer st.mu.Unlock()
	ids, sum, err := remainingLockedEpisodes(st, userID, contentType, contentID)
	if err != nil {
		return 0, 0, 0, err
	}
	bal := 0
	if w := st.wallets[userID]; w != nil {
		bal = w.Balance
	}
	if len(ids) == 0 {
		return bal, 0, 0, nil
	}
	pack := packPriceFromSum(sum)
	bizID := fmt.Sprintf("unlock_pack:%d:%s:%s", userID, contentType, contentID)
	if _, ok := st.ledgers[bizID]; ok {
		// 幂等：已打包过则只补写缺的 unlock 行
		for _, id := range ids {
			unitKey := contentType + ":" + contentID + ":" + id
			uk := fmt.Sprintf("%d:%s", userID, unitKey)
			if _, ok := st.unlocks[uk]; !ok {
				st.unlocks[uk] = &Unlock{UserID: userID, UnitKey: unitKey, Source: "pack", CreatedAt: nowMs()}
			}
		}
		return bal, 0, len(ids), nil
	}
	w := st.wallets[userID]
	if w == nil {
		w = &Wallet{UserID: userID}
		st.wallets[userID] = w
	}
	if w.Balance < pack {
		return w.Balance, 0, 0, ErrInsufficient
	}
	w.Balance -= pack
	w.UpdatedAt = nowMs()
	st.ledgers[bizID] = &Ledger{
		ID: bizID, UserID: userID, Delta: -pack, BizType: "unlock_pack", BizID: bizID, CreatedAt: nowMs(),
	}
	st.ledgerList = append(st.ledgerList, st.ledgers[bizID])
	for _, id := range ids {
		unitKey := contentType + ":" + contentID + ":" + id
		st.unlocks[fmt.Sprintf("%d:%s", userID, unitKey)] = &Unlock{
			UserID: userID, UnitKey: unitKey, Source: "pack", CreatedAt: nowMs(),
		}
	}
	return w.Balance, pack, len(ids), nil
}

func (s *DefaultService) PlayTicket(userID uint64, contentType, contentID, unitID string) (*TicketResp, error) {
	meta, err := resolveUnit(contentType, contentID, unitID)
	if err != nil {
		return nil, err
	}
	access := meta.Access
	if access == "" {
		access = "free"
	}
	resp := &TicketResp{Access: access, CoinPrice: meta.CoinPrice, PlayURL: meta.PlayURL}
	if access == "free" {
		resp.Allowed = true
		return resp, nil
	}
	st := s.store
	st.mu.RLock()
	defer st.mu.RUnlock()
	if userID > 0 {
		unitKey := contentType + ":" + contentID + ":" + unitID
		if _, ok := st.unlocks[fmt.Sprintf("%d:%s", userID, unitKey)]; ok {
			resp.Allowed = true
			return resp, nil
		}
		// VIP 只放行短剧。小说和漫画仍按各自 access，不因会员开通。
		if contentType == "video" {
			if vip, _ := vipLocked(st, userID); vip {
				resp.Allowed = true
				return resp, nil
			}
		}
	}
	resp.Allowed = false
	switch access {
	case "vip":
		resp.Reason = "本章不在短剧会员范围内"
	case "coin":
		price := meta.CoinPrice
		if price <= 0 {
			price = 10
		}
		resp.CoinPrice = price
		resp.Reason = fmt.Sprintf("需要 %d 金币解锁", price)
	default:
		resp.Reason = "无访问权限"
	}
	return resp, nil
}

func skuEnabled(sk Sku) bool {
	return sk.Enabled == nil || *sk.Enabled
}

func (s *DefaultService) PaywallList() []Sku {
	st := s.store
	st.mu.RLock()
	defer st.mu.RUnlock()
	out := make([]Sku, 0, len(st.skus))
	for _, sk := range st.skus {
		if sk.ID == "" || !skuEnabled(sk) {
			continue
		}
		out = append(out, sk)
	}
	if len(out) == 0 {
		return defaultSKUs()
	}
	return out
}

func (s *DefaultService) Checkout(userID uint64, skuID string) (*Order, string, bool, error) {
	if userID == 0 {
		return nil, "", false, ErrNeedLogin
	}
	st := s.store
	st.mu.Lock()
	defer st.mu.Unlock()
	found := findSKU(st.skus, skuID)
	if found == nil || !skuEnabled(*found) {
		return nil, "", false, ErrNotFound
	}
	now := nowMs()
	off := resolveOfferLocked(st, userID, found, now)
	id := "ord_" + randToken(8)
	o := &Order{
		ID: id, UserID: userID, SkuID: skuID, Status: "pending", CreatedAt: now,
		Snap: true, CampaignID: off.ID, PayCents: off.PayCents,
		GrantBonus: off.Bonus, GrantExtra: off.Extra, GrantDays: off.Days,
	}
	st.orders[id] = o
	// MVP：无 Stripe 密钥时走本地 mock checkout
	return o, "/pay/result?order_id=" + id, true, nil
}

func (s *DefaultService) ConfirmMock(userID uint64, orderID string) error {
	if userID == 0 {
		return ErrNeedLogin
	}
	st := s.store
	st.mu.Lock()
	defer st.mu.Unlock()
	o := st.orders[orderID]
	if o == nil || o.UserID != userID {
		return ErrNotFound
	}
	if o.Status == "paid" {
		return nil
	}
	sku := findSKU(st.skus, o.SkuID)
	if sku == nil {
		return ErrNotFound
	}
	o.Status = "paid"
	if sku.Kind == "coin_pack" {
		if err := creditLocked(st, userID, sku.Coins, "purchase", "order:"+orderID); err != nil {
			return err
		}
		bonus := sku.BonusCoins
		extra := 0
		if o.Snap {
			bonus = o.GrantBonus
			extra = o.GrantExtra
		} else if st.coinPackOnce[userID] {
			bonus = 0
		}
		if bonus > 0 {
			if err := creditLocked(st, userID, bonus, "first_bonus", "order:"+orderID+":bonus"); err != nil {
				return err
			}
		}
		if extra > 0 {
			if err := creditLocked(st, userID, extra, "campaign", "order:"+orderID+":extra"); err != nil {
				return err
			}
		}
		st.coinPackOnce[userID] = true
		return nil
	}
	if sku.Kind == "vip" {
		days := sku.VIPDays
		if o.Snap {
			days += o.GrantDays
			if o.GrantDays > 0 {
				st.vipWeekBonus[userID] = true
			}
		} else if sku.ID == "vip_week" && !st.vipWeekBonus[userID] {
			days += 3
			st.vipWeekBonus[userID] = true
		}
		now := nowMs()
		v := st.vips[userID]
		base := now
		if v != nil && v.ExpireAt > base {
			base = v.ExpireAt
		}
		exp := base + int64(days)*24*time.Hour.Milliseconds()
		st.vips[userID] = &VIP{UserID: userID, ExpireAt: exp}
		return nil
	}
	return ErrParamInvalid
}

func (s *DefaultService) RewardHome(userID uint64) (*RewardHomeResp, error) {
	if userID == 0 {
		return nil, ErrNeedLogin
	}
	st := s.store
	st.mu.Lock()
	defer st.mu.Unlock()
	checked, reward, streak := checkinViewLocked(st, userID)
	bal := 0
	if w := st.wallets[userID]; w != nil {
		bal = w.Balance
	}
	tasks := make([]RewardTaskView, 0, len(st.taskDefs))
	for _, td := range st.taskDefs {
		if !td.Enabled {
			continue
		}
		coins := 0
		if td.RewardType == "coins" {
			coins = td.RewardValue
		}
		stt := taskStatus(st, userID, td.TaskCode)
		if td.TaskCode == "vip_trial" && stt == "todo" {
			// 有观看历史则可领
			if taskStatus(st, userID, "watch") != "todo" {
				stt = "claimable"
				tpKey := fmt.Sprintf("%d:%s:%s", userID, td.TaskCode, today())
				st.tasks[tpKey] = &TaskProgress{UserID: userID, TaskCode: td.TaskCode, Date: today(), Status: "claimable"}
			}
		}
		tasks = append(tasks, RewardTaskView{
			TaskCode: td.TaskCode, Title: td.Title, Desc: td.Desc,
			RewardCoins: coins, RewardType: td.RewardType, RewardValue: td.RewardValue, Status: stt,
		})
	}
	schedule := append([]int(nil), checkinTable...)
	return &RewardHomeResp{
		CheckedInToday: checked,
		CheckinReward:  reward,
		Streak:         streak,
		Schedule:       schedule,
		Tasks:          tasks,
		Balance:        bal,
		AdUnlockLeft:   dailyLeft(st.adUnlock, userID, adUnlockCap),
		AdCoinLeft:     dailyLeft(st.adCoin, userID, adCoinCap),
		PushClaimed:    st.pushClaimed[userID],
	}, nil
}

func (s *DefaultService) Checkin(userID uint64) (int, int, error) {
	if userID == 0 {
		return 0, 0, ErrNeedLogin
	}
	st := s.store
	st.mu.Lock()
	defer st.mu.Unlock()
	key := fmt.Sprintf("%d:%s", userID, today())
	if _, ok := st.checkins[key]; ok {
		bal := 0
		if w := st.wallets[userID]; w != nil {
			bal = w.Balance
		}
		return bal, 0, ErrAlreadyDone
	}
	streak := nextStreakLocked(st, userID)
	reward := checkinTable[streak-1]
	st.checkins[key] = struct{}{}
	st.streaks[userID] = &checkinState{LastDate: today(), Streak: streak}
	if err := creditLocked(st, userID, reward, "checkin", key); err != nil {
		return 0, 0, err
	}
	return st.wallets[userID].Balance, reward, nil
}

func (s *DefaultService) ClaimTask(userID uint64, taskCode string) (int, int, error) {
	if userID == 0 {
		return 0, 0, ErrNeedLogin
	}
	st := s.store
	st.mu.Lock()
	defer st.mu.Unlock()
	var def *TaskDef
	for i := range st.taskDefs {
		if st.taskDefs[i].TaskCode == taskCode && st.taskDefs[i].Enabled {
			def = &st.taskDefs[i]
			break
		}
	}
	if def == nil {
		return 0, 0, ErrNotFound
	}
	tpKey := fmt.Sprintf("%d:%s:%s", userID, taskCode, today())
	tp := st.tasks[tpKey]
	if tp == nil || tp.Status != "claimable" {
		bal := 0
		if w := st.wallets[userID]; w != nil {
			bal = w.Balance
		}
		if tp != nil && tp.Status == "done" {
			return bal, 0, ErrAlreadyDone
		}
		return bal, 0, ErrForbidden
	}
	biz := fmt.Sprintf("task:%d:%s:%s", userID, taskCode, today())
	if def.RewardType == "vip_days" {
		if _, ok := st.ledgers[biz]; ok {
			bal := 0
			if w := st.wallets[userID]; w != nil {
				bal = w.Balance
			}
			return bal, 0, ErrAlreadyDone
		}
		now := nowMs()
		v := st.vips[userID]
		base := now
		if v != nil && v.ExpireAt > base {
			base = v.ExpireAt
		}
		exp := base + int64(def.RewardValue)*24*time.Hour.Milliseconds()
		st.vips[userID] = &VIP{UserID: userID, ExpireAt: exp}
		st.ledgers[biz] = &Ledger{ID: biz, UserID: userID, Delta: 0, BizType: "task_vip", BizID: biz, CreatedAt: now}
		st.ledgerList = append(st.ledgerList, st.ledgers[biz])
		tp.Status = "done"
		bal := 0
		if w := st.wallets[userID]; w != nil {
			bal = w.Balance
		}
		return bal, def.RewardValue, nil
	}
	reward := def.RewardValue
	if err := creditLocked(st, userID, reward, "task", biz); err != nil {
		return 0, 0, err
	}
	tp.Status = "done"
	return st.wallets[userID].Balance, reward, nil
}

const (
	adUnlockCap  = 5
	adCoinCap    = 5
	adCoinReward = 10
	shareCoins   = 5
	pushCoins    = 20
)

func (s *DefaultService) AdUnlock(userID uint64, contentType, contentID, unitID string) (int, error) {
	if userID == 0 {
		return 0, ErrNeedLogin
	}
	meta, err := resolveUnit(contentType, contentID, unitID)
	if err != nil {
		return 0, err
	}
	if meta.Access != "coin" {
		return 0, ErrParamInvalid
	}
	unitKey := contentType + ":" + contentID + ":" + unitID
	st := s.store
	st.mu.Lock()
	defer st.mu.Unlock()
	if _, ok := st.unlocks[fmt.Sprintf("%d:%s", userID, unitKey)]; ok {
		return dailyLeft(st.adUnlock, userID, adUnlockCap), nil
	}
	left, ok := consumeDaily(st.adUnlock, userID, adUnlockCap)
	if !ok {
		return 0, ErrDailyLimit
	}
	st.unlocks[fmt.Sprintf("%d:%s", userID, unitKey)] = &Unlock{
		UserID: userID, UnitKey: unitKey, Source: "ad", CreatedAt: nowMs(),
	}
	return left, nil
}

func (s *DefaultService) AdCoin(userID uint64) (int, int, int, error) {
	if userID == 0 {
		return 0, 0, 0, ErrNeedLogin
	}
	st := s.store
	st.mu.Lock()
	defer st.mu.Unlock()
	left, ok := consumeDaily(st.adCoin, userID, adCoinCap)
	if !ok {
		bal := 0
		if w := st.wallets[userID]; w != nil {
			bal = w.Balance
		}
		return bal, 0, 0, ErrDailyLimit
	}
	biz := fmt.Sprintf("adcoin:%d:%s:%d", userID, today(), adCoinCap-left)
	if err := creditLocked(st, userID, adCoinReward, "ad_coin", biz); err != nil {
		return 0, 0, left, err
	}
	return st.wallets[userID].Balance, adCoinReward, left, nil
}

func (s *DefaultService) ShareReward(userID uint64) (int, int, error) {
	if userID == 0 {
		return 0, 0, ErrNeedLogin
	}
	st := s.store
	st.mu.Lock()
	defer st.mu.Unlock()
	key := fmt.Sprintf("%d:%s", userID, today())
	bal := 0
	if w := st.wallets[userID]; w != nil {
		bal = w.Balance
	}
	if _, ok := st.shareDay[key]; ok {
		return bal, 0, ErrAlreadyDone
	}
	st.shareDay[key] = struct{}{}
	if err := creditLocked(st, userID, shareCoins, "share", "share:"+key); err != nil {
		return 0, 0, err
	}
	return st.wallets[userID].Balance, shareCoins, nil
}

func (s *DefaultService) PushReward(userID uint64) (int, int, error) {
	if userID == 0 {
		return 0, 0, ErrNeedLogin
	}
	st := s.store
	st.mu.Lock()
	defer st.mu.Unlock()
	bal := 0
	if w := st.wallets[userID]; w != nil {
		bal = w.Balance
	}
	if st.pushClaimed[userID] {
		return bal, 0, ErrAlreadyDone
	}
	st.pushClaimed[userID] = true
	biz := fmt.Sprintf("push:%d", userID)
	if err := creditLocked(st, userID, pushCoins, "push", biz); err != nil {
		return 0, 0, err
	}
	return st.wallets[userID].Balance, pushCoins, nil
}

func dailyLeft(m map[uint64]*dailyCount, userID uint64, cap int) int {
	st := m[userID]
	if st == nil || st.Date != today() {
		return cap
	}
	if st.N >= cap {
		return 0
	}
	return cap - st.N
}

func consumeDaily(m map[uint64]*dailyCount, userID uint64, cap int) (int, bool) {
	d := today()
	st := m[userID]
	if st == nil || st.Date != d {
		st = &dailyCount{Date: d}
		m[userID] = st
	}
	if st.N >= cap {
		return 0, false
	}
	st.N++
	return cap - st.N, true
}

func normalizeUsername(raw string) (display, key string, err error) {
	display = strings.TrimSpace(raw)
	n := utf8.RuneCountInString(display)
	if n < minUsernameLen || n > maxUsernameLen {
		return "", "", ErrParamInvalid
	}
	return display, strings.ToLower(display), nil
}

func nextStreakLocked(st *memStore, userID uint64) int {
	stt := st.streaks[userID]
	if stt == nil {
		return 1
	}
	if stt.LastDate == yesterday() {
		if stt.Streak >= len(checkinTable) {
			return 1
		}
		return stt.Streak + 1
	}
	return 1
}

func checkinViewLocked(st *memStore, userID uint64) (checked bool, reward, streak int) {
	_, checked = st.checkins[fmt.Sprintf("%d:%s", userID, today())]
	stt := st.streaks[userID]
	if checked && stt != nil && stt.Streak >= 1 && stt.Streak <= len(checkinTable) {
		return true, checkinTable[stt.Streak-1], stt.Streak
	}
	next := nextStreakLocked(st, userID)
	return false, checkinTable[next-1], 0
}

func vipLocked(st *memStore, userID uint64) (bool, int64) {
	v := st.vips[userID]
	if v == nil || v.ExpireAt < nowMs() {
		return false, 0
	}
	return true, v.ExpireAt
}

func creditLocked(st *memStore, userID uint64, delta int, bizType, bizID string) error {
	if _, ok := st.ledgers[bizID]; ok {
		return nil
	}
	w := st.wallets[userID]
	if w == nil {
		w = &Wallet{UserID: userID}
		st.wallets[userID] = w
	}
	w.Balance += delta
	w.UpdatedAt = nowMs()
	l := &Ledger{ID: bizID, UserID: userID, Delta: delta, BizType: bizType, BizID: bizID, CreatedAt: nowMs()}
	st.ledgers[bizID] = l
	st.ledgerList = append(st.ledgerList, l)
	return nil
}

func markTaskClaimable(st *memStore, userID uint64, taskCode string) {
	key := fmt.Sprintf("%d:%s:%s", userID, taskCode, today())
	if tp, ok := st.tasks[key]; ok {
		if tp.Status == "todo" {
			tp.Status = "claimable"
		}
		return
	}
	st.tasks[key] = &TaskProgress{UserID: userID, TaskCode: taskCode, Date: today(), Status: "claimable"}
}

func taskStatus(st *memStore, userID uint64, taskCode string) string {
	key := fmt.Sprintf("%d:%s:%s", userID, taskCode, today())
	if tp, ok := st.tasks[key]; ok {
		return tp.Status
	}
	return "todo"
}

func resolveUnit(contentType, contentID, unitID string) (*unitMeta, error) {
	item, err := catalogrepo.NewCatalog().Detail(contentType, contentID)
	if err != nil {
		return nil, err
	}
	meta := &unitMeta{Title: item.Title, CoverURL: item.CoverURL, PlayURL: item.PlayURL, Access: "free"}
	if item.Access != "" {
		meta.Access = item.Access
		meta.CoinPrice = item.CoinPrice
	}
	switch contentType {
	case "video":
		if len(item.Episodes) > 0 {
			if unitID == "" || unitID == "main" {
				unitID = item.Episodes[0].ID
			}
			for _, ep := range item.Episodes {
				if ep.ID != unitID {
					continue
				}
				if ep.PlayURL != "" {
					meta.PlayURL = ep.PlayURL
				}
				if ep.Access != "" {
					meta.Access = ep.Access
					meta.CoinPrice = ep.CoinPrice
				}
				return meta, nil
			}
			return nil, ErrNotFound
		}
		if unitID == "" {
			unitID = "main"
		}
		return meta, nil
	case "novel":
		for _, ch := range item.Chapters {
			if ch.ID == unitID {
				if ch.Access != "" {
					meta.Access = ch.Access
					meta.CoinPrice = ch.CoinPrice
				}
				return meta, nil
			}
		}
		if unitID == "" && len(item.Chapters) > 0 {
			ch := item.Chapters[0]
			meta.Access = ch.Access
			meta.CoinPrice = ch.CoinPrice
			if meta.Access == "" {
				meta.Access = "free"
			}
			return meta, nil
		}
		return nil, ErrNotFound
	case "comic":
		if len(item.Episodes) > 0 {
			for _, ep := range item.Episodes {
				for _, p := range ep.Pages {
					if p.ID != unitID {
						continue
					}
					access, price := p.Access, p.CoinPrice
					if access == "" {
						access, price = ep.Access, ep.CoinPrice
					}
					if access != "" {
						meta.Access = access
						meta.CoinPrice = price
					}
					meta.PlayURL = p.ImageURL
					return meta, nil
				}
			}
			return nil, ErrNotFound
		}
		for _, p := range item.Pages {
			if p.ID == unitID {
				if p.Access != "" {
					meta.Access = p.Access
					meta.CoinPrice = p.CoinPrice
				}
				meta.PlayURL = p.ImageURL
				return meta, nil
			}
		}
		return nil, ErrNotFound
	default:
		return nil, ErrParamInvalid
	}
}
