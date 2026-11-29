package formula

import (
	"database/sql"
	"encoding/json"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/glstr/futty_golang/back_end/infra/global"
	data "github.com/glstr/futty_golang/back_end/projects/formula/repo/formula"
	"github.com/glstr/futty_golang/back_end/projects/common/service/svcerr"
)

type FormulaUpsertReq struct {
	ID         uint64 `json:"id"`
	Title      string `json:"title"`
	Expression string `json:"expression"`
	Note       string `json:"note"`
	OutputVar  string `json:"output_var"`
	Visibility string `json:"visibility"`
}

type FormulaIDReq struct {
	ID uint64 `json:"id"`
}

type FormulaPreviewReq struct {
	Expression string `json:"expression"`
	OutputVar  string `json:"output_var"`
}

type FormulaView struct {
	ID         uint64         `json:"id"`
	Title      string         `json:"title"`
	Expression string         `json:"expression"`
	Note       string         `json:"note"`
	OutputVar  string         `json:"output_var"`
	Visibility string         `json:"visibility"`
	Relation   *RelationGraph `json:"relation,omitempty"`
	VarCount   int            `json:"var_count"`
	EdgeCount  int            `json:"edge_count"`
	IsOwner    bool           `json:"is_owner"`
	UpdatedAt  uint64         `json:"updated_at"`
	CreatedAt  uint64         `json:"created_at"`
}

type FormulaListResp struct {
	List []*FormulaView `json:"list"`
}

type FormulaOKResp struct {
	Success bool         `json:"success"`
	Formula *FormulaView `json:"formula,omitempty"`
}

type FormulaPreviewResp struct {
	Expression string         `json:"expression"`
	OutputVar  string         `json:"output_var"`
	Relation   *RelationGraph `json:"relation"`
}

type FormulaService interface {
	InitSchema() error
	List(viewerUserID uint64) (*FormulaListResp, error)
	Detail(viewerUserID, id uint64) (*FormulaView, error)
	Create(ownerUserID uint64, req *FormulaUpsertReq) (*FormulaOKResp, error)
	Update(ownerUserID uint64, req *FormulaUpsertReq) (*FormulaOKResp, error)
	Delete(ownerUserID, id uint64) (*FormulaOKResp, error)
	Preview(req *FormulaPreviewReq) (*FormulaPreviewResp, error)
}

var (
	formulaOnce sync.Once
	formulaSvc  FormulaService
)

func GetFormulaService() FormulaService {
	formulaOnce.Do(func() {
		db := global.GCliResource.SqlDB
		formulaSvc = &DefaultFormulaService{
			repo: data.NewFormulaRepoSql(db),
		}
	})
	return formulaSvc
}

type DefaultFormulaService struct {
	repo data.FormulaRepo
}

func (s *DefaultFormulaService) InitSchema() error {
	if s == nil || s.repo == nil {
		return nil
	}
	return s.repo.CreateTable()
}

func nowMS() uint64 { return uint64(time.Now().UnixMilli()) }

func parseVisibility(v string) (uint8, error) {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "", "public":
		return data.VisibilityPublic, nil
	case "private":
		return data.VisibilityPrivate, nil
	default:
		return 0, svcerr.PayParam("可见性只能是 private 或 public")
	}
}

func visibilityStr(v uint8) string {
	if v == data.VisibilityPublic {
		return "public"
	}
	return "private"
}

func validateUpsert(req *FormulaUpsertReq) (title, note, expr, outHint string, vis uint8, parsed *ParseResult, err error) {
	if req == nil {
		return "", "", "", "", 0, nil, svcerr.PayParam("参数错误")
	}
	title = strings.TrimSpace(req.Title)
	if title == "" {
		return "", "", "", "", 0, nil, svcerr.PayParam("标题不能为空")
	}
	if utf8.RuneCountInString(title) > 80 {
		return "", "", "", "", 0, nil, svcerr.PayParam("标题最长 80 字")
	}
	note = strings.TrimSpace(req.Note)
	if utf8.RuneCountInString(note) > 500 {
		return "", "", "", "", 0, nil, svcerr.PayParam("备注最长 500 字")
	}
	vis, err = parseVisibility(req.Visibility)
	if err != nil {
		return "", "", "", "", 0, nil, err
	}
	outHint = strings.TrimSpace(req.OutputVar)
	parsed, err = ParseFormula(req.Expression, outHint)
	if err != nil {
		return "", "", "", "", 0, nil, svcerr.PayParam(err.Error())
	}
	return title, note, parsed.Normalized, parsed.OutputVar, vis, parsed, nil
}

