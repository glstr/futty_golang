// Package abtestsdk is the HTTP client SDK for RD022 A/B assign & track.
package abtestsdk

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type Config struct {
	BaseURL    string
	HTTPClient *http.Client
	Timeout    time.Duration
}

type Client struct {
	base   string
	client *http.Client
}

func New(cfg Config) *Client {
	base := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	hc := cfg.HTTPClient
	if hc == nil {
		to := cfg.Timeout
		if to <= 0 {
			to = 8 * time.Second
		}
		hc = &http.Client{Timeout: to}
	}
	return &Client{base: base, client: hc}
}

type Assignment struct {
	ExperimentKey string         `json:"experiment_key"`
	VariantKey    string         `json:"variant_key"`
	Params        map[string]any `json:"params"`
	FromWhitelist bool           `json:"from_whitelist"`
	LayerKey      string         `json:"layer_key"`
}

type AssignInput struct {
	DecisionID     string            `json:"decision_id"`
	Attrs          map[string]string `json:"attrs,omitempty"`
	ExperimentKeys []string          `json:"experiment_keys,omitempty"`
	AutoExpose     bool              `json:"auto_expose"`
}

type AssignResult struct {
	DecisionID  string       `json:"decision_id"`
	Assignments []Assignment `json:"assignments"`
}

func (c *Client) postJSON(ctx context.Context, path string, body any, out any) error {
	if c == nil || c.base == "" {
		return fmt.Errorf("abtestsdk: BaseURL 未配置")
	}
	b, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base+path, bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	var env struct {
		ErrorCode int             `json:"error_code"`
		ErrorMsg  string          `json:"error_msg"`
		Raw       json.RawMessage `json:"-"`
	}
	if err := json.Unmarshal(data, &env); err != nil {
		return fmt.Errorf("abtestsdk: 响应不是 JSON: %w", err)
	}
	if env.ErrorCode != 0 {
		msg := env.ErrorMsg
		if msg == "" {
			msg = fmt.Sprintf("error_code=%d", env.ErrorCode)
		}
		return fmt.Errorf("abtestsdk: %s", msg)
	}
	if out == nil {
		return nil
	}
	if err := json.Unmarshal(data, out); err != nil {
		return err
	}
	return nil
}

// Assign fetches experiment group membership for a decision_id.
func (c *Client) Assign(ctx context.Context, in AssignInput) (*AssignResult, error) {
	if strings.TrimSpace(in.DecisionID) == "" {
		return nil, fmt.Errorf("abtestsdk: decision_id 必填")
	}
	var out AssignResult
	if err := c.postJSON(ctx, "/snow/ab/assign", in, &out); err != nil {
		return nil, err
	}
	if out.Assignments == nil {
		out.Assignments = []Assignment{}
	}
	return &out, nil
}

// GetVariant returns the assignment for one experiment, if any.
func (c *Client) GetVariant(ctx context.Context, decisionID, experimentKey string, attrs map[string]string) (*Assignment, bool, error) {
	res, err := c.Assign(ctx, AssignInput{
		DecisionID:     decisionID,
		Attrs:          attrs,
		ExperimentKeys: []string{experimentKey},
		AutoExpose:     false,
	})
	if err != nil {
		return nil, false, err
	}
	for i := range res.Assignments {
		if res.Assignments[i].ExperimentKey == experimentKey {
			a := res.Assignments[i]
			return &a, true, nil
		}
	}
	return nil, false, nil
}

type trackBody struct {
	DecisionID    string `json:"decision_id"`
	ExperimentKey string `json:"experiment_key"`
	VariantKey    string `json:"variant_key"`
	EventType     string `json:"event_type"`
	MetricKey     string `json:"metric_key"`
	Value         int64  `json:"value"`
}

func (c *Client) TrackExposure(ctx context.Context, decisionID, experimentKey, variantKey string) error {
	return c.postJSON(ctx, "/snow/ab/track", trackBody{
		DecisionID: decisionID, ExperimentKey: experimentKey, VariantKey: variantKey,
		EventType: "exposure", Value: 1,
	}, &struct {
		Success bool `json:"success"`
	}{})
}

func (c *Client) TrackMetric(ctx context.Context, decisionID, experimentKey, variantKey, metricKey string, value int64) error {
	if strings.TrimSpace(metricKey) == "" {
		return fmt.Errorf("abtestsdk: metric_key 必填")
	}
	if value == 0 {
		value = 1
	}
	return c.postJSON(ctx, "/snow/ab/track", trackBody{
		DecisionID: decisionID, ExperimentKey: experimentKey, VariantKey: variantKey,
		EventType: "metric", MetricKey: metricKey, Value: value,
	}, &struct {
		Success bool `json:"success"`
	}{})
}
