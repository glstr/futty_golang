package datadisplay

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/glstr/futty_golang/back_end/infra/global"
	data "github.com/glstr/futty_golang/back_end/projects/data-display/repo/datadisplay"
	"github.com/glstr/futty_golang/back_end/projects/common/service/svcerr"
	"github.com/glstr/futty_golang/back_end/infra/utils"
)

type DatasetView struct {
	ID           uint64   `json:"id"`
	Name         string   `json:"name"`
	SourceFormat string   `json:"source_format"`
	FileName     string   `json:"file_name"`
	RowCount     uint32   `json:"row_count"`
	ColCount     uint32   `json:"col_count"`
	Columns      []Column `json:"columns"`
	CreatedAt    uint64   `json:"created_at"`
	UpdatedAt    uint64   `json:"updated_at"`
}

type UploadResp struct {
	*DatasetView
	SampleRows []map[string]any `json:"sample_rows"`
}

type RowsResp struct {
	ID         uint64           `json:"id"`
	Total      int              `json:"total"`
	Page       int              `json:"page"`
	PageSize   int              `json:"page_size"`
	Columns    []Column         `json:"columns"`
	Rows       []map[string]any `json:"rows"`
}

type ColStat struct {
	Key      string  `json:"key"`
	Type     string  `json:"type"`
	Nulls    int     `json:"nulls"`
	NullRate float64 `json:"null_rate"`
}

type OverviewResp struct {
	ID       uint64    `json:"id"`
	Name     string    `json:"name"`
	RowCount int       `json:"row_count"`
	ColCount int       `json:"col_count"`
	Columns  []ColStat `json:"columns"`
}

type ChartResp struct {
	Type   string    `json:"type"`
	X      string    `json:"x"`
	Y      string    `json:"y"`
	Labels []string  `json:"labels"`
	Values []float64 `json:"values"`
}

type OKResp struct {
	Success bool   `json:"success"`
	ID      uint64 `json:"id,omitempty"`
	Message string `json:"message,omitempty"`
}

type filePayload struct {
	Rows []map[string]any `json:"rows"`
}

type Service interface {
	InitSchema() error
	Seed() (*OKResp, error)
	Upload(name, fileName, contentType string, raw []byte) (*UploadResp, error)
	List() ([]*DatasetView, error)
	Detail(id uint64) (*DatasetView, error)
	Overview(id uint64) (*OverviewResp, error)
	Rows(id uint64, page, pageSize int, q, sortKey, order, filterCol, filterQ string) (*RowsResp, error)
	Export(id uint64, format string) (filename string, contentType string, body []byte, err error)
	Chart(id uint64, x, y, chartType string) (*ChartResp, error)
	Delete(id uint64) (*OKResp, error)
}

