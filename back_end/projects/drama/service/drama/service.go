package drama

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/glstr/futty_golang/back_end/projects/common/service/svcerr"
)

type DramaService interface {
	List(owner uint64) (*ListResp, error)
	Create(owner uint64, req *CreateProjectReq) (*ProjectView, error)
	Detail(owner uint64, id uint64) (*ProjectView, error)
	Advance(owner uint64, id uint64) (*ProjectView, error)
	PauseQueue(owner uint64, id uint64) (*ProjectView, error)
	ResumeQueue(owner uint64, id uint64) (*ProjectView, error)
	GenerateScript(owner uint64, id uint64) (*ProjectView, error)
	SaveScript(owner uint64, req *ScriptSaveReq) (*ProjectView, error)
	UpsertAsset(owner uint64, req *AssetUpsertReq) (*ProjectView, error)
	Storyboard(owner uint64, req *StoryboardReq) (*ProjectView, error)
	ShotAction(owner uint64, req *ShotActionReq) (*ProjectView, error)
	Compose(owner uint64, id uint64) (*ProjectView, error)
	SubmitQA(owner uint64, req *QASubmitReq) (*ProjectView, error)
	GetProviderConfig() *ProviderConfigView
	SetProviderConfig(req *ProviderConfigReq) *ProviderConfigView
	StartWorker()
}

type ListResp struct {
	List []ProjectSummary `json:"list"`
}

type ProjectSummary struct {
	ID           uint64  `json:"id"`
	Title        string  `json:"title"`
	Genre        string  `json:"genre"`
	EpisodeCount int     `json:"episode_count"`
	Stage        string  `json:"stage"`
	StageLabel   string  `json:"stage_label"`
	CostEstimate float64 `json:"cost_estimate"`
	QueuePaused  bool    `json:"queue_paused"`
	UpdatedAt    int64   `json:"updated_at"`
}

type ProjectView struct {
	*Project
	StageBar   []StageAgg `json:"stage_bar"`
	RecentJobs []Job      `json:"recent_jobs"`
}

type ProviderConfigView struct {
	MockMode      bool    `json:"mock_mode"`
	UnitCostVideo float64 `json:"unit_cost_video"`
	Providers     []string `json:"providers"`
}

type defaultDramaService struct {
	store  *jsonStore
	once   sync.Once
	stopCh chan struct{}
}

var (
	dramaOnce sync.Once
	dramaSvc  *defaultDramaService
)

func GetDramaService() DramaService {
	dramaOnce.Do(func() {
		dramaSvc = &defaultDramaService{
			store:  newJSONStore(),
			stopCh: make(chan struct{}),
		}
	})
	return dramaSvc
}

func (s *defaultDramaService) StartWorker() {
	s.once.Do(func() {
		go s.workerLoop()
	})
}

func (s *defaultDramaService) List(owner uint64) (*ListResp, error) {
	snap := s.store.snapshot()
	out := make([]ProjectSummary, 0, len(snap.Projects))
	for i := len(snap.Projects) - 1; i >= 0; i-- {
		p := snap.Projects[i]
		if owner != 0 && p.OwnerUserID != 0 && p.OwnerUserID != owner {
			continue
		}
		out = append(out, ProjectSummary{
			ID: p.ID, Title: p.Title, Genre: p.Genre, EpisodeCount: p.EpisodeCount,
			Stage: p.Stage, StageLabel: StageLabels[p.Stage], CostEstimate: p.CostEstimate,
			QueuePaused: p.QueuePaused, UpdatedAt: p.UpdatedAt,
		})
	}
	return &ListResp{List: out}, nil
}

