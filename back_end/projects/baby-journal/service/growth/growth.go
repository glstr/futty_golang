package growth

import (
	"database/sql"
	"github.com/glstr/futty_golang/back_end/projects/baby-journal/service/identity"
	"github.com/glstr/futty_golang/back_end/projects/common/service/svcerr"
	"math"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/glstr/futty_golang/back_end/infra/global"
	data "github.com/glstr/futty_golang/back_end/projects/baby-journal/repo/growth"
	"github.com/glstr/futty_golang/back_end/projects/baby-journal/service/who"
)

type GrowthAddReq struct {
	UserID   uint64   `json:"-"`
	BabyID   uint64   `json:"baby_id"`
	Date     string   `json:"record_date"`
	HeightCm *float64 `json:"height_cm"`
	WeightKg *float64 `json:"weight_kg"`
	HeadCm   *float64 `json:"head_circumference_cm"`
	Source   uint8    `json:"source"`
	Note     string   `json:"note"`
}

type GrowthPoint struct {
	Date    string  `json:"date"`
	Month   float64 `json:"month"`
	Value   float64 `json:"value"`
	BMI     float64 `json:"bmi,omitempty"`
	Source  uint8   `json:"source"`
	Percent float64 `json:"percentile,omitempty"`
}

type CurveLine struct {
	Month float64 `json:"month"`
	Value float64 `json:"value"`
}

type GrowthAlert struct {
	Kind string `json:"kind"`
	Text string `json:"text"`
}

type GrowthCurveResp struct {
	BabyID     uint64        `json:"baby_id"`
	Metric     string        `json:"metric"`
	Unit       string        `json:"unit"`
	Points     []GrowthPoint `json:"points"`
	P3         []CurveLine   `json:"p3"`
	P15        []CurveLine   `json:"p15"`
	P50        []CurveLine   `json:"p50"`
	P85        []CurveLine   `json:"p85"`
	P97        []CurveLine   `json:"p97"`
	Alert      *GrowthAlert  `json:"alert,omitempty"`
	Disclaimer string        `json:"disclaimer"`
}

type GrowthService interface {
	InitSchema() error
	Add(req *GrowthAddReq) error
	Curve(userID, babyID uint64, metric, ageRange string) (*GrowthCurveResp, error)
}

var (
	growthOnce sync.Once
	growthSvc  GrowthService
)

func GetGrowthService() GrowthService {
	growthOnce.Do(func() {
		db := global.GCliResource.SqlDB
		growthSvc = &DefaultGrowthService{db: db, repo: data.NewGrowthRepoSql(db)}
	})
	return growthSvc
}

type DefaultGrowthService struct {
	db   *sql.DB
	repo data.GrowthRepo
}

func (s *DefaultGrowthService) ready() bool { return s != nil && s.db != nil && s.repo != nil }

func (s *DefaultGrowthService) InitSchema() error {
	if !s.ready() {
		return svcerr.ErrPictureDBNotReady
	}
	if err := who.Load(); err != nil {
		return err
	}
	return s.repo.CreateTable()
}

func (s *DefaultGrowthService) Add(req *GrowthAddReq) error {
	if !s.ready() || req == nil {
		return svcerr.ErrPictureDBNotReady
	}
	if _, err := identity.LoadBabyWrite(req.BabyID, req.UserID); err != nil {
		return err
	}
	day, err := time.ParseInLocation("2006-01-02", req.Date, time.Local)
	if err != nil {
		return svcerr.ErrParamInvalid
	}
	today := time.Now()
	if day.After(time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.Local)) {
		return svcerr.ErrGrowthFuture
	}
	if req.HeightCm == nil && req.WeightKg == nil && req.HeadCm == nil {
		return svcerr.ErrGrowthNeedOne
	}
	if !inRange(req.HeightCm, 0, 200) || !inRange(req.WeightKg, 0, 100) || !inRange(req.HeadCm, 0, 80) {
		return svcerr.ErrGrowthRange
	}
	if utf8.RuneCountInString(req.Note) > 500 {
		return svcerr.ErrParamInvalid
	}
	src := req.Source
	if src == 0 {
		src = 1
	}
	if src < 1 || src > 3 {
		return svcerr.ErrParamInvalid
	}
	if rows, lerr := s.repo.List(req.BabyID); lerr == nil {
		for _, old := range rows {
			if old.RecordDate != req.Date {
				continue
			}
			if req.HeightCm == nil && old.HeightCm.Valid {
				v := old.HeightCm.Float64
				req.HeightCm = &v
			}
			if req.WeightKg == nil && old.WeightKg.Valid {
				v := old.WeightKg.Float64
				req.WeightKg = &v
			}
			if req.HeadCm == nil && old.HeadCm.Valid {
				v := old.HeadCm.Float64
				req.HeadCm = &v
			}
			if req.Note == "" {
				req.Note = old.Note
			}
		}
	}
	row := &data.GrowthRow{BabyID: req.BabyID, RecordDate: req.Date, Source: src, Note: req.Note}
	if req.HeightCm != nil {
		row.HeightCm = sql.NullFloat64{Float64: round1(*req.HeightCm), Valid: true}
	}
	if req.WeightKg != nil {
		row.WeightKg = sql.NullFloat64{Float64: round2(*req.WeightKg), Valid: true}
	}
	if req.HeadCm != nil {
		row.HeadCm = sql.NullFloat64{Float64: round1(*req.HeadCm), Valid: true}
	}
	if row.HeightCm.Valid && row.WeightKg.Valid && row.HeightCm.Float64 > 0 {
		m := row.HeightCm.Float64 / 100
		row.BMI = sql.NullFloat64{Float64: round1(row.WeightKg.Float64 / (m * m)), Valid: true}
	}
	return s.repo.Upsert(row, uint64(time.Now().UnixMilli()))
}

