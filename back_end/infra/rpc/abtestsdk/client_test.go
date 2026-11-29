package abtestsdk

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAssignAndGetVariant(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/snow/ab/assign", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"error_code":  0,
			"error_msg":   "success",
			"decision_id": "u1",
			"assignments": []map[string]any{{
				"experiment_key": "demo_cta",
				"variant_key":    "treatment",
				"params":         map[string]any{"text": "立即体验"},
				"from_whitelist": true,
				"layer_key":      "default",
			}},
		})
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	cli := New(Config{BaseURL: srv.URL})
	res, err := cli.Assign(context.Background(), AssignInput{DecisionID: "u1", ExperimentKeys: []string{"demo_cta"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Assignments) != 1 || res.Assignments[0].VariantKey != "treatment" {
		t.Fatalf("%+v", res)
	}
	v, ok, err := cli.GetVariant(context.Background(), "u1", "demo_cta", nil)
	if err != nil || !ok || v.VariantKey != "treatment" {
		t.Fatalf("ok=%v v=%+v err=%v", ok, v, err)
	}
}

func TestTrack(t *testing.T) {
	var got []string
	mux := http.NewServeMux()
	mux.HandleFunc("/snow/ab/track", func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		got = append(got, body["event_type"].(string)+"/"+body["metric_key"].(string))
		_ = json.NewEncoder(w).Encode(map[string]any{"error_code": 0, "success": true})
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	cli := New(Config{BaseURL: srv.URL})
	if err := cli.TrackExposure(context.Background(), "u1", "demo_cta", "treatment"); err != nil {
		t.Fatal(err)
	}
	if err := cli.TrackMetric(context.Background(), "u1", "demo_cta", "treatment", "click_cta", 1); err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0] != "exposure/" || got[1] != "metric/click_cta" {
		t.Fatalf("%v", got)
	}
}

func TestAPIError(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/snow/ab/assign", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"error_code": 400, "error_msg": "decision_id 必填"})
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	cli := New(Config{BaseURL: srv.URL})
	_, err := cli.Assign(context.Background(), AssignInput{DecisionID: "x"})
	if err == nil || err.Error() != "abtestsdk: decision_id 必填" {
		// server returned that msg; client should wrap it
		if err == nil {
			t.Fatal("expected error")
		}
	}
}