func (s *defaultDramaService) Create(owner uint64, req *CreateProjectReq) (*ProjectView, error) {
	if req == nil || strings.TrimSpace(req.Title) == "" {
		return nil, svcerr.ErrParamInvalid
	}
	epCount := req.EpisodeCount
	if epCount <= 0 {
		epCount = 3
	}
	sec := req.SecondsPerEp
	if sec <= 0 {
		sec = 75
	}
	genre := strings.TrimSpace(req.Genre)
	if genre == "" {
		genre = "都市逆袭"
	}
	now := time.Now().Unix()
	var created Project
	err := s.store.withLock(func() error {
		id := s.store.data.NextProjectID
		s.store.data.NextProjectID++
		created = Project{
			ID: id, OwnerUserID: owner, Title: strings.TrimSpace(req.Title), Genre: genre,
			EpisodeCount: epCount, SecondsPerEp: sec, Stage: StageIdeate,
			Checklist: map[string]bool{}, ProviderMock: s.store.data.MockMode,
			DefaultVideo: "mock", CreatedAt: now, UpdatedAt: now,
		}
		s.store.data.Projects = append(s.store.data.Projects, created)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.viewOf(&created), nil
}

func (s *defaultDramaService) Detail(owner uint64, id uint64) (*ProjectView, error) {
	p, err := s.getProject(owner, id)
	if err != nil {
		return nil, err
	}
	return s.viewOf(p), nil
}

func (s *defaultDramaService) Advance(owner uint64, id uint64) (*ProjectView, error) {
	var out *Project
	err := s.store.withLock(func() error {
		p, idx, e := s.findUnlocked(owner, id)
		if e != nil {
			return e
		}
		next, ae := canAdvance(p)
		if ae != nil {
			return ae
		}
		p.Stage = next
		p.UpdatedAt = time.Now().Unix()
		s.store.data.Projects[idx] = *p
		out = p
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.viewOf(out), nil
}

func canAdvance(p *Project) (string, error) {
	switch p.Stage {
	case StageIdeate:
		if strings.TrimSpace(p.Title) == "" || p.EpisodeCount <= 0 {
			return "", fmt.Errorf("%w: 立项信息不完整", svcerr.ErrParamInvalid)
		}
		return StageScript, nil
	case StageScript:
		ok := false
		for _, ep := range p.Episodes {
			if strings.TrimSpace(ep.ScriptText) != "" {
				ok = true
				break
			}
		}
		if !ok {
			return "", fmt.Errorf("%w: 至少一集需要剧本正文", svcerr.ErrParamInvalid)
		}
		return StageAssets, nil
	case StageAssets:
		if len(p.Assets) == 0 {
			return "", fmt.Errorf("%w: 至少需要一个角色/场景资产", svcerr.ErrParamInvalid)
		}
		return StageStoryboard, nil
	case StageStoryboard:
		shotN := 0
		for _, ep := range p.Episodes {
			shotN += len(ep.Shots)
		}
		if shotN == 0 {
			return "", fmt.Errorf("%w: 请先拆分镜头", svcerr.ErrParamInvalid)
		}
		return StageRender, nil
	case StageRender:
		if !renderReady(p) {
			return "", fmt.Errorf("%w: 仍有镜头未完成（success/skipped）", svcerr.ErrParamInvalid)
		}
		return StageVoice, nil
	case StageVoice:
		return StageCompose, nil
	case StageCompose:
		return StageQA, nil
	case StageQA:
		for _, k := range RequiredQAKeys {
			if !p.Checklist[k] {
				return "", fmt.Errorf("%w: 质检清单未全部勾选", svcerr.ErrParamInvalid)
			}
		}
		return StageDone, nil
	case StageDone:
		return "", fmt.Errorf("%w: 已完成", svcerr.ErrParamInvalid)
	default:
		return "", svcerr.ErrParamInvalid
	}
}

func renderReady(p *Project) bool {
	has := false
	for _, ep := range p.Episodes {
		for _, sh := range ep.Shots {
			has = true
			if sh.Status != StatusSuccess && sh.Status != StatusSkipped {
				return false
			}
		}
	}
	return has
}

func (s *defaultDramaService) PauseQueue(owner uint64, id uint64) (*ProjectView, error) {
	return s.setPaused(owner, id, true)
}

func (s *defaultDramaService) ResumeQueue(owner uint64, id uint64) (*ProjectView, error) {
	return s.setPaused(owner, id, false)
}

func (s *defaultDramaService) setPaused(owner uint64, id uint64, paused bool) (*ProjectView, error) {
	var out *Project
	err := s.store.withLock(func() error {
		p, idx, e := s.findUnlocked(owner, id)
		if e != nil {
			return e
		}
		p.QueuePaused = paused
		p.UpdatedAt = time.Now().Unix()
		s.store.data.Projects[idx] = *p
		out = p
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.viewOf(out), nil
}

func (s *defaultDramaService) GenerateScript(owner uint64, id uint64) (*ProjectView, error) {
	var out *Project
	err := s.store.withLock(func() error {
		p, idx, e := s.findUnlocked(owner, id)
		if e != nil {
			return e
		}
		outline, eps := MockGenerateScript(p)
		for i := range eps {
			eps[i].ID = s.store.data.NextEpisodeID
			s.store.data.NextEpisodeID++
		}
		p.Outline = outline
		p.Episodes = eps
		if p.Stage == StageIdeate {
			p.Stage = StageScript
		}
		p.UpdatedAt = time.Now().Unix()
		s.store.data.Projects[idx] = *p
		out = p
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.viewOf(out), nil
}

func (s *defaultDramaService) SaveScript(owner uint64, req *ScriptSaveReq) (*ProjectView, error) {
	if req == nil || req.ID == 0 {
		return nil, svcerr.ErrParamInvalid
	}
	var out *Project
	err := s.store.withLock(func() error {
		p, idx, e := s.findUnlocked(owner, req.ID)
		if e != nil {
			return e
		}
		p.Outline = req.Outline
		if len(req.Eps) > 0 {
			// preserve shot/ids where possible by ep_no
			byNo := map[int]Episode{}
			for _, ep := range p.Episodes {
				byNo[ep.EpNo] = ep
			}
			merged := make([]Episode, 0, len(req.Eps))
			for _, ep := range req.Eps {
				old, ok := byNo[ep.EpNo]
				if ok {
					ep.ID = old.ID
					ep.Shots = old.Shots
				} else if ep.ID == 0 {
					ep.ID = s.store.data.NextEpisodeID
					s.store.data.NextEpisodeID++
				}
				merged = append(merged, ep)
			}
			p.Episodes = merged
		}
		p.UpdatedAt = time.Now().Unix()
		s.store.data.Projects[idx] = *p
		out = p
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.viewOf(out), nil
}

func (s *defaultDramaService) UpsertAsset(owner uint64, req *AssetUpsertReq) (*ProjectView, error) {
	if req == nil || req.ProjectID == 0 || strings.TrimSpace(req.Name) == "" {
		return nil, svcerr.ErrParamInvalid
	}
	kind := req.Kind
	if kind == "" {
		kind = "character"
	}
	var out *Project
	err := s.store.withLock(func() error {
		p, idx, e := s.findUnlocked(owner, req.ProjectID)
		if e != nil {
			return e
		}
		url := req.FileURL
		if url == "" {
			url = fmt.Sprintf("mock://drama/asset/%s.png", strings.ReplaceAll(req.Name, " ", "_"))
		}
		found := false
		for i := range p.Assets {
			if req.ID != 0 && p.Assets[i].ID == req.ID {
				p.Assets[i].Kind = kind
				p.Assets[i].Name = req.Name
				p.Assets[i].FileURL = url
				p.Assets[i].Meta = req.Meta
				found = true
				break
			}
		}
		if !found {
			aid := s.store.data.NextAssetID
			s.store.data.NextAssetID++
			p.Assets = append(p.Assets, Asset{ID: aid, Kind: kind, Name: req.Name, FileURL: url, Meta: req.Meta})
		}
		if p.Stage == StageScript {
			p.Stage = StageAssets
		}
		p.UpdatedAt = time.Now().Unix()
		s.store.data.Projects[idx] = *p
		out = p
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.viewOf(out), nil
}

func (s *defaultDramaService) Storyboard(owner uint64, req *StoryboardReq) (*ProjectView, error) {
	if req == nil || req.ProjectID == 0 {
		return nil, svcerr.ErrParamInvalid
	}
	var out *Project
	err := s.store.withLock(func() error {
		p, idx, e := s.findUnlocked(owner, req.ProjectID)
		if e != nil {
			return e
		}
		prov := p.DefaultVideo
		if prov == "" {
			prov = "mock"
		}
		for i := range p.Episodes {
			ep := &p.Episodes[i]
			if req.EpisodeID != 0 && ep.ID != req.EpisodeID {
				continue
			}
			if strings.TrimSpace(ep.ScriptText) == "" {
				continue
			}
			shots := MockSplitShots(ep, prov)
			for j := range shots {
				shots[j].ID = s.store.data.NextShotID
				s.store.data.NextShotID++
				if len(p.Assets) > 0 {
					shots[j].RefAssetIDs = []uint64{p.Assets[0].ID}
				}
			}
			ep.Shots = shots
			ep.Status = StatusPending
		}
		if stageIndex(p.Stage) < stageIndex(StageStoryboard) {
			p.Stage = StageStoryboard
		}
		p.UpdatedAt = time.Now().Unix()
		s.store.data.Projects[idx] = *p
		out = p
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.viewOf(out), nil
}

func (s *defaultDramaService) ShotAction(owner uint64, req *ShotActionReq) (*ProjectView, error) {
	if req == nil || req.ProjectID == 0 || req.ShotID == 0 || req.Action == "" {
		return nil, svcerr.ErrParamInvalid
	}
	var out *Project
	err := s.store.withLock(func() error {
		p, idx, e := s.findUnlocked(owner, req.ProjectID)
		if e != nil {
			return e
		}
		sh, epIdx, shIdx, ok := findShot(p, req.ShotID)
		if !ok {
			return svcerr.ErrNotFound
		}
		switch req.Action {
		case "enqueue":
			sh.Status = StatusQueued
			sh.ErrorMsg = ""
			s.enqueueJobUnlocked(p, sh, "video")
			if stageIndex(p.Stage) < stageIndex(StageRender) {
				p.Stage = StageRender
			}
		case "retry":
			sh.Status = StatusQueued
			sh.Attempts++
			sh.ErrorMsg = ""
			sh.ResultURL = ""
			s.enqueueJobUnlocked(p, sh, "video")
		case "cancel":
			if sh.Status == StatusQueued || sh.Status == StatusRunning || sh.Status == StatusPending {
				sh.Status = StatusCancelled
			}
			s.cancelJobsForShot(p, sh.ID)
		case "skip":
			sh.Status = StatusSkipped
			sh.ErrorMsg = ""
		case "change_provider":
			if strings.TrimSpace(req.Provider) == "" {
				return svcerr.ErrParamInvalid
			}
			sh.Provider = req.Provider
			sh.Status = StatusQueued
			sh.Attempts++
			sh.ErrorMsg = ""
			s.enqueueJobUnlocked(p, sh, "video")
		default:
			return svcerr.ErrParamInvalid
		}
		p.Episodes[epIdx].Shots[shIdx] = *sh
		p.UpdatedAt = time.Now().Unix()
		s.store.data.Projects[idx] = *p
		out = p
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.viewOf(out), nil
}

func (s *defaultDramaService) enqueueJobUnlocked(p *Project, sh *Shot, kind string) {
	jid := s.store.data.NextJobID
	s.store.data.NextJobID++
	cost := s.store.data.UnitCostVideo
	p.Jobs = append(p.Jobs, Job{
		ID: jid, ShotID: sh.ID, Kind: kind, Provider: sh.Provider,
		Status: StatusQueued, Attempts: sh.Attempts, CostEstimate: cost,
	})
}

func (s *defaultDramaService) cancelJobsForShot(p *Project, shotID uint64) {
	for i := range p.Jobs {
		if p.Jobs[i].ShotID == shotID && (p.Jobs[i].Status == StatusQueued || p.Jobs[i].Status == StatusPending) {
			p.Jobs[i].Status = StatusCancelled
		}
	}
}

func (s *defaultDramaService) Compose(owner uint64, id uint64) (*ProjectView, error) {
	var out *Project
	err := s.store.withLock(func() error {
		p, idx, e := s.findUnlocked(owner, id)
		if e != nil {
			return e
		}
		// voice placeholder + compose pack
		_ = MockTTSDone(p)
		pack := MockComposePack(p)
		jid := s.store.data.NextJobID
		s.store.data.NextJobID++
		now := time.Now().Unix()
		p.Jobs = append(p.Jobs, Job{
			ID: jid, Kind: "compose", Provider: "mock", Status: StatusSuccess,
			CostEstimate: 0, StartedAt: now, FinishedAt: now, ErrorMsg: pack,
		})
		if stageIndex(p.Stage) < stageIndex(StageCompose) {
			p.Stage = StageCompose
		}
		// auto move to QA after compose for MVP
		p.Stage = StageQA
		p.UpdatedAt = now
		s.store.data.Projects[idx] = *p
		out = p
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.viewOf(out), nil
}

func (s *defaultDramaService) SubmitQA(owner uint64, req *QASubmitReq) (*ProjectView, error) {
	if req == nil || req.ID == 0 {
		return nil, svcerr.ErrParamInvalid
	}
	var out *Project
	err := s.store.withLock(func() error {
		p, idx, e := s.findUnlocked(owner, req.ID)
		if e != nil {
			return e
		}
		if p.Checklist == nil {
			p.Checklist = map[string]bool{}
		}
		for k, v := range req.Checklist {
			p.Checklist[k] = v
		}
		if req.MarkReady {
			for _, k := range RequiredQAKeys {
				if !p.Checklist[k] {
					return fmt.Errorf("%w: 质检清单未全部勾选", svcerr.ErrParamInvalid)
				}
			}
			p.Stage = StageDone
		} else if p.Stage != StageDone {
			p.Stage = StageQA
		}
		p.UpdatedAt = time.Now().Unix()
		s.store.data.Projects[idx] = *p
		out = p
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.viewOf(out), nil
}

func (s *defaultDramaService) GetProviderConfig() *ProviderConfigView {
	snap := s.store.snapshot()
	return &ProviderConfigView{
		MockMode: snap.MockMode, UnitCostVideo: snap.UnitCostVideo,
		Providers: []string{"mock", "kling", "jimeng", "vidu"},
	}
}

func (s *defaultDramaService) SetProviderConfig(req *ProviderConfigReq) *ProviderConfigView {
	_ = s.store.withLock(func() error {
		if req.MockMode != nil {
			s.store.data.MockMode = *req.MockMode
		}
		if req.UnitCostVideo != nil {
			s.store.data.UnitCostVideo = *req.UnitCostVideo
		}
		return nil
	})
	return s.GetProviderConfig()
}

func (s *defaultDramaService) getProject(owner, id uint64) (*Project, error) {
	snap := s.store.snapshot()
	for i := range snap.Projects {
		p := &snap.Projects[i]
		if p.ID != id {
			continue
		}
		if owner != 0 && p.OwnerUserID != 0 && p.OwnerUserID != owner {
			return nil, svcerr.ErrPermissionDenied
		}
		return p, nil
	}
	return nil, svcerr.ErrNotFound
}

func (s *defaultDramaService) findUnlocked(owner, id uint64) (*Project, int, error) {
	for i := range s.store.data.Projects {
		p := &s.store.data.Projects[i]
		if p.ID != id {
			continue
		}
		if owner != 0 && p.OwnerUserID != 0 && p.OwnerUserID != owner {
			return nil, -1, svcerr.ErrPermissionDenied
		}
		cp := *p
		return &cp, i, nil
	}
	return nil, -1, svcerr.ErrNotFound
}

func findShot(p *Project, shotID uint64) (*Shot, int, int, bool) {
	for ei := range p.Episodes {
		for si := range p.Episodes[ei].Shots {
			if p.Episodes[ei].Shots[si].ID == shotID {
				sh := p.Episodes[ei].Shots[si]
				return &sh, ei, si, true
			}
		}
	}
	return nil, -1, -1, false
}

func stageIndex(st string) int {
	for i, s := range StageOrder {
		if s == st {
			return i
		}
	}
	return -1
}

func (s *defaultDramaService) viewOf(p *Project) *ProjectView {
	if p == nil {
		return nil
	}
	bar := buildStageBar(p)
	recent := p.Jobs
	if len(recent) > 20 {
		recent = recent[len(recent)-20:]
	}
	// reverse copy for UI
	rj := make([]Job, len(recent))
	for i := range recent {
		rj[len(recent)-1-i] = recent[i]
	}
	cp := *p
	return &ProjectView{Project: &cp, StageBar: bar, RecentJobs: rj}
}

func buildStageBar(p *Project) []StageAgg {
	cur := stageIndex(p.Stage)
	out := make([]StageAgg, 0, len(StageOrder))
	for i, st := range StageOrder {
		status := "idle"
		if i < cur {
			status = "done"
		} else if i == cur {
			status = "active"
			if st == StageRender && p.QueuePaused {
				status = "blocked"
			}
		}
		out = append(out, StageAgg{Stage: st, Label: StageLabels[st], Status: status})
	}
	return out
}
