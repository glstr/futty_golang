package abtest

import (
	"encoding/json"
	"strings"
	"sync"

	"github.com/glstr/futty_golang/back_end/infra/global"
	data "github.com/glstr/futty_golang/back_end/projects/data-display/repo/abtest"
	"github.com/glstr/futty_golang/back_end/projects/common/service/svcerr"
)

type ExperimentView struct {
	ID             uint64            `json:"id"`
	ExperimentKey  string            `json:"experiment_key"`
	Name           string            `json:"name"`
	LayerKey       string            `json:"layer_key"`
	TrafficPercent uint32            `json:"traffic_percent"`
	Status         string            `json:"status"`
	Versions       []Variant         `json:"versions"`
	Audience       map[string]string `json:"audience"`
	CreatedAt      uint64            `json:"created_at"`
	UpdatedAt      uint64            `json:"updated_at"`
}

type LayerView struct {
	ID          uint64 `json:"id"`
	LayerKey    string `json:"layer_key"`
	Name        string `json:"name"`
	Salt        string `json:"salt"`
	Description string `json:"description"`
	CreatedAt   uint64 `json:"created_at"`
	UpdatedAt   uint64 `json:"updated_at"`
}

type WhitelistView struct {
	ID            uint64 `json:"id"`
	ExperimentKey string `json:"experiment_key"`
	DecisionID    string `json:"decision_id"`
	VariantKey    string `json:"variant_key"`
	CreatedAt     uint64 `json:"created_at"`
}

type Assignment struct {
	ExperimentKey string         `json:"experiment_key"`
	VariantKey    string         `json:"variant_key"`
	Params        map[string]any `json:"params"`
	FromWhitelist bool           `json:"from_whitelist"`
	LayerKey      string         `json:"layer_key"`
}

type AssignReq struct {
	DecisionID     string            `json:"decision_id"`
	Attrs          map[string]string `json:"attrs"`
	ExperimentKeys []string          `json:"experiment_keys"`
	AutoExpose     bool              `json:"auto_expose"`
}

type AssignResp struct {
	DecisionID  string        `json:"decision_id"`
	Assignments []Assignment  `json:"assignments"`
}

type TrackReq struct {
	DecisionID    string `json:"decision_id"`
	ExperimentKey string `json:"experiment_key"`
	VariantKey    string `json:"variant_key"`
	EventType     string `json:"event_type"`
	MetricKey     string `json:"metric_key"`
	Value         int64  `json:"value"`
}

type VariantReport struct {
	VariantKey string             `json:"variant_key"`
	Exposures  int64              `json:"exposures"`
	Metrics    map[string]int64   `json:"metrics"`
	Conversion map[string]float64 `json:"conversion"`
}

type ReportResp struct {
	ExperimentKey string          `json:"experiment_key"`
	Variants      []VariantReport `json:"variants"`
	Note          string          `json:"note"`
}

type OKResp struct {
	Success bool   `json:"success"`
	ID      uint64 `json:"id,omitempty"`
	Message string `json:"message,omitempty"`
}

type SaveLayerReq struct {
	ID          uint64 `json:"id"`
	LayerKey    string `json:"layer_key"`
	Name        string `json:"name"`
	Salt        string `json:"salt"`
	Description string `json:"description"`
}

type SaveExperimentReq struct {
	ExperimentKey  string            `json:"experiment_key"`
	Name           string            `json:"name"`
	LayerKey       string            `json:"layer_key"`
	TrafficPercent uint32            `json:"traffic_percent"`
	Status         string            `json:"status"`
	Versions       []Variant         `json:"versions"`
	Audience       map[string]string `json:"audience"`
}

type StatusReq struct {
	Key    string `json:"key"`
	Status string `json:"status"`
}

type KeyReq struct {
	Key string `json:"key"`
}

type WhitelistReq struct {
	ExperimentKey string `json:"experiment_key"`
	DecisionID    string `json:"decision_id"`
	VariantKey    string `json:"variant_key"`
}

type Service interface {
	InitSchema() error
	Seed() (*OKResp, error)

	ListLayers() ([]*LayerView, error)
	SaveLayer(req *SaveLayerReq) (*OKResp, error)
	DeleteLayer(key string) (*OKResp, error)

	ListExperiments(layerKey string) ([]*ExperimentView, error)
	DetailExperiment(key string) (*ExperimentView, error)
	SaveExperiment(req *SaveExperimentReq) (*OKResp, error)
	SetStatus(req *StatusReq) (*OKResp, error)
	DeleteExperiment(key string) (*OKResp, error)

	ListWhitelist(experimentKey string) ([]*WhitelistView, error)
	SaveWhitelist(req *WhitelistReq) (*OKResp, error)
	DeleteWhitelist(experimentKey, decisionID string) (*OKResp, error)

	Assign(req *AssignReq) (*AssignResp, error)
	Track(req *TrackReq) (*OKResp, error)
	Report(experimentKey string) (*ReportResp, error)
}

