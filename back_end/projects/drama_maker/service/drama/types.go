package drama

// Project stages (pipeline).
const (
	StageIdeate     = "ideate"
	StageScript     = "script"
	StageAssets     = "assets"
	StageStoryboard = "storyboard"
	StageRender     = "render"
	StageVoice      = "voice"
	StageCompose    = "compose"
	StageQA         = "qa"
	StageDone       = "done"
)

// Shot / job status.
const (
	StatusPending   = "pending"
	StatusQueued    = "queued"
	StatusRunning   = "running"
	StatusSuccess   = "success"
	StatusFailed    = "failed"
	StatusCancelled = "cancelled"
	StatusSkipped   = "skipped"
)

var StageOrder = []string{
	StageIdeate, StageScript, StageAssets, StageStoryboard,
	StageRender, StageVoice, StageCompose, StageQA, StageDone,
}

type Project struct {
	ID            uint64             `json:"id"`
	OwnerUserID   uint64             `json:"owner_user_id"`
	Title         string             `json:"title"`
	Genre         string             `json:"genre"`
	EpisodeCount  int                `json:"episode_count"`
	SecondsPerEp  int                `json:"seconds_per_ep"`
	Stage         string             `json:"stage"`
	QueuePaused   bool               `json:"queue_paused"`
	Checklist     map[string]bool    `json:"checklist"`
	CostEstimate  float64            `json:"cost_estimate"`
	Outline       string             `json:"outline"`
	ProviderMock  bool               `json:"provider_mock"`
	DefaultVideo  string             `json:"default_video_provider"`
	Episodes      []Episode          `json:"episodes"`
	Assets        []Asset            `json:"assets"`
	Jobs          []Job              `json:"jobs"`
	CreatedAt     int64              `json:"created_at"`
	UpdatedAt     int64              `json:"updated_at"`
}

type Episode struct {
	ID         uint64 `json:"id"`
	EpNo       int    `json:"ep_no"`
	Title      string `json:"title"`
	ScriptText string `json:"script_text"`
	Status     string `json:"status"`
	Shots      []Shot `json:"shots"`
}

type Shot struct {
	ID          uint64   `json:"id"`
	ShotNo      int      `json:"shot_no"`
	DurationSec int      `json:"duration_sec"`
	Prompt      string   `json:"prompt"`
	RefAssetIDs []uint64 `json:"ref_asset_ids"`
	Provider    string   `json:"provider"`
	Status      string   `json:"status"`
	ResultURL   string   `json:"result_url"`
	Attempts    int      `json:"attempts"`
	ErrorMsg    string   `json:"error_msg"`
}

type Asset struct {
	ID      uint64 `json:"id"`
	Kind    string `json:"kind"` // character | scene
	Name    string `json:"name"`
	FileURL string `json:"file_url"`
	Meta    string `json:"meta"`
}

type Job struct {
	ID           uint64  `json:"id"`
	ShotID       uint64  `json:"shot_id"`
	Kind         string  `json:"kind"` // video | tts | compose | llm
	Provider     string  `json:"provider"`
	Status       string  `json:"status"`
	Attempts     int     `json:"attempts"`
	CostEstimate float64 `json:"cost_estimate"`
	ErrorMsg     string  `json:"error_msg"`
	StartedAt    int64   `json:"started_at"`
	FinishedAt   int64   `json:"finished_at"`
}

type StoreFile struct {
	NextProjectID uint64    `json:"next_project_id"`
	NextEpisodeID uint64    `json:"next_episode_id"`
	NextShotID    uint64    `json:"next_shot_id"`
	NextAssetID   uint64    `json:"next_asset_id"`
	NextJobID     uint64    `json:"next_job_id"`
	Projects      []Project `json:"projects"`
	MockMode      bool      `json:"mock_mode"`
	UnitCostVideo float64   `json:"unit_cost_video"`
}

type CreateProjectReq struct {
	Title        string `json:"title"`
	Genre        string `json:"genre"`
	EpisodeCount int    `json:"episode_count"`
	SecondsPerEp int    `json:"seconds_per_ep"`
}

type AdvanceReq struct {
	ID uint64 `json:"id"`
}

type QueueCtrlReq struct {
	ID uint64 `json:"id"`
}

type ScriptGenerateReq struct {
	ID uint64 `json:"id"`
}

type ScriptSaveReq struct {
	ID      uint64    `json:"id"`
	Outline string    `json:"outline"`
	Eps     []Episode `json:"episodes"`
}

type AssetUpsertReq struct {
	ProjectID uint64 `json:"project_id"`
	ID        uint64 `json:"id"`
	Kind      string `json:"kind"`
	Name      string `json:"name"`
	FileURL   string `json:"file_url"`
	Meta      string `json:"meta"`
}

type StoryboardReq struct {
	ProjectID uint64 `json:"project_id"`
	EpisodeID uint64 `json:"episode_id"` // 0 = all eps with script
}

type ShotActionReq struct {
	ProjectID uint64 `json:"project_id"`
	ShotID    uint64 `json:"shot_id"`
	Action    string `json:"action"` // retry | cancel | skip | change_provider | enqueue
	Provider  string `json:"provider"`
}

type ComposeReq struct {
	ID uint64 `json:"id"`
}

type QASubmitReq struct {
	ID        uint64          `json:"id"`
	Checklist map[string]bool `json:"checklist"`
	MarkReady bool            `json:"mark_ready"`
}

type ProviderConfigReq struct {
	MockMode      *bool    `json:"mock_mode"`
	UnitCostVideo *float64 `json:"unit_cost_video"`
}

type StageAgg struct {
	Stage  string `json:"stage"`
	Label  string `json:"label"`
	Status string `json:"status"` // idle | active | done | blocked
}

var StageLabels = map[string]string{
	StageIdeate:     "立项",
	StageScript:     "剧本",
	StageAssets:     "资产",
	StageStoryboard: "分镜",
	StageRender:     "渲染",
	StageVoice:      "配音字幕",
	StageCompose:    "合成",
	StageQA:         "质检",
	StageDone:       "完成",
}

var RequiredQAKeys = []string{"ai_label", "no_violation", "vertical_ok"}