type DefaultService struct {
	repo  data.Repo
	cache sync.Map // id -> *ParsedTable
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

func (s *DefaultService) InitSchema() error {
	if s == nil || s.repo == nil {
		return nil
	}
	return s.repo.CreateTable()
}

func dataDir() string {
	return filepath.Join(utils.ResolveDataDir(), "data-display")
}

func (s *DefaultService) persistRows(id uint64, rows []map[string]any) (string, error) {
	if err := os.MkdirAll(dataDir(), 0o755); err != nil {
		return "", err
	}
	rel := filepath.Join("data-display", fmt.Sprintf("%d.json", id))
	abs := filepath.Join(utils.ResolveDataDir(), rel)
	b, err := json.Marshal(&filePayload{Rows: rows})
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(abs, b, 0o644); err != nil {
		return "", err
	}
	return rel, nil
}

func (s *DefaultService) loadTable(d *data.Dataset) (*ParsedTable, error) {
	if v, ok := s.cache.Load(d.ID); ok {
		return v.(*ParsedTable), nil
	}
	abs := filepath.Join(utils.ResolveDataDir(), d.DataPath)
	b, err := os.ReadFile(abs)
	if err != nil {
		return nil, err
	}
	var payload filePayload
	if err := json.Unmarshal(b, &payload); err != nil {
		return nil, err
	}
	var cols []Column
	_ = json.Unmarshal([]byte(d.ColumnsJSON), &cols)
	t := &ParsedTable{Format: d.SourceFormat, Columns: cols, Rows: payload.Rows}
	s.cache.Store(d.ID, t)
	return t, nil
}

func toView(d *data.Dataset) (*DatasetView, error) {
	var cols []Column
	if err := json.Unmarshal([]byte(d.ColumnsJSON), &cols); err != nil {
		return nil, err
	}
	return &DatasetView{
		ID: d.ID, Name: d.Name, SourceFormat: d.SourceFormat, FileName: d.FileName,
		RowCount: d.RowCount, ColCount: d.ColCount, Columns: cols,
		CreatedAt: d.CreatedAt, UpdatedAt: d.UpdatedAt,
	}, nil
}

func (s *DefaultService) Upload(name, fileName, contentType string, raw []byte) (*UploadResp, error) {
	t, err := ParseBytes(fileName, contentType, raw)
	if err != nil {
		return nil, svcerr.PayParam(err.Error())
	}
	name = strings.TrimSpace(name)
	if name == "" {
		name = strings.TrimSuffix(fileName, filepath.Ext(fileName))
		if name == "" {
			name = "未命名数据集"
		}
	}
	cj, _ := json.Marshal(t.Columns)
	id, err := s.repo.Insert(&data.Dataset{
		Name: name, SourceFormat: t.Format, FileName: fileName,
		RowCount: uint32(len(t.Rows)), ColCount: uint32(len(t.Columns)),
		ColumnsJSON: string(cj), DataPath: "",
	})
	if err != nil {
		return nil, err
	}
	path, err := s.persistRows(id, t.Rows)
	if err != nil {
		_ = s.repo.SoftDelete(id)
		return nil, err
	}
	d, err := s.repo.Get(id)
	if err != nil || d == nil {
		return nil, err
	}
	d.DataPath = path
	if err := s.repo.UpdateMeta(d); err != nil {
		return nil, err
	}
	s.cache.Store(id, t)
	view, _ := toView(d)
	view.Columns = t.Columns
	view.RowCount = uint32(len(t.Rows))
	view.ColCount = uint32(len(t.Columns))
	sample := t.Rows
	if len(sample) > 20 {
		sample = sample[:20]
	}
	return &UploadResp{DatasetView: view, SampleRows: sample}, nil
}

func (s *DefaultService) List() ([]*DatasetView, error) {
	list, err := s.repo.List()
	if err != nil {
		return nil, err
	}
	out := make([]*DatasetView, 0, len(list))
	for _, d := range list {
		v, err := toView(d)
		if err != nil {
			continue
		}
		out = append(out, v)
	}
	return out, nil
}

func (s *DefaultService) Detail(id uint64) (*DatasetView, error) {
	d, err := s.repo.Get(id)
	if err != nil {
		return nil, err
	}
	if d == nil {
		return nil, svcerr.PayParam("数据集不存在")
	}
	return toView(d)
}

func isEmpty(v any) bool {
	if v == nil {
		return true
	}
	s := strings.TrimSpace(fmt.Sprint(v))
	return s == "" || s == "<nil>"
}

func (s *DefaultService) Overview(id uint64) (*OverviewResp, error) {
	d, err := s.repo.Get(id)
	if err != nil {
		return nil, err
	}
	if d == nil {
		return nil, svcerr.PayParam("数据集不存在")
	}
	t, err := s.loadTable(d)
	if err != nil {
		return nil, err
	}
	n := len(t.Rows)
	stats := make([]ColStat, 0, len(t.Columns))
	for _, c := range t.Columns {
		nulls := 0
		for _, row := range t.Rows {
			if isEmpty(row[c.Key]) {
				nulls++
			}
		}
		rate := 0.0
		if n > 0 {
			rate = float64(nulls) / float64(n)
		}
		stats = append(stats, ColStat{Key: c.Key, Type: c.Type, Nulls: nulls, NullRate: rate})
	}
	return &OverviewResp{
		ID: id, Name: d.Name, RowCount: n, ColCount: len(t.Columns), Columns: stats,
	}, nil
}

func cellString(v any) string {
	if v == nil {
		return ""
	}
	return fmt.Sprint(v)
}

func (s *DefaultService) Rows(id uint64, page, pageSize int, q, sortKey, order, filterCol, filterQ string) (*RowsResp, error) {
	d, err := s.repo.Get(id)
	if err != nil {
		return nil, err
	}
	if d == nil {
		return nil, svcerr.PayParam("数据集不存在")
	}
	t, err := s.loadTable(d)
	if err != nil {
		return nil, err
	}
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 50
	}
	if pageSize > 200 {
		pageSize = 200
	}
	q = strings.ToLower(strings.TrimSpace(q))
	filterCol = strings.TrimSpace(filterCol)
	filterQ = strings.ToLower(strings.TrimSpace(filterQ))
	filtered := make([]map[string]any, 0, len(t.Rows))
	for _, row := range t.Rows {
		if filterCol != "" && filterQ != "" {
			if !strings.Contains(strings.ToLower(cellString(row[filterCol])), filterQ) {
				continue
			}
		}
		if q != "" {
			hit := false
			for _, c := range t.Columns {
				if strings.Contains(strings.ToLower(cellString(row[c.Key])), q) {
					hit = true
					break
				}
			}
			if !hit {
				continue
			}
		}
		filtered = append(filtered, row)
	}
	sortKey = strings.TrimSpace(sortKey)
	if sortKey != "" {
		asc := strings.ToLower(order) != "desc"
		sort.SliceStable(filtered, func(i, j int) bool {
			a, b := cellString(filtered[i][sortKey]), cellString(filtered[j][sortKey])
			// try numeric
			fa, ea := strconv.ParseFloat(a, 64)
			fb, eb := strconv.ParseFloat(b, 64)
			if ea == nil && eb == nil {
				if asc {
					return fa < fb
				}
				return fa > fb
			}
			if asc {
				return a < b
			}
			return a > b
		})
	}
	total := len(filtered)
	start := (page - 1) * pageSize
	if start > total {
		start = total
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	return &RowsResp{
		ID: id, Total: total, Page: page, PageSize: pageSize,
		Columns: t.Columns, Rows: filtered[start:end],
	}, nil
}

func (s *DefaultService) Export(id uint64, format string) (string, string, []byte, error) {
	d, err := s.repo.Get(id)
	if err != nil {
		return "", "", nil, err
	}
	if d == nil {
		return "", "", nil, svcerr.PayParam("数据集不存在")
	}
	t, err := s.loadTable(d)
	if err != nil {
		return "", "", nil, err
	}
	format = strings.ToLower(strings.TrimSpace(format))
	if format == "" {
		format = "csv"
	}
	base := d.Name
	if base == "" {
		base = fmt.Sprintf("dataset_%d", id)
	}
	switch format {
	case "json":
		b, err := json.MarshalIndent(t.Rows, "", "  ")
		return base + ".json", "application/json; charset=utf-8", b, err
	case "csv":
		var buf strings.Builder
		w := csv.NewWriter(&buf)
		headers := make([]string, len(t.Columns))
		for i, c := range t.Columns {
			headers[i] = c.Key
		}
		_ = w.Write(headers)
		for _, row := range t.Rows {
			line := make([]string, len(t.Columns))
			for i, c := range t.Columns {
				line[i] = cellString(row[c.Key])
			}
			_ = w.Write(line)
		}
		w.Flush()
		return base + ".csv", "text/csv; charset=utf-8", []byte(buf.String()), w.Error()
	default:
		return "", "", nil, svcerr.PayParam("format 仅支持 csv 或 json")
	}
}

func (s *DefaultService) Chart(id uint64, x, y, chartType string) (*ChartResp, error) {
	d, err := s.repo.Get(id)
	if err != nil {
		return nil, err
	}
	if d == nil {
		return nil, svcerr.PayParam("数据集不存在")
	}
	t, err := s.loadTable(d)
	if err != nil {
		return nil, err
	}
	x, y = strings.TrimSpace(x), strings.TrimSpace(y)
	if x == "" || y == "" {
		return nil, svcerr.PayParam("x / y 字段必填")
	}
	chartType = strings.ToLower(strings.TrimSpace(chartType))
	if chartType == "" {
		chartType = "bar"
	}
	if chartType != "bar" && chartType != "line" {
		return nil, svcerr.PayParam("type 仅支持 bar 或 line")
	}
	sum := map[string]float64{}
	order := []string{}
	seen := map[string]bool{}
	for _, row := range t.Rows {
		xk := cellString(row[x])
		if xk == "" {
			xk = "(空)"
		}
		yv, err := strconv.ParseFloat(cellString(row[y]), 64)
		if err != nil {
			continue
		}
		if !seen[xk] {
			seen[xk] = true
			order = append(order, xk)
		}
		sum[xk] += yv
	}
	vals := make([]float64, len(order))
	for i, k := range order {
		vals[i] = sum[k]
	}
	return &ChartResp{Type: chartType, X: x, Y: y, Labels: order, Values: vals}, nil
}

func (s *DefaultService) Delete(id uint64) (*OKResp, error) {
	d, err := s.repo.Get(id)
	if err != nil {
		return nil, err
	}
	if d == nil {
		return nil, svcerr.PayParam("数据集不存在")
	}
	if err := s.repo.SoftDelete(id); err != nil {
		return nil, err
	}
	s.cache.Delete(id)
	if d.DataPath != "" {
		_ = os.Remove(filepath.Join(utils.ResolveDataDir(), d.DataPath))
	}
	return &OKResp{Success: true, ID: id}, nil
}

func (s *DefaultService) Seed() (*OKResp, error) {
	existing, err := s.repo.FindByName("样例-地区销量")
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return &OKResp{Success: true, ID: existing.ID, Message: "样例已存在"}, nil
	}
	raw := []byte(`[
  {"region":"华北","product":"A","qty":120,"revenue":3600},
  {"region":"华北","product":"B","qty":80,"revenue":2400},
  {"region":"华东","product":"A","qty":200,"revenue":6000},
  {"region":"华东","product":"B","qty":150,"revenue":4500},
  {"region":"华南","product":"A","qty":90,"revenue":2700},
  {"region":"华南","product":"B","qty":110,"revenue":3300}
]`)
	resp, err := s.Upload("样例-地区销量", "sample_sales.json", "application/json", raw)
	if err != nil {
		return nil, err
	}
	return &OKResp{Success: true, ID: resp.ID, Message: "seed ok"}, nil
}