func relationJSON(g RelationGraph) (string, error) {
	b, err := json.Marshal(g)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func decodeRelation(raw string) *RelationGraph {
	if raw == "" {
		return nil
	}
	var g RelationGraph
	if err := json.Unmarshal([]byte(raw), &g); err != nil {
		return nil
	}
	return &g
}

func toView(f *data.Formula, viewerUserID uint64, withRelation bool) *FormulaView {
	if f == nil {
		return nil
	}
	rel := decodeRelation(f.RelationJSON)
	v := &FormulaView{
		ID:         f.ID,
		Title:      f.Title,
		Expression: f.Expression,
		Note:       f.Note,
		OutputVar:  f.OutputVar,
		Visibility: visibilityStr(f.Visibility),
		// 公式墙不要求登录：所有人可编辑/删除
		IsOwner:   true,
		UpdatedAt: f.UpdatedAt,
		CreatedAt: f.CreatedAt,
	}
	_ = viewerUserID
	if rel != nil {
		v.VarCount = len(rel.Nodes)
		v.EdgeCount = len(rel.Edges)
		if withRelation {
			v.Relation = rel
		}
	}
	return v
}

func (s *DefaultFormulaService) List(viewerUserID uint64) (*FormulaListResp, error) {
	if s == nil || s.repo == nil {
		return nil, svcerr.ErrPictureDBNotReady
	}
	rows, err := s.repo.ListAll()
	if err != nil {
		return nil, err
	}
	list := make([]*FormulaView, 0, len(rows))
	for _, f := range rows {
		list = append(list, toView(f, viewerUserID, false))
	}
	return &FormulaListResp{List: list}, nil
}

func (s *DefaultFormulaService) Detail(viewerUserID, id uint64) (*FormulaView, error) {
	if s == nil || s.repo == nil {
		return nil, svcerr.ErrPictureDBNotReady
	}
	if id == 0 {
		return nil, svcerr.PayParam("缺少公式 id")
	}
	f, err := s.repo.Get(id)
	if err != nil {
		return nil, err
	}
	if f == nil {
		return nil, svcerr.ErrNotFound
	}
	return toView(f, viewerUserID, true), nil
}

func (s *DefaultFormulaService) Create(ownerUserID uint64, req *FormulaUpsertReq) (*FormulaOKResp, error) {
	if s == nil || s.repo == nil {
		return nil, svcerr.ErrPictureDBNotReady
	}
	title, note, expr, outVar, vis, parsed, err := validateUpsert(req)
	if err != nil {
		return nil, err
	}
	rj, err := relationJSON(parsed.Graph)
	if err != nil {
		return nil, err
	}
	now := nowMS()
	row := &data.Formula{
		OwnerUserID:  ownerUserID,
		Title:        title,
		Expression:   expr,
		Note:         note,
		OutputVar:    outVar,
		Visibility:   vis,
		RelationJSON: rj,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	id, err := s.repo.Insert(row)
	if err != nil {
		return nil, err
	}
	row.ID = id
	return &FormulaOKResp{Success: true, Formula: toView(row, ownerUserID, true)}, nil
}

func (s *DefaultFormulaService) Update(ownerUserID uint64, req *FormulaUpsertReq) (*FormulaOKResp, error) {
	if s == nil || s.repo == nil {
		return nil, svcerr.ErrPictureDBNotReady
	}
	if req == nil || req.ID == 0 {
		return nil, svcerr.PayParam("缺少公式 id")
	}
	existing, err := s.repo.Get(req.ID)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, svcerr.ErrNotFound
	}
	title, note, expr, outVar, vis, parsed, err := validateUpsert(req)
	if err != nil {
		return nil, err
	}
	rj, err := relationJSON(parsed.Graph)
	if err != nil {
		return nil, err
	}
	existing.Title = title
	existing.Expression = expr
	existing.Note = note
	existing.OutputVar = outVar
	existing.Visibility = vis
	existing.RelationJSON = rj
	existing.UpdatedAt = nowMS()
	if err := s.repo.Save(existing); err != nil {
		return nil, err
	}
	return &FormulaOKResp{Success: true, Formula: toView(existing, ownerUserID, true)}, nil
}

func (s *DefaultFormulaService) Delete(ownerUserID, id uint64) (*FormulaOKResp, error) {
	if s == nil || s.repo == nil {
		return nil, svcerr.ErrPictureDBNotReady
	}
	if id == 0 {
		return nil, svcerr.PayParam("缺少公式 id")
	}
	existing, err := s.repo.Get(id)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, svcerr.ErrNotFound
	}
	if err := s.repo.SoftDelete(id, nowMS()); err != nil {
		if err == sql.ErrNoRows {
			return nil, svcerr.ErrNotFound
		}
		return nil, err
	}
	_ = ownerUserID
	return &FormulaOKResp{Success: true}, nil
}

func (s *DefaultFormulaService) Preview(req *FormulaPreviewReq) (*FormulaPreviewResp, error) {
	if req == nil {
		return nil, svcerr.PayParam("参数错误")
	}
	parsed, err := ParseFormula(req.Expression, strings.TrimSpace(req.OutputVar))
	if err != nil {
		return nil, svcerr.PayParam(err.Error())
	}
	g := parsed.Graph
	return &FormulaPreviewResp{
		Expression: parsed.Normalized,
		OutputVar:  parsed.OutputVar,
		Relation:   &g,
	}, nil
}
