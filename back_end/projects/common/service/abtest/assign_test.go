package abtest

import (
	"fmt"
	"testing"
)

func TestBucketStable(t *testing.T) {
	a := bucket("user_1", "salt_a")
	b := bucket("user_1", "salt_a")
	if a != b {
		t.Fatalf("unstable bucket")
	}
	c := bucket("user_1", "salt_b")
	if a == c {
		t.Fatalf("different salt should change bucket often; got same %d", a)
	}
}

func TestAssignInLayerMutex(t *testing.T) {
	exps := []*ExperimentView{
		{
			ID: 1, ExperimentKey: "e1", LayerKey: "L", TrafficPercent: 100,
			Versions: []Variant{
				{Key: "c", IsControl: true, Weight: 1, Params: map[string]any{"v": 1}},
				{Key: "t", Weight: 1, Params: map[string]any{"v": 2}},
			},
		},
		{
			ID: 2, ExperimentKey: "e2", LayerKey: "L", TrafficPercent: 100,
			Versions: []Variant{
				{Key: "c", IsControl: true, Weight: 1},
				{Key: "t", Weight: 1},
			},
		},
	}
	hitBoth := 0
	for i := 0; i < 500; i++ {
		id := fmt.Sprintf("u_%d", i)
		a := assignInLayer(id, "layer_salt", exps)
		if a == nil {
			continue
		}
		// second call with only remaining would be wrong; mutex means only first segment gets traffic
		if a.ExperimentKey == "e2" {
			hitBoth++
		}
	}
	if hitBoth != 0 {
		t.Fatalf("e2 should get 0 traffic when e1 takes 100%%, got %d", hitBoth)
	}
}

func TestCrossLayerIndependent(t *testing.T) {
	e1 := []*ExperimentView{{
		ID: 1, ExperimentKey: "ui_exp", LayerKey: "ui", TrafficPercent: 100,
		Versions: []Variant{{Key: "c", IsControl: true, Weight: 1}, {Key: "t", Weight: 1}},
	}}
	e2 := []*ExperimentView{{
		ID: 1, ExperimentKey: "pay_exp", LayerKey: "pay", TrafficPercent: 100,
		Versions: []Variant{{Key: "c", IsControl: true, Weight: 1}, {Key: "t", Weight: 1}},
	}}
	both := 0
	for i := 0; i < 200; i++ {
		id := fmt.Sprintf("x_%d", i)
		a1 := assignInLayer(id, "salt_ui", e1)
		a2 := assignInLayer(id, "salt_pay", e2)
		if a1 != nil && a2 != nil {
			both++
		}
	}
	if both < 150 {
		t.Fatalf("cross-layer should often double-hit; got %d/200", both)
	}
}

func TestAudienceMatch(t *testing.T) {
	if !audienceMatch(nil, map[string]string{"country": "US"}) {
		t.Fatal("empty need should match")
	}
	if !audienceMatch(map[string]string{"country": "US"}, map[string]string{"country": "US"}) {
		t.Fatal("should match")
	}
	if audienceMatch(map[string]string{"country": "US"}, map[string]string{"country": "CN"}) {
		t.Fatal("should not match")
	}
}

func TestPickVariantWeights(t *testing.T) {
	vs := []Variant{
		{Key: "c", IsControl: true, Weight: 1},
		{Key: "t", Weight: 1},
	}
	counts := map[string]int{}
	for b := uint32(0); b < 100; b++ {
		v := pickVariantByWeight(vs, b, 100)
		if v != nil {
			counts[v.Key]++
		}
	}
	if counts["c"] == 0 || counts["t"] == 0 {
		t.Fatalf("both variants should get traffic: %#v", counts)
	}
}
