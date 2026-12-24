package model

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
	AvatarURL    string `json:"avatar_url"`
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
