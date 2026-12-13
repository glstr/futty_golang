package model

// Memory* 是推荐库的文件存储对象。业务侧的 Item、Event 在 service 中定义，读写时转换。

type MemoryUser struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Hidden bool   `json:"hidden"`
}

type MemoryItem struct {
	ID       string   `json:"id"`
	Title    string   `json:"title"`
	Category string   `json:"category"`
	Tags     []string `json:"tags"`
	Online   bool     `json:"online"`
	ListedAt int64    `json:"listed_at"`
}

type MemoryEvent struct {
	ID       int64  `json:"id"`
	UserID   string `json:"user_id"`
	ItemID   string `json:"item_id"`
	Type     string `json:"type"`
	Scene    string `json:"scene"`
	Position int    `json:"position"`
	Channel  string `json:"channel"`
	At       int64  `json:"at"`
}

type MemoryWeights struct {
	Hot     float64 `json:"hot"`
	Latest  float64 `json:"latest"`
	Content float64 `json:"content"`
	CF      float64 `json:"cf"`
}

type MemoryPin struct {
	ItemID   string `json:"item_id"`
	Position int    `json:"position"`
}

type MemoryDB struct {
	NextID    int64         `json:"next_id"`
	NextEvent int64         `json:"next_event"`
	Seeded    bool          `json:"seeded"`
	Users     []MemoryUser  `json:"users"`
	Items     []MemoryItem  `json:"items"`
	Events    []MemoryEvent `json:"events"`
	Weights   MemoryWeights `json:"weights"`
	Pins      []MemoryPin   `json:"pins"`
	Blacklist []string      `json:"blacklist"`
}
