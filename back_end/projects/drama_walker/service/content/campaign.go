package content

import "time"

// 活动窗口用本地时间。限时加赠覆盖 2026-10-01 至 2026-12-31，便于当前演示与单测命中。
var (
	flashStart = time.Date(2026, 10, 1, 0, 0, 0, 0, time.Local).UnixMilli()
	flashEnd   = time.Date(2027, 1, 1, 0, 0, 0, 0, time.Local).UnixMilli()
)

type Campaign struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Kind    string `json:"kind"`
	Desc    string `json:"desc"`
	StartMs int64  `json:"start_ms"`
	EndMs   int64  `json:"end_ms"`
	Active  bool   `json:"active"`
}

type offer struct {
	ID       string
	Label    string
	PayCents int
	Bonus    int
	Extra    int
	Days     int
}

func campaignDefs(now int64) []Campaign {
	return []Campaign{
		{
			ID: "first_recharge", Title: "首充优惠", Kind: "first_recharge",
			Desc:   "账号第一笔金币包：小档实付 ¥0.99 并加赠 20，中档实付 ¥4.99 并加赠 100，大档实付 ¥9.99 并加赠 300。只发一次。",
			Active: true,
		},
		{
			ID: "flash_coin_1200", Title: "大档限时加赠", Kind: "flash",
			Desc:    "2026-10-01 至 2026-12-31，已用过首充后再买大档另加 80 金币。与首充不同时叠加。",
			StartMs: flashStart, EndMs: flashEnd, Active: inWindow(now, flashStart, flashEnd),
		},
		{
			ID: "first_week", Title: "首周加赠", Kind: "first_week",
			Desc:   "账号第一张成功的周卡另加 3 天。",
			Active: true,
		},
	}
}

func inWindow(now, start, end int64) bool {
	if start > 0 && now < start {
		return false
	}
	if end > 0 && now >= end {
		return false
	}
	return true
}

func (s *DefaultService) CampaignList() []Campaign {
	st := s.store
	st.mu.RLock()
	defer st.mu.RUnlock()
	now := nowMs()
	if len(st.campaigns) == 0 {
		return campaignDefs(now)
	}
	out := make([]Campaign, 0, len(st.campaigns))
	for _, c := range st.campaigns {
		if !c.Enabled {
			continue
		}
		active := true
		if c.StartMs > 0 || c.EndMs > 0 {
			active = inWindow(now, c.StartMs, c.EndMs)
		}
		out = append(out, Campaign{
			ID: c.ID, Title: c.Title, Kind: c.Kind, Desc: c.Desc,
			StartMs: c.StartMs, EndMs: c.EndMs, Active: active,
		})
	}
	return out
}

func (s *DefaultService) PaywallFor(userID uint64) []Sku {
	base := s.PaywallList()
	st := s.store
	st.mu.RLock()
	defer st.mu.RUnlock()
	now := nowMs()
	out := make([]Sku, len(base))
	for i, sk := range base {
		cp := sk
		out[i] = decorateSKU(cp, resolveOfferLocked(st, userID, &cp, now))
	}
	return out
}

func decorateSKU(sk Sku, off offer) Sku {
	sk.ListPriceCents = sk.PriceCents
	sk.PayCents = off.PayCents
	sk.OfferLabel = off.Label
	sk.CampaignID = off.ID
	sk.ExtraCoins = off.Extra
	return sk
}

func resolveOfferLocked(st *memStore, userID uint64, sku *Sku, now int64) offer {
	off := offer{PayCents: sku.PriceCents}
	if sku.Kind == "coin_pack" && !st.coinPackOnce[userID] {
		off.ID = "first_recharge"
		off.Label = "首充优惠"
		off.Bonus = sku.BonusCoins
		if cut, ok := firstRechargeOff[sku.ID]; ok && sku.PriceCents > cut {
			off.PayCents = sku.PriceCents - cut
		}
		return off
	}
	if sku.ID == "coin_1200" && inWindow(now, flashStart, flashEnd) {
		off.ID = "flash_coin_1200"
		off.Label = "限时加赠 +80"
		off.Extra = 80
		return off
	}
	if sku.ID == "vip_week" && !st.vipWeekBonus[userID] {
		off.ID = "first_week"
		off.Label = "首周加赠 3 天"
		off.Days = 3
	}
	return off
}

var firstRechargeOff = map[string]int{
	"coin_100":  100,
	"coin_500":  200,
	"coin_1200": 300,
}

func findSKU(list []Sku, id string) *Sku {
	for _, sk := range list {
		if sk.ID == id {
			cp := sk
			return &cp
		}
	}
	return nil
}
