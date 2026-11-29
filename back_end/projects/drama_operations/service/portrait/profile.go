package portrait

import (
	"time"

	"github.com/glstr/futty_golang/back_end/projects/drama_operations/repo/portrait"
)

var shanghai *time.Location

func init() {
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		loc = time.FixedZone("CST", 8*3600)
	}
	shanghai = loc
}

const (
	LifeNew    = "新客"
	LifeLost   = "流失"
	LifeSilent = "沉默"
	LifeActive = "活跃"

	PayVip  = "会员"
	PayCoin = "金币用户"
	PayFree = "未付费"

	InterestNone  = "未形成兴趣"
	UnlockAd      = "广告解锁"
	UnlockPay     = "付费解锁"
	UnlockFree    = "只看免费"
	SlotUnknown   = "未知"
	SlotMorning   = "清晨"
	SlotAfternoon = "午后"
	SlotEvening   = "晚间"
	SlotNight     = "深夜"
)

type Tags struct {
	Lifecycle   string `json:"lifecycle"`
	PayStatus   string `json:"pay_status"`
	Interest    string `json:"interest"`
	UnlockHabit string `json:"unlock_habit"`
	ActiveSlot  string `json:"active_slot"`
}

func dayStart(t time.Time) time.Time {
	t = t.In(shanghai)
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, shanghai)
}

func daysAgo(now, then time.Time) int {
	return int(dayStart(now).Sub(dayStart(then)).Hours() / 24)
}

func buildTags(u portrait.User, events []portrait.Event, now time.Time) Tags {
	var lastOpen time.Time
	hasOpen := false
	payCoin, subscribe, adUnlock := 0, 0, 0
	genreCount := map[string]int{}
	lastPlay := map[string]time.Time{}
	slotCount := map[string]int{}
	var latestInSlot = map[string]time.Time{}

	for _, e := range events {
		at := time.UnixMilli(e.At).In(shanghai)
		slot := slotOf(at)
		slotCount[slot]++
		if prev, ok := latestInSlot[slot]; !ok || at.After(prev) {
			latestInSlot[slot] = at
		}
		switch e.Type {
		case "open":
			if !hasOpen || at.After(lastOpen) {
				lastOpen = at
				hasOpen = true
			}
		case "pay_coin":
			payCoin++
		case "subscribe":
			subscribe++
		case "ad_unlock":
			adUnlock++
		case "play":
			if e.Genre == "" {
				continue
			}
			genreCount[e.Genre]++
			if prev, ok := lastPlay[e.Genre]; !ok || at.After(prev) {
				lastPlay[e.Genre] = at
			}
		}
	}

	reg := time.UnixMilli(u.RegisteredAt)
	var life string
	switch {
	case daysAgo(now, reg) <= 3:
		life = LifeNew
	case !hasOpen || daysAgo(now, lastOpen) > 14:
		life = LifeLost
	case daysAgo(now, lastOpen) > 3:
		life = LifeSilent
	default:
		life = LifeActive
	}

	pay := PayFree
	switch {
	case subscribe > 0:
		pay = PayVip
	case payCoin > 0:
		pay = PayCoin
	}

	interest := InterestNone
	best := 0
	var bestAt time.Time
	for g, n := range genreCount {
		at := lastPlay[g]
		if n > best || (n == best && at.After(bestAt)) {
			best = n
			bestAt = at
			interest = g
		}
	}

	unlock := UnlockFree
	switch {
	case adUnlock > payCoin+subscribe:
		unlock = UnlockAd
	case payCoin+subscribe > 0:
		unlock = UnlockPay
	}

	slot := SlotUnknown
	if len(events) > 0 {
		top := 0
		var tied []string
		for name, n := range slotCount {
			if n > top {
				top = n
				tied = []string{name}
			} else if n == top {
				tied = append(tied, name)
			}
		}
		slot = tied[0]
		latest := latestInSlot[slot]
		for _, name := range tied[1:] {
			if latestInSlot[name].After(latest) {
				slot = name
				latest = latestInSlot[name]
			}
		}
	}

	return Tags{
		Lifecycle:   life,
		PayStatus:   pay,
		Interest:    interest,
		UnlockHabit: unlock,
		ActiveSlot:  slot,
	}
}

func slotOf(t time.Time) string {
	h := t.In(shanghai).Hour()
	switch {
	case h >= 5 && h <= 11:
		return SlotMorning
	case h >= 12 && h <= 17:
		return SlotAfternoon
	case h >= 18 && h <= 22:
		return SlotEvening
	default:
		return SlotNight
	}
}

func matchSegment(u portrait.User, tags Tags, seg portrait.Segment) bool {
	if seg.Lifecycle != "" && seg.Lifecycle != tags.Lifecycle {
		return false
	}
	if seg.PayStatus != "" && seg.PayStatus != tags.PayStatus {
		return false
	}
	if seg.Interest != "" && seg.Interest != tags.Interest {
		return false
	}
	if seg.Language != "" && seg.Language != u.Language {
		return false
	}
	if seg.City != "" && seg.City != u.City {
		return false
	}
	return true
}
