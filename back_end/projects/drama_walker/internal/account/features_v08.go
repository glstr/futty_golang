package account

import (
	"encoding/base64"
	"fmt"
	"html"
	"sort"
	"strings"
	"time"

	catalogrepo "github.com/glstr/futty_golang/back_end/projects/drama_walker/content/repo"
	userrepo "github.com/glstr/futty_golang/back_end/projects/drama_walker/repo/user"
)

func (s *DefaultService) IssueGuest(deviceID, platform, channel string) (string, *User, int64, error) {
	deviceID = strings.TrimSpace(deviceID)
	if deviceID == "" {
		return "", nil, 0, ErrParamInvalid
	}
	st := s.store
	st.mu.Lock()
	defer st.mu.Unlock()
	// 进程重启后内存设备表为空；兼容前端仍持有旧 device_id，自动补登记
	if _, ok := st.devices[deviceID]; !ok {
		st.devices[deviceID] = &Device{
			ID:          deviceID,
			Fingerprint: "recover:" + deviceID,
			Platform:    platform,
			AppVer:      "",
			CreatedAt:   nowMs(),
		}
	}
	if uid, ok := st.deviceGuest[deviceID]; ok {
		u := st.users[uid]
		if u != nil && u.AccountType == "guest" {
			token, exp := issueSessionLocked(st, uid)
			u.LastActiveAt = nowMs()
			cp := *u
			return token, &cp, exp, nil
		}
	}
	id := st.nextUserID
	st.nextUserID++
	u := &User{
		ID: id, Nickname: fmt.Sprintf("游客%d", id), AccountType: "guest",
		Channel: channel, Platform: platform, LastActiveAt: nowMs(), CreatedAt: nowMs(),
	}
	st.users[id] = u
	st.deviceGuest[deviceID] = id
	st.wallets[id] = &Wallet{UserID: id, Balance: 0, UpdatedAt: nowMs()}
	token, exp := issueSessionLocked(st, id)
	cp := *u
	return token, &cp, exp, nil
}

func issueSessionLocked(st *memStore, uid uint64) (string, int64) {
	token := randToken(24)
	exp := time.Now().Add(sessionDays * 24 * time.Hour).UnixMilli()
	st.sessions[token] = &Session{Token: token, UserID: uid, ExpireAt: exp}
	return token, exp
}

func (s *DefaultService) LoginMerge(username, password, guestToken string) (string, *User, int64, error) {
	token, u, exp, err := s.Login(username, password)
	if err != nil {
		return "", nil, 0, err
	}
	if guestToken != "" {
		if gu, err2 := s.UserByToken(guestToken); err2 == nil && gu != nil && gu.ID != u.ID {
			_ = s.mergeGuest(gu.ID, u.ID)
		}
	}
	return token, u, exp, nil
}