type DefaultService struct {
	repo data.Repo
}

var (
	once sync.Once
	svc  Service
)

func GetService() Service {
	once.Do(func() {
		svc = &DefaultService{repo: data.NewSqlRepo(global.GCliResource.SqlDB)}
	})
	return svc
}

// NewServiceForTest wires an in-memory or injected repo.
func NewServiceForTest(repo data.Repo) *DefaultService {
	return &DefaultService{repo: repo}
}

func (s *DefaultService) InitSchema() error {
	if s == nil || s.repo == nil {
		return nil
	}
	return s.repo.CreateTable()
}

func (s *DefaultService) ListLayers() ([]*LayerView, error) {
	list, err := s.repo.ListLayers()
	if err != nil {
		return nil, err
	}
	out := make([]*LayerView, 0, len(list))
	for _, l := range list {
		out = append(out, &LayerView{
			ID: l.ID, LayerKey: l.LayerKey, Name: l.Name, Salt: l.Salt,
			Description: l.Description, CreatedAt: l.CreatedAt, UpdatedAt: l.UpdatedAt,
		})
	}
	return out, nil
}

func (s *DefaultService) SaveLayer(req *SaveLayerReq) (*OKResp, error) {
	if req == nil {
		return nil, svcerr.PayParam("参数为空")
	}
	key := strings.TrimSpace(req.LayerKey)
	name := strings.TrimSpace(req.Name)
	salt := strings.TrimSpace(req.Salt)
	if key == "" || name == "" {
		return nil, svcerr.PayParam("层 key 与名称必填")
	}
	old, err := s.repo.GetLayer(key)
	if err != nil {
		return nil, err
	}
	if old == nil {
		if salt == "" {
			return nil, svcerr.PayParam("新建层必须填写 salt")
		}
		id, err := s.repo.InsertLayer(&data.Layer{
			LayerKey: key, Name: name, Salt: salt, Description: strings.TrimSpace(req.Description),
		})
		if err != nil {
			return nil, err
		}
		return &OKResp{Success: true, ID: id}, nil
	}
	old.Name = name
	old.Description = strings.TrimSpace(req.Description)
	if err := s.repo.UpdateLayer(old); err != nil {
		return nil, err
	}
	return &OKResp{Success: true, ID: old.ID}, nil
}

func (s *DefaultService) DeleteLayer(key string) (*OKResp, error) {
	key = strings.TrimSpace(key)
	if key == "" {
		return nil, svcerr.PayParam("layer_key 必填")
	}
	n, err := s.repo.CountExperimentsInLayer(key)
	if err != nil {
		return nil, err
	}
	if n > 0 {
		return nil, svcerr.PayParam("层下仍有实验，不能删除")
	}
	if err := s.repo.SoftDeleteLayer(key); err != nil {
		return nil, err
	}
	return &OKResp{Success: true}, nil
}

func toView(e *data.Experiment) (*ExperimentView, error) {
	vs, err := parseVariants(e.VersionsJSON)
	if err != nil {
		return nil, svcerr.PayParam("versions_json 无效")
	}
	aud, err := parseAudience(e.AudienceJSON)
	if err != nil {
		return nil, svcerr.PayParam("audience_json 无效")
	}
	return &ExperimentView{
		ID: e.ID, ExperimentKey: e.ExperimentKey, Name: e.Name, LayerKey: e.LayerKey,
		TrafficPercent: e.TrafficPercent, Status: e.ExpStatus, Versions: vs, Audience: aud,
		CreatedAt: e.CreatedAt, UpdatedAt: e.UpdatedAt,
	}, nil
}