func (s *DefaultGrowthService) Curve(userID, babyID uint64, metric, ageRange string) (*GrowthCurveResp, error) {
	if !s.ready() {
		return nil, svcerr.ErrPictureDBNotReady
	}
	baby, err := identity.LoadBabyRead(babyID, userID)
	if err != nil {
		return nil, err
	}
	if baby.Gender != 1 && baby.Gender != 2 {
		return nil, svcerr.ErrGenderRequired
	}
	if metric != "height" && metric != "weight" && metric != "head" {
		return nil, svcerr.ErrParamInvalid
	}
	maxMonth := 24.0
	switch ageRange {
	case "", "24m":
		maxMonth = 24
	case "36m":
		maxMonth = 36
	case "120m":
		maxMonth = 120
	default:
		return nil, svcerr.ErrParamInvalid
	}
	lines, unit, err := who.Lines(int(baby.Gender), metric)
	if err != nil {
		return nil, err
	}
	resp := &GrowthCurveResp{
		BabyID: babyID, Metric: metric, Unit: unit, Points: []GrowthPoint{},
		Disclaimer: "以下仅为参考，具体请咨询儿保医生",
	}
	for _, p := range lines {
		if p.M > maxMonth {
			continue
		}
		resp.P3 = append(resp.P3, CurveLine{p.M, p.P3})
		resp.P15 = append(resp.P15, CurveLine{p.M, p.P15})
		resp.P50 = append(resp.P50, CurveLine{p.M, p.P50})
		resp.P85 = append(resp.P85, CurveLine{p.M, p.P85})
		resp.P97 = append(resp.P97, CurveLine{p.M, p.P97})
	}
	rows, err := s.repo.List(babyID)
	if err != nil {
		return nil, err
	}
	birth, _ := time.ParseInLocation("2006-01-02", baby.BirthDate, time.Local)
	var latest *GrowthPoint
	var latestBand who.Point
	for _, row := range rows {
		val, ok := metricValue(metric, row)
		if !ok {
			continue
		}
		day, e := time.ParseInLocation("2006-01-02", row.RecordDate, time.Local)
		if e != nil {
			continue
		}
		month := 0.0
		if !birth.IsZero() {
			month = day.Sub(birth).Hours() / 24 / 30.4375
			if month < 0 {
				month = 0
			}
		}
		if month > maxMonth {
			continue
		}
		pt := GrowthPoint{Date: row.RecordDate, Month: round1(month), Value: val, Source: row.Source}
		if row.BMI.Valid {
			pt.BMI = row.BMI.Float64
		}
		band, okb := who.At(int(baby.Gender), metric, month)
		if okb {
			pt.Percent = round1(estimatePercentile(val, band))
		}
		resp.Points = append(resp.Points, pt)
		latest = &resp.Points[len(resp.Points)-1]
		latestBand = band
	}
	if latest != nil && (latest.Value < latestBand.P3 || latest.Value > latestBand.P97) {
		name := map[string]string{"height": "身高", "weight": "体重", "head": "头围"}[metric]
		if latest.Value > latestBand.P97 {
			resp.Alert = &GrowthAlert{Kind: "high", Text: "宝宝" + name + "目前在 97 百分位以上，只是偏高一些，不用紧张～以下仅为参考，具体请咨询儿保医生"}
		} else {
			resp.Alert = &GrowthAlert{Kind: "low", Text: "宝宝" + name + "目前在 3 百分位以下，只是偏低一些，不用紧张～以下仅为参考，具体请咨询儿保医生"}
		}
	}
	return resp, nil
}

func metricValue(metric string, row data.GrowthRow) (float64, bool) {
	switch metric {
	case "height":
		return row.HeightCm.Float64, row.HeightCm.Valid
	case "weight":
		return row.WeightKg.Float64, row.WeightKg.Valid
	case "head":
		return row.HeadCm.Float64, row.HeadCm.Valid
	}
	return 0, false
}

func estimatePercentile(v float64, b who.Point) float64 {
	bands := [][2]float64{{3, b.P3}, {15, b.P15}, {50, b.P50}, {85, b.P85}, {97, b.P97}}
	if v <= b.P3 {
		return 3
	}
	if v >= b.P97 {
		return 97
	}
	for i := 1; i < len(bands); i++ {
		if v <= bands[i][1] {
			span := bands[i][1] - bands[i-1][1]
			if span == 0 {
				return bands[i][0]
			}
			t := (v - bands[i-1][1]) / span
			return bands[i-1][0] + t*(bands[i][0]-bands[i-1][0])
		}
	}
	return 50
}

func inRange(v *float64, min, max float64) bool {
	if v == nil {
		return true
	}
	return *v > min && *v <= max
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }
func round2(v float64) float64 { return math.Round(v*100) / 100 }
