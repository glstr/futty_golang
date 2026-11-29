package abtest

import (
	"encoding/json"

	data "github.com/glstr/futty_golang/back_end/projects/data-display/repo/abtest"
)

func (s *DefaultService) Seed() (*OKResp, error) {
	if s == nil || s.repo == nil {
		return nil, nil
	}
	layer, err := s.repo.GetLayer("default")
	if err != nil {
		return nil, err
	}
	if layer == nil {
		if _, err := s.repo.InsertLayer(&data.Layer{
			LayerKey: "default", Name: "默认层", Salt: "salt_default_v1",
			Description: "RD022 预置层，跨层正交示例用",
		}); err != nil {
			return nil, err
		}
	}
	exp, err := s.repo.GetExperiment("demo_cta")
	if err != nil {
		return nil, err
	}
	if exp == nil {
		vs := []Variant{
			{Key: "control", Name: "对照", IsControl: true, Weight: 50, Params: map[string]any{"text": "开始"}},
			{Key: "treatment", Name: "实验", IsControl: false, Weight: 50, Params: map[string]any{"text": "立即体验"}},
		}
		vj, _ := json.Marshal(vs)
		aj, _ := json.Marshal(map[string]string{})
		if _, err := s.repo.InsertExperiment(&data.Experiment{
			ExperimentKey: "demo_cta", Name: "首页 CTA 文案演示", LayerKey: "default",
			TrafficPercent: 100, ExpStatus: "debug",
			VersionsJSON: string(vj), AudienceJSON: string(aj),
		}); err != nil {
			return nil, err
		}
	}
	return &OKResp{Success: true, Message: "seed default/demo_cta ready"}, nil
}
