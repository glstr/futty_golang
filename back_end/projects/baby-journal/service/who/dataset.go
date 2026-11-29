package who

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sync"
)

//go:embed data/*.json
var files embed.FS

// 六份 JSON 的 sha256。内容来自 WHO Child Growth Standards 的 L/M/S，
// 按标准正态分位数算出 P3/P15/P50/P85/P97，再四舍五入到小数点后一位。
var expectedHash = map[string]string{
	"boys_height_for_age.json":  "e0599122a1171904276d65aaaea6d93cd9ef16da196d1619cfd2a6b3e3f30cda",
	"girls_height_for_age.json": "91b689488b7d1b45418909901da711a1600426e2b6ba28e9439a0cb2c0ccd40b",
	"boys_weight_for_age.json":  "794e5a259ed0284835a3a4663772a81db26d74775d889a056bc54e9a293bdf9e",
	"girls_weight_for_age.json": "b0baa65969f3ea5aa4cd5a346bf5afc3a8775c4fcf04c3c69bc67ab3a860b9dd",
	"boys_head_for_age.json":    "eec133337a88566f376dca2dc53162d8aad890d0333201a6dbed5bd2e78e794f",
	"girls_head_for_age.json":   "44ed2847553b6220fdfbfa08eee1596b9320b245783b6ec53b556e102a140986",
}

type Point struct {
	M   float64 `json:"m"`
	P3  float64 `json:"p3"`
	P15 float64 `json:"p15"`
	P50 float64 `json:"p50"`
	P85 float64 `json:"p85"`
	P97 float64 `json:"p97"`
}

type dataset struct {
	Metric string  `json:"metric"`
	Gender int     `json:"gender"`
	Unit   string  `json:"unit"`
	Points []Point `json:"points"`
}

var (
	loadOnce sync.Once
	loaded   map[string]*dataset
	loadErr  error
)

func Load() error {
	loadOnce.Do(func() {
		loaded = map[string]*dataset{}
		for name, want := range expectedHash {
			raw, err := files.ReadFile("data/" + name)
			if err != nil {
				loadErr = err
				return
			}
			sum := sha256.Sum256(raw)
			if hex.EncodeToString(sum[:]) != want {
				loadErr = fmt.Errorf("WHO 数据校验失败: %s", name)
				return
			}
			var ds dataset
			if err := json.Unmarshal(raw, &ds); err != nil {
				loadErr = err
				return
			}
			loaded[name] = &ds
		}
	})
	return loadErr
}

func fileName(gender int, metric string) string {
	who := "boys"
	if gender == 2 {
		who = "girls"
	}
	return who + "_" + metric + "_for_age.json"
}

// At 返回月龄处的五条百分位。整月直接取表内值，月与月之间线性插值。
func At(gender int, metric string, month float64) (Point, bool) {
	if err := Load(); err != nil {
		return Point{}, false
	}
	ds := loaded[fileName(gender, metric)]
	if ds == nil || len(ds.Points) == 0 {
		return Point{}, false
	}
	pts := ds.Points
	if month <= pts[0].M {
		return pts[0], true
	}
	last := pts[len(pts)-1]
	if month >= last.M {
		return last, true
	}
	for i := 1; i < len(pts); i++ {
		if month > pts[i].M {
			continue
		}
		if month == pts[i].M || month == pts[i-1].M {
			if month == pts[i].M {
				return pts[i], true
			}
			return pts[i-1], true
		}
		span := pts[i].M - pts[i-1].M
		t := (month - pts[i-1].M) / span
		a, b := pts[i-1], pts[i]
		return Point{
			M:   month,
			P3:  a.P3 + (b.P3-a.P3)*t,
			P15: a.P15 + (b.P15-a.P15)*t,
			P50: a.P50 + (b.P50-a.P50)*t,
			P85: a.P85 + (b.P85-a.P85)*t,
			P97: a.P97 + (b.P97-a.P97)*t,
		}, true
	}
	return last, true
}

func Lines(gender int, metric string) ([]Point, string, error) {
	if err := Load(); err != nil {
		return nil, "", err
	}
	ds := loaded[fileName(gender, metric)]
	if ds == nil {
		return nil, "", fmt.Errorf("no who dataset")
	}
	return ds.Points, ds.Unit, nil
}