func (s *DefaultService) ListExperiments(layerKey string) ([]*ExperimentView, error) {
	list, err := s.repo.ListExperiments(layerKey)
	if err != nil {
		return nil, err
	}
	out := make([]*ExperimentView, 0, len(list))
	for _, e := range list {
		v, err := toView(e)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, nil
}

func (s *DefaultService) DetailExperiment(key string) (*ExperimentView, error) {
	e, err := s.repo.GetExperiment(strings.TrimSpace(key))
	if err != nil {
		return nil, err
	}
	if e == nil {
		return nil, svcerr.PayParam("实验不存在")
	}
	return toView(e)
}

func validateVersions(vs []Variant) error {
	if len(vs) < 2 {
		return svcerr.PayParam("至少两个版本（含对照）")
	}
	var hasControl bool
	var weightSum uint32
	seen := map[string]bool{}
	for _, v := range vs {
		k := strings.TrimSpace(v.Key)
		if k == "" {
			return svcerr.PayParam("版本 key 不能为空")
		}
		if seen[k] {
			return svcerr.PayParam("版本 key 重复")
		}
		seen[k] = true
		if v.IsControl {
			hasControl = true
		}
		weightSum += v.Weight
	}
	if !hasControl {
		return svcerr.PayParam("需要至少一个对照版本")
	}
	if weightSum == 0 {
		return svcerr.PayParam("版本权重之和必须大于 0")
	}
	return nil
}

func allowedStatus(from, to string) bool {
	if from == to {
		return true
	}
	m := map[string][]string{
		"draft":   {"debug", "running"},
		"debug":   {"running", "draft", "ended"},
		"running": {"paused", "ended"},
		"paused":  {"running", "ended"},
		"ended":   {},
	}
	for _, x := range m[from] {
		if x == to {
			return true
		}
	}
	return false
}

func (s *DefaultService) SaveExperiment(req *SaveExperimentReq) (*OKResp, error) {
	if req == nil {
		return nil, svcerr.PayParam("参数为空")
	}
	key := strings.TrimSpace(req.ExperimentKey)
	name := strings.TrimSpace(req.Name)
	layerKey := strings.TrimSpace(req.LayerKey)
	if key == "" || name == "" || layerKey == "" {
		return nil, svcerr.PayParam("experiment_key / name / layer_key 必填")
	}
	if req.TrafficPercent == 0 || req.TrafficPercent > 100 {
		return nil, svcerr.PayParam("traffic_percent 范围 1～100")
	}
	if err := validateVersions(req.Versions); err != nil {
		return nil, err
	}
	layer, err := s.repo.GetLayer(layerKey)
	if err != nil {
		return nil, err
	}
	if layer == nil {
		return nil, svcerr.PayParam("实验层不存在")
	}
	st := strings.TrimSpace(req.Status)
	if st == "" {
		st = "draft"
	}
	vjson, _ := json.Marshal(req.Versions)
	if req.Audience == nil {
		req.Audience = map[string]string{}
	}
	ajson, _ := json.Marshal(req.Audience)

	old, err := s.repo.GetExperiment(key)
	if err != nil {
		return nil, err
	}
	if old == nil {
		id, err := s.repo.InsertExperiment(&data.Experiment{
			ExperimentKey: key, Name: name, LayerKey: layerKey,
			TrafficPercent: req.TrafficPercent, ExpStatus: st,
			VersionsJSON: string(vjson), AudienceJSON: string(ajson),
		})
		if err != nil {
			return nil, err
		}
		return &OKResp{Success: true, ID: id}, nil
	}
	if old.ExpStatus == "running" || old.ExpStatus == "paused" || old.ExpStatus == "ended" {
		return nil, svcerr.PayParam("运行中/暂停/已结束的实验不能改配置，请改状态或白名单")
	}
	if !allowedStatus(old.ExpStatus, st) && st != old.ExpStatus {
		return nil, svcerr.PayParam("非法状态迁移")
	}
	old.Name = name
	old.LayerKey = layerKey
	old.TrafficPercent = req.TrafficPercent
	old.ExpStatus = st
	old.VersionsJSON = string(vjson)
	old.AudienceJSON = string(ajson)
	if err := s.repo.UpdateExperiment(old); err != nil {
		return nil, err
	}
	return &OKResp{Success: true, ID: old.ID}, nil
}

func (s *DefaultService) SetStatus(req *StatusReq) (*OKResp, error) {
	if req == nil {
		return nil, svcerr.PayParam("参数为空")
	}
	key := strings.TrimSpace(req.Key)
	to := strings.TrimSpace(req.Status)
	old, err := s.repo.GetExperiment(key)
	if err != nil {
		return nil, err
	}
	if old == nil {
		return nil, svcerr.PayParam("实验不存在")
	}
	if !allowedStatus(old.ExpStatus, to) {
		return nil, svcerr.PayParam("非法状态迁移: " + old.ExpStatus + " → " + to)
	}
	if to == "running" {
		if err := s.checkLayerTraffic(old.LayerKey, old.ExperimentKey, old.TrafficPercent); err != nil {
			return nil, err
		}
	}
	if err := s.repo.UpdateExperimentStatus(key, to); err != nil {
		return nil, err
	}
	return &OKResp{Success: true}, nil
}

func (s *DefaultService) checkLayerTraffic(layerKey, selfKey string, selfTraffic uint32) error {
	list, err := s.repo.ListRunningByLayer(layerKey)
	if err != nil {
		return err
	}
	var sum uint32
	for _, e := range list {
		if e.ExperimentKey == selfKey {
			continue
		}
		sum += e.TrafficPercent
	}
	if sum+selfTraffic > 100 {
		return svcerr.PayParam("同层 running 流量之和不能超过 100%")
	}
	return nil
}

func (s *DefaultService) DeleteExperiment(key string) (*OKResp, error) {
	key = strings.TrimSpace(key)
	if key == "" {
		return nil, svcerr.PayParam("key 必填")
	}
	if err := s.repo.SoftDeleteExperiment(key); err != nil {
		return nil, err
	}
	return &OKResp{Success: true}, nil
}

func (s *DefaultService) ListWhitelist(experimentKey string) ([]*WhitelistView, error) {
	list, err := s.repo.ListWhitelist(strings.TrimSpace(experimentKey))
	if err != nil {
		return nil, err
	}
	out := make([]*WhitelistView, 0, len(list))
	for _, w := range list {
		out = append(out, &WhitelistView{
			ID: w.ID, ExperimentKey: w.ExperimentKey, DecisionID: w.DecisionID,
			VariantKey: w.VariantKey, CreatedAt: w.CreatedAt,
		})
	}
	return out, nil
}

func (s *DefaultService) SaveWhitelist(req *WhitelistReq) (*OKResp, error) {
	if req == nil {
		return nil, svcerr.PayParam("参数为空")
	}
	ek := strings.TrimSpace(req.ExperimentKey)
	did := strings.TrimSpace(req.DecisionID)
	vk := strings.TrimSpace(req.VariantKey)
	if ek == "" || did == "" || vk == "" {
		return nil, svcerr.PayParam("experiment_key / decision_id / variant_key 必填")
	}
	exp, err := s.repo.GetExperiment(ek)
	if err != nil {
		return nil, err
	}
	if exp == nil {
		return nil, svcerr.PayParam("实验不存在")
	}
	vs, err := parseVariants(exp.VersionsJSON)
	if err != nil {
		return nil, err
	}
	ok := false
	for _, v := range vs {
		if v.Key == vk {
			ok = true
			break
		}
	}
	if !ok {
		return nil, svcerr.PayParam("variant_key 不在实验版本中")
	}
	if err := s.repo.UpsertWhitelist(&data.Whitelist{
		ExperimentKey: ek, DecisionID: did, VariantKey: vk,
	}); err != nil {
		return nil, err
	}
	return &OKResp{Success: true}, nil
}

func (s *DefaultService) DeleteWhitelist(experimentKey, decisionID string) (*OKResp, error) {
	if err := s.repo.SoftDeleteWhitelist(strings.TrimSpace(experimentKey), strings.TrimSpace(decisionID)); err != nil {
		return nil, err
	}
	return &OKResp{Success: true}, nil
}

func (s *DefaultService) Assign(req *AssignReq) (*AssignResp, error) {
	if req == nil || strings.TrimSpace(req.DecisionID) == "" {
		return nil, svcerr.PayParam("decision_id 必填")
	}
	did := strings.TrimSpace(req.DecisionID)
	attrs := req.Attrs
	if attrs == nil {
		attrs = map[string]string{}
	}
	filter := map[string]bool{}
	for _, k := range req.ExperimentKeys {
		k = strings.TrimSpace(k)
		if k != "" {
			filter[k] = true
		}
	}

	all, err := s.repo.ListAssignable()
	if err != nil {
		return nil, err
	}
	layers, err := s.repo.ListLayers()
	if err != nil {
		return nil, err
	}
	saltOf := map[string]string{}
	for _, l := range layers {
		saltOf[l.LayerKey] = l.Salt
	}

	// group by layer for mutex hash; whitelist handled per experiment first
	type cand struct {
		view *ExperimentView
		raw  *data.Experiment
	}
	byLayer := map[string][]*ExperimentView{}
	whitelistHits := []Assignment{}

	for _, raw := range all {
		if len(filter) > 0 && !filter[raw.ExperimentKey] {
			continue
		}
		view, err := toView(raw)
		if err != nil {
			continue
		}
		wl, err := s.repo.GetWhitelist(raw.ExperimentKey, did)
		if err != nil {
			return nil, err
		}
		if wl != nil {
			var params map[string]any
			for _, v := range view.Versions {
				if v.Key == wl.VariantKey {
					params = v.Params
					break
				}
			}
			whitelistHits = append(whitelistHits, Assignment{
				ExperimentKey: view.ExperimentKey,
				VariantKey:    wl.VariantKey,
				Params:        params,
				FromWhitelist: true,
				LayerKey:      view.LayerKey,
			})
			continue
		}
		if view.Status == "debug" {
			continue // debug only whitelist
		}
		if view.Status != "running" {
			continue
		}
		if !audienceMatch(view.Audience, attrs) {
			continue
		}
		byLayer[view.LayerKey] = append(byLayer[view.LayerKey], view)
	}

	assignments := make([]Assignment, 0, len(whitelistHits)+len(byLayer))
	assignments = append(assignments, whitelistHits...)

	// same layer: at most one via hash; skip layer if whitelist already took an experiment in that layer
	occupiedLayer := map[string]bool{}
	for _, a := range whitelistHits {
		occupiedLayer[a.LayerKey] = true
	}
	for layerKey, exps := range byLayer {
		if occupiedLayer[layerKey] {
			continue
		}
		sortByID(exps)
		salt := saltOf[layerKey]
		if salt == "" {
			salt = layerKey
		}
		if a := assignInLayer(did, salt, exps); a != nil {
			assignments = append(assignments, *a)
		}
	}

	if req.AutoExpose {
		for _, a := range assignments {
			_ = s.repo.InsertEvent(&data.Event{
				DecisionID: did, ExperimentKey: a.ExperimentKey, VariantKey: a.VariantKey,
				EventType: "exposure", MetricKey: "", Value: 1,
			})
		}
	}
	return &AssignResp{DecisionID: did, Assignments: assignments}, nil
}

func (s *DefaultService) Track(req *TrackReq) (*OKResp, error) {
	if req == nil {
		return nil, svcerr.PayParam("参数为空")
	}
	did := strings.TrimSpace(req.DecisionID)
	ek := strings.TrimSpace(req.ExperimentKey)
	vk := strings.TrimSpace(req.VariantKey)
	et := strings.TrimSpace(req.EventType)
	if did == "" || ek == "" || vk == "" || et == "" {
		return nil, svcerr.PayParam("decision_id / experiment_key / variant_key / event_type 必填")
	}
	if et != "exposure" && et != "metric" {
		return nil, svcerr.PayParam("event_type 仅支持 exposure 或 metric")
	}
	mk := strings.TrimSpace(req.MetricKey)
	if et == "metric" && mk == "" {
		return nil, svcerr.PayParam("metric 事件需要 metric_key")
	}
	val := req.Value
	if val == 0 {
		val = 1
	}
	if err := s.repo.InsertEvent(&data.Event{
		DecisionID: did, ExperimentKey: ek, VariantKey: vk,
		EventType: et, MetricKey: mk, Value: val,
	}); err != nil {
		return nil, err
	}
	return &OKResp{Success: true}, nil
}

func (s *DefaultService) Report(experimentKey string) (*ReportResp, error) {
	ek := strings.TrimSpace(experimentKey)
	if ek == "" {
		return nil, svcerr.PayParam("experiment_key 必填")
	}
	exp, err := s.repo.GetExperiment(ek)
	if err != nil {
		return nil, err
	}
	if exp == nil {
		return nil, svcerr.PayParam("实验不存在")
	}
	vs, err := parseVariants(exp.VersionsJSON)
	if err != nil {
		return nil, err
	}
	aggs, err := s.repo.AggregateEvents(ek)
	if err != nil {
		return nil, err
	}
	type cell struct {
		exp int64
		met map[string]int64
	}
	m := map[string]*cell{}
	for _, v := range vs {
		m[v.Key] = &cell{met: map[string]int64{}}
	}
	for _, a := range aggs {
		c := m[a.VariantKey]
		if c == nil {
			c = &cell{met: map[string]int64{}}
			m[a.VariantKey] = c
		}
		if a.EventType == "exposure" {
			c.exp += a.Total
		} else if a.EventType == "metric" {
			c.met[a.MetricKey] += a.Total
		}
	}
	out := make([]VariantReport, 0, len(vs))
	for _, v := range vs {
		c := m[v.Key]
		conv := map[string]float64{}
		for mk, n := range c.met {
			if c.exp > 0 {
				conv[mk] = float64(n) / float64(c.exp)
			} else {
				conv[mk] = 0
			}
		}
		out = append(out, VariantReport{
			VariantKey: v.Key, Exposures: c.exp, Metrics: c.met, Conversion: conv,
		})
	}
	return &ReportResp{
		ExperimentKey: ek,
		Variants:      out,
		Note:          "本报告仅汇总计数与转化率，未做显著性检验",
	}, nil
}
