package model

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

type TaskDef struct {
	TaskCode    string `json:"task_code"`
	Title       string `json:"title"`
	Desc        string `json:"desc"`
	RewardType  string `json:"reward_type"` // coins|vip_days
	RewardValue int    `json:"reward_value"`
	Enabled     bool   `json:"enabled"`
}
