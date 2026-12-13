package model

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
