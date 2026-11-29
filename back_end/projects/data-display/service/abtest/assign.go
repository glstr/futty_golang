package abtest

import (
	"encoding/json"
	"hash/fnv"
	"sort"
)

type Variant struct {
	Key       string         `json:"key"`
	Name      string         `json:"name"`
	IsControl bool           `json:"is_control"`
	Weight    uint32         `json:"weight"`
	Params    map[string]any `json:"params"`
}

func bucket(decisionID, salt string) uint32 {
	h := fnv.New64a()
	_, _ = h.Write([]byte(decisionID))
	_, _ = h.Write([]byte("|"))
	_, _ = h.Write([]byte(salt))
	return uint32(h.Sum64() % 10000)
}

func parseVariants(raw string) ([]Variant, error) {
	var vs []Variant
	if err := json.Unmarshal([]byte(raw), &vs); err != nil {
		return nil, err
	}
	return vs, nil
}

func parseAudience(raw string) (map[string]string, error) {
	if raw == "" || raw == "{}" {
		return map[string]string{}, nil
	}
	var m map[string]string
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return nil, err
	}
	if m == nil {
		m = map[string]string{}
	}
	return m, nil
}

func audienceMatch(need, attrs map[string]string) bool {
	if len(need) == 0 {
		return true
	}
	for k, v := range need {
		if attrs[k] != v {
			return false
		}
	}
	return true
}

func pickVariantByWeight(vs []Variant, localBucket uint32, width uint32) *Variant {
	if len(vs) == 0 || width == 0 {
		return nil
	}
	var total uint32
	for _, v := range vs {
		total += v.Weight
	}
	if total == 0 {
		return nil
	}
	pos := localBucket % width
	// Map pos in [0,width) onto weights
	acc := uint32(0)
	for i := range vs {
		seg := width * vs[i].Weight / total
		if i == len(vs)-1 {
			// last takes remainder
			if pos >= acc {
				return &vs[i]
			}
			break
		}
		if pos < acc+seg {
			return &vs[i]
		}
		acc += seg
	}
	return &vs[len(vs)-1]
}

// assignInLayer picks at most one experiment in the layer (mutual exclusion).
// experiments must be sorted by ID ascending and already filtered to candidates.
func assignInLayer(decisionID, salt string, experiments []*ExperimentView) *Assignment {
	if len(experiments) == 0 {
		return nil
	}
	b := bucket(decisionID, salt)
	var cursor uint32
	for _, exp := range experiments {
		width := exp.TrafficPercent * 100
		if width == 0 {
			continue
		}
		if cursor >= 10000 {
			break
		}
		end := cursor + width
		if end > 10000 {
			end = 10000
			width = end - cursor
		}
		if b >= cursor && b < end {
			local := b - cursor
			v := pickVariantByWeight(exp.Versions, local, width)
			if v == nil {
				return nil
			}
			return &Assignment{
				ExperimentKey: exp.ExperimentKey,
				VariantKey:    v.Key,
				Params:        v.Params,
				FromWhitelist: false,
				LayerKey:      exp.LayerKey,
			}
		}
		cursor = end
	}
	return nil
}

func sortByID(exps []*ExperimentView) {
	sort.Slice(exps, func(i, j int) bool { return exps[i].ID < exps[j].ID })
}
