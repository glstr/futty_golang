package model

type Sku struct {
	ID             string `json:"id"`
	Kind           string `json:"kind"`
	Title          string `json:"title"`
	PriceCents     int    `json:"price_cents"`
	Coins          int    `json:"coins,omitempty"`
	VIPDays        int    `json:"vip_days,omitempty"`
	BonusCoins     int    `json:"bonus_coins,omitempty"`
	Desc           string `json:"desc"`
	Enabled        *bool  `json:"enabled,omitempty"`
	Sort           int    `json:"sort,omitempty"`
	ListPriceCents int    `json:"list_price_cents,omitempty"`
	PayCents       int    `json:"pay_cents,omitempty"`
	OfferLabel     string `json:"offer_label,omitempty"`
	CampaignID     string `json:"campaign_id,omitempty"`
	ExtraCoins     int    `json:"extra_coins,omitempty"`
}
