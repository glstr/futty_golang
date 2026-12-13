package model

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
