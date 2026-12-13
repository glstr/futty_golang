package model

type Chapter struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	Access    string `json:"access,omitempty"` // free | coin | vip
	CoinPrice int    `json:"coin_price,omitempty"`
}

type ComicPage struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	ImageURL  string `json:"image_url"`
	Access    string `json:"access,omitempty"`
	CoinPrice int    `json:"coin_price,omitempty"`
}

type Episode struct {
	ID          string      `json:"id"`
	Title       string      `json:"title"`
	PlayURL     string      `json:"play_url,omitempty"`
	Access      string      `json:"access,omitempty"`
	CoinPrice   int         `json:"coin_price,omitempty"`
	DurationSec int         `json:"duration_sec,omitempty"`
	Pages       []ComicPage `json:"pages,omitempty"`
}

type Item struct {
	ID           string      `json:"id"`
	Type         string      `json:"type"`            // video | novel | comic
	Genre        string      `json:"genre,omitempty"` // short_drama | short | long | series
	Heat         int         `json:"heat,omitempty"`
	Title        string      `json:"title"`
	CoverURL     string      `json:"cover_url"`
	Summary      string      `json:"summary"`
	DurationSec  int         `json:"duration_sec,omitempty"`
	PlayURL      string      `json:"play_url,omitempty"`
	Access       string      `json:"access,omitempty"`
	CoinPrice    int         `json:"coin_price,omitempty"`
	Tags         []string    `json:"tags,omitempty"`
	ReleasedAt   string      `json:"released_at,omitempty"`
	Chapters     []Chapter   `json:"chapters,omitempty"`
	ChapterCount int         `json:"chapter_count,omitempty"`
	Pages        []ComicPage `json:"pages,omitempty"`
	PageCount    int         `json:"page_count,omitempty"`
	Episodes     []Episode   `json:"episodes,omitempty"`
	EpisodeCount int         `json:"episode_count,omitempty"`
	FreeCount    int         `json:"free_count,omitempty"`
}