func (s *DefaultService) OAuthMock(provider, mockIDToken, guestToken, deviceID, platform, channel string) (string, *User, int64, error) {
	provider = strings.ToLower(strings.TrimSpace(provider))
	if provider != "google" && provider != "meta" && provider != "tiktok" {
		return "", nil, 0, ErrParamInvalid
	}
	subject, err := parseMockIDToken(provider, mockIDToken)
	if err != nil {
		return "", nil, 0, err
	}
	bindKey := provider + ":" + subject
	accountType := "oauth_" + provider

	st := s.store
	st.mu.Lock()

	var guestUID uint64
	if guestToken != "" {
		if sess, ok := st.sessions[guestToken]; ok && sess.ExpireAt >= nowMs() {
			if gu := st.users[sess.UserID]; gu != nil && gu.AccountType == "guest" {
				guestUID = gu.ID
			}
		}
	}

	targetUID := uint64(0)
	if uid, ok := st.oauthBind[bindKey]; ok {
		if st.users[uid] == nil {
			st.mu.Unlock()
			return "", nil, 0, ErrNotFound
		}
		targetUID = uid
	} else if guestUID > 0 {
		targetUID = guestUID
	} else {
		targetUID = st.nextUserID
		st.nextUserID++
	}
	st.mu.Unlock()

	avatarURL, aerr := saveProviderAvatar(targetUID, provider)
	if aerr != nil {
		return "", nil, 0, aerr
	}

	st.mu.Lock()
	if uid, ok := st.oauthBind[bindKey]; ok {
		u := st.users[uid]
		if u == nil {
			st.mu.Unlock()
			return "", nil, 0, ErrNotFound
		}
		if uid != targetUID {
			st.mu.Unlock()
			avatarURL, aerr = saveProviderAvatar(uid, provider)
			if aerr != nil {
				return "", nil, 0, aerr
			}
			st.mu.Lock()
			u = st.users[uid]
			if u == nil {
				st.mu.Unlock()
				return "", nil, 0, ErrNotFound
			}
		}
		if guestUID > 0 && guestUID != uid {
			st.mu.Unlock()
			_ = s.mergeGuest(guestUID, uid)
			st.mu.Lock()
			u = st.users[uid]
			if u == nil {
				st.mu.Unlock()
				return "", nil, 0, ErrNotFound
			}
		}
		u.LastActiveAt = nowMs()
		if platform != "" {
			u.Platform = platform
		}
		u.Nickname = providerNick(provider, subject)
		u.AvatarURL = avatarURL
		token, exp := issueSessionLocked(st, uid)
		cp := *u
		st.mu.Unlock()
		return token, &cp, exp, nil
	}

	var u *User
	if guestUID > 0 {
		u = st.users[guestUID]
		if u == nil || u.AccountType != "guest" {
			u = nil
		}
	}
	if u != nil {
		if u.ID != targetUID {
			st.mu.Unlock()
			avatarURL, aerr = saveProviderAvatar(u.ID, provider)
			if aerr != nil {
				return "", nil, 0, aerr
			}
			st.mu.Lock()
			u = st.users[guestUID]
			if u == nil || u.AccountType != "guest" {
				st.mu.Unlock()
				return "", nil, 0, ErrNotFound
			}
		}
		u.AccountType = accountType
		u.Nickname = providerNick(provider, subject)
		u.AvatarURL = avatarURL
		u.Channel = firstNonEmpty(channel, u.Channel)
		u.Platform = firstNonEmpty(platform, u.Platform)
		u.LastActiveAt = nowMs()
		// 升级正式号发新人礼（游客无新人礼）
		grantSignupBonusLocked(st, u.ID)
		markTaskClaimable(st, u.ID, "profile")
	} else {
		id := targetUID
		if st.users[id] != nil {
			id = st.nextUserID
			st.nextUserID++
			st.mu.Unlock()
			avatarURL, aerr = saveProviderAvatar(id, provider)
			if aerr != nil {
				return "", nil, 0, aerr
			}
			st.mu.Lock()
		}
		u = &User{
			ID: id, Nickname: providerNick(provider, subject), AccountType: accountType,
			AvatarURL: avatarURL,
			Channel:   channel, Platform: platform, LastActiveAt: nowMs(), CreatedAt: nowMs(),
		}
		st.users[id] = u
		grantSignupBonusLocked(st, id)
		markTaskClaimable(st, id, "profile")
	}
	st.oauthBind[bindKey] = u.ID
	if deviceID != "" {
		delete(st.deviceGuest, deviceID)
	}
	token, exp := issueSessionLocked(st, u.ID)
	cp := *u
	st.mu.Unlock()
	return token, &cp, exp, nil
}

func parseMockIDToken(provider, token string) (string, error) {
	token = strings.TrimSpace(token)
	prefix := "mock:" + provider + ":"
	if !strings.HasPrefix(token, prefix) {
		return "", ErrParamInvalid
	}
	sub := strings.TrimSpace(token[len(prefix):])
	if sub == "" {
		return "", ErrParamInvalid
	}
	return sub, nil
}

func providerNick(provider, subject string) string {
	return provider + "用户" + subject
}

func SaveProviderAvatar(userID uint64, provider string) (string, error) {
	return saveProviderAvatar(userID, provider)
}

func FallbackProviderNick(provider, subject string) string {
	return providerNick(provider, subject)
}

func saveProviderAvatar(userID uint64, provider string) (string, error) {
	_, url, err := userrepo.SaveAvatar(userID, providerAvatarPNG(provider))
	return url, err
}

func providerAvatarPNG(provider string) []byte {
	var raw string
	switch provider {
	case "meta":
		raw = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAIAAACQd1PeAAAADElEQVR42mOQKP8EAAIsAYLXiInwAAAAAElFTkSuQmCC"
	case "tiktok":
		raw = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAIAAACQd1PeAAAADElEQVR42mNgYGAAAAAEAAHI6uv5AAAAAElFTkSuQmCC"
	default:
		raw = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAIAAACQd1PeAAAADElEQVR42mNwav0CAALIAbyoSlpoAAAAAElFTkSuQmCC"
	}
	data, err := base64.StdEncoding.DecodeString(raw)
	if err != nil {
		return nil
	}
	return data
}

func firstNonEmpty(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return a
	}
	return b
}

func grantSignupBonusLocked(st *memStore, uid uint64) {
	lid := fmt.Sprintf("signup:%d", uid)
	if _, ok := st.ledgers[lid]; ok {
		return
	}
	_ = creditLocked(st, uid, signupBonus, "signup", lid)
}

func (s *DefaultService) mergeGuest(fromUID, toUID uint64) error {
	if fromUID == 0 || toUID == 0 || fromUID == toUID {
		return nil
	}
	key := fmt.Sprintf("%d->%d", fromUID, toUID)
	st := s.store
	st.mu.Lock()
	defer st.mu.Unlock()
	if _, ok := st.mergeDone[key]; ok {
		return nil
	}
	// histories
	for k, h := range st.histories {
		if h.UserID != fromUID {
			continue
		}
		nk := fmt.Sprintf("u:%d:%s:%s", toUID, h.ContentType, h.ContentID)
		if old, ok := st.histories[nk]; ok {
			if h.UpdatedAt > old.UpdatedAt {
				cp := *h
				cp.UserID = toUID
				st.histories[nk] = &cp
			}
		} else {
			cp := *h
			cp.UserID = toUID
			st.histories[nk] = &cp
		}
		delete(st.histories, k)
	}
	// favorites
	for k, f := range st.favorites {
		if f.UserID != fromUID {
			continue
		}
		nk := fmt.Sprintf("%d:%s:%s", toUID, f.ContentType, f.ContentID)
		if _, ok := st.favorites[nk]; !ok {
			cp := *f
			cp.UserID = toUID
			st.favorites[nk] = &cp
		}
		delete(st.favorites, k)
	}
	// wallet
	fromW := st.wallets[fromUID]
	if fromW != nil && fromW.Balance > 0 {
		_ = creditLocked(st, toUID, fromW.Balance, "merge", key+":coins")
		fromW.Balance = 0
	}
	// unlocks
	for k, un := range st.unlocks {
		if un.UserID != fromUID {
			continue
		}
		nk := fmt.Sprintf("%d:%s", toUID, un.UnitKey)
		if _, ok := st.unlocks[nk]; !ok {
			st.unlocks[nk] = &Unlock{UserID: toUID, UnitKey: un.UnitKey, Source: un.Source, CreatedAt: un.CreatedAt}
		}
		delete(st.unlocks, k)
	}
	// vip max expire
	fv, tv := st.vips[fromUID], st.vips[toUID]
	if fv != nil {
		if tv == nil || fv.ExpireAt > tv.ExpireAt {
			st.vips[toUID] = &VIP{UserID: toUID, ExpireAt: fv.ExpireAt}
		}
	}
	if u := st.users[fromUID]; u != nil {
		u.AccountType = "guest_merged"
	}
	st.mergeDone[key] = struct{}{}
	return nil
}

func (s *DefaultService) CatalogDetailView(userID uint64, contentType, contentID, unitID string) (*DetailView, error) {
	item, err := catalogrepo.NewCatalog().Detail(contentType, contentID)
	if err != nil {
		return nil, err
	}
	contentURL := fmt.Sprintf("/detail/%s/%s", contentType, contentID)
	view := &DetailView{Item: item, ContentURL: contentURL}
	if unitID == "" {
		switch contentType {
		case "video", "comic":
			if len(item.Episodes) > 0 {
				unitID = item.Episodes[0].ID
			}
		case "novel":
			if len(item.Chapters) > 0 {
				unitID = item.Chapters[0].ID
			}
		}
	}
	if unitID == "" {
		view.Allowed = true
		return view, nil
	}
	ticket, err := s.PlayTicket(userID, contentType, contentID, unitID)
	if err != nil {
		return nil, err
	}
	view.Allowed = ticket.Allowed
	view.PlayURL = ticket.PlayURL
	view.LockReason = ticket.Reason
	return view, nil
}

func (s *DefaultService) Search(q string) ([]SearchHit, error) {
	q = strings.TrimSpace(q)
	items, err := catalogrepo.NewCatalog().List("", q)
	if err != nil {
		return nil, err
	}
	out := make([]SearchHit, 0, len(items))
	for _, it := range items {
		out = append(out, SearchHit{
			ID: it.ID, Type: it.Type, Title: it.Title, Summary: it.Summary, CoverURL: it.CoverURL,
			Heat: it.Heat, ReleasedAt: it.ReleasedAt, Tags: it.Tags,
			TitleHighlight: highlight(it.Title, q), SummaryHighlight: highlight(it.Summary, q),
		})
	}
	return out, nil
}

func highlight(text, q string) string {
	if q == "" || text == "" {
		return html.EscapeString(text)
	}
	lower := strings.ToLower(text)
	ql := strings.ToLower(q)
	idx := strings.Index(lower, ql)
	if idx < 0 {
		return html.EscapeString(text)
	}
	// rune-safe approximate via byte index on lower==text length for CJK/ascii common case
	pre := html.EscapeString(text[:idx])
	mid := html.EscapeString(text[idx : idx+len(q)])
	suf := html.EscapeString(text[idx+len(q):])
	// if lengths diverge (case fold), fall back escape only
	if len(lower) != len(text) {
		return html.EscapeString(text)
	}
	return pre + "<em>" + mid + "</em>" + suf
}

func (s *DefaultService) GetSKUs() []Sku {
	st := s.store
	st.mu.RLock()
	defer st.mu.RUnlock()
	out := make([]Sku, len(st.skus))
	copy(out, st.skus)
	return out
}

func (s *DefaultService) SaveSKUs(skus []Sku) error {
	if len(skus) == 0 {
		return ErrParamInvalid
	}
	st := s.store
	st.mu.Lock()
	defer st.mu.Unlock()
	st.skus = append([]Sku(nil), skus...)
	return nil
}

func (s *DefaultService) GetCampaignConfigs() []CampaignConfig {
	st := s.store
	st.mu.RLock()
	defer st.mu.RUnlock()
	out := make([]CampaignConfig, len(st.campaigns))
	copy(out, st.campaigns)
	return out
}

func (s *DefaultService) SaveCampaignConfigs(list []CampaignConfig) error {
	st := s.store
	st.mu.Lock()
	defer st.mu.Unlock()
	st.campaigns = append([]CampaignConfig(nil), list...)
	return nil
}

func (s *DefaultService) GetHomeLayout() []HomeModule {
	st := s.store
	st.mu.RLock()
	defer st.mu.RUnlock()
	out := make([]HomeModule, len(st.homeModules))
	copy(out, st.homeModules)
	sort.Slice(out, func(i, j int) bool { return out[i].Order < out[j].Order })
	return out
}

func (s *DefaultService) SaveHomeLayout(mods []HomeModule) error {
	st := s.store
	st.mu.Lock()
	defer st.mu.Unlock()
	st.homeModules = append([]HomeModule(nil), mods...)
	return nil
}

func (s *DefaultService) GetTabs() []TabConfig {
	st := s.store
	st.mu.RLock()
	defer st.mu.RUnlock()
	out := make([]TabConfig, len(st.tabs))
	copy(out, st.tabs)
	sort.Slice(out, func(i, j int) bool { return out[i].Sort < out[j].Sort })
	return out
}

func (s *DefaultService) SaveTabs(tabs []TabConfig) error {
	st := s.store
	st.mu.Lock()
	defer st.mu.Unlock()
	st.tabs = append([]TabConfig(nil), tabs...)
	return nil
}

func (s *DefaultService) GetTaskDefs() []TaskDef {
	st := s.store
	st.mu.RLock()
	defer st.mu.RUnlock()
	out := make([]TaskDef, len(st.taskDefs))
	copy(out, st.taskDefs)
	return out
}

func (s *DefaultService) SaveTaskDefs(defs []TaskDef) error {
	st := s.store
	st.mu.Lock()
	defer st.mu.Unlock()
	st.taskDefs = append([]TaskDef(nil), defs...)
	return nil
}

func (s *DefaultService) FilterUsers(f UserFilter) []UserView {
	st := s.store
	st.mu.RLock()
	defer st.mu.RUnlock()
	now := nowMs()
	out := make([]UserView, 0)
	for _, u := range st.users {
		if u.AccountType == "guest_merged" {
			continue
		}
		if f.Channel != "" && u.Channel != f.Channel {
			continue
		}
		if f.Platform != "" && u.Platform != f.Platform {
			continue
		}
		if f.AccountType != "" && u.AccountType != f.AccountType {
			continue
		}
		coins := 0
		if w := st.wallets[u.ID]; w != nil {
			coins = w.Balance
		}
		if f.CoinMin != nil && coins < *f.CoinMin {
			continue
		}
		if f.CoinMax != nil && coins > *f.CoinMax {
			continue
		}
		vip, exp := vipLocked(st, u.ID)
		if f.IsVIP != nil && vip != *f.IsVIP {
			continue
		}
		if f.ActiveWithinDays != nil {
			window := int64(*f.ActiveWithinDays) * 24 * time.Hour.Milliseconds()
			if u.LastActiveAt == 0 || now-u.LastActiveAt > window {
				continue
			}
		}
		out = append(out, UserView{
			UserID: u.ID, Nickname: u.Nickname, AccountType: u.AccountType,
			Channel: u.Channel, Platform: u.Platform, Coins: coins,
			VIP: vip, VIPExpireAt: exp, LastActiveAt: u.LastActiveAt,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].UserID < out[j].UserID })
	return out
}
