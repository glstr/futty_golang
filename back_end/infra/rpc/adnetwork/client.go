package adnetwork

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	metaVersion = "v21.0"
	pangleURL   = "https://open-api.pangleglobal.com/union_pangle/open/api/rt/income"
)

type ReportRow struct {
	StatDate     string
	Placement    string
	Country      string
	Impressions  uint64
	Clicks       uint64
	Requests     uint64
	RevenueCents int64
	Currency     string
}

type Client struct {
	HTTP *http.Client
}

func New() *Client {
	return &Client{HTTP: &http.Client{Timeout: 25 * time.Second}}
}

func (c *Client) Fetch(ctx context.Context, network string, cred map[string]string, start, end string) ([]ReportRow, error) {
	switch network {
	case "meta":
		return c.fetchMeta(ctx, cred, start, end)
	case "tiktok":
		return c.fetchTikTok(ctx, cred, start, end)
	default:
		return nil, fmt.Errorf("还没有实现媒体 %s 的拉取", network)
	}
}

func (c *Client) httpClient() *http.Client {
	if c != nil && c.HTTP != nil {
		return c.HTTP
	}
	return http.DefaultClient
}

func (c *Client) fetchMeta(ctx context.Context, cred map[string]string, start, end string) ([]ReportRow, error) {
	appID := strings.TrimSpace(cred["app_id"])
	token := strings.TrimSpace(cred["access_token"])
	if appID == "" || token == "" {
		return nil, fmt.Errorf("Meta 需要 app_id 和 access_token")
	}
	body, err := c.getMeta(ctx, appID, token, start, end, "")
	if err != nil {
		return nil, err
	}
	rows, queryID, err := ParseMeta(body)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 && queryID != "" {
		body, err = c.getMeta(ctx, appID, token, start, end, queryID)
		if err != nil {
			return nil, err
		}
		rows, _, err = ParseMeta(body)
		if err != nil {
			return nil, err
		}
		if len(rows) == 0 {
			return nil, fmt.Errorf("Meta 报表还在生成，请稍后再拉")
		}
	}
	return rows, nil
}

func (c *Client) getMeta(ctx context.Context, appID, token, start, end, queryID string) ([]byte, error) {
	q := url.Values{}
	q.Set("access_token", token)
	var rawURL string
	if queryID == "" {
		q.Set("metrics", "['fb_ad_network_revenue','fb_ad_network_imp','fb_ad_network_click','fb_ad_network_request']")
		q.Set("breakdowns", "['country']")
		q.Set("aggregation_period", "day")
		q.Set("since", start)
		q.Set("until", end)
		q.Set("limit", "2000")
		rawURL = fmt.Sprintf("https://graph.facebook.com/%s/%s/adnetworkanalytics?%s", metaVersion, url.PathEscape(appID), q.Encode())
	} else {
		q.Set("query_ids", "['"+queryID+"']")
		rawURL = fmt.Sprintf("https://graph.facebook.com/%s/%s/adnetworkanalytics_results?%s", metaVersion, url.PathEscape(appID), q.Encode())
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.httpClient().Do(req)
	if err != nil {
		return nil, fmt.Errorf("Meta 请求失败")
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		if msg := graphError(b); msg != "" {
			return nil, fmt.Errorf("Meta: %s", msg)
		}
		return nil, fmt.Errorf("Meta HTTP %d", resp.StatusCode)
	}
	return b, nil
}

func graphError(b []byte) string {
	var wrap struct {
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if json.Unmarshal(b, &wrap) == nil && wrap.Error != nil {
		return wrap.Error.Message
	}
	return ""
}

type metaResult struct {
	Time       string `json:"time"`
	Metric     string `json:"metric"`
	Value      string `json:"value"`
	Breakdowns []struct {
		Key   string `json:"key"`
		Value string `json:"value"`
	} `json:"breakdowns"`
}

func ParseMeta(body []byte) ([]ReportRow, string, error) {
	if msg := graphError(body); msg != "" {
		return nil, "", fmt.Errorf("Meta: %s", msg)
	}
	var root struct {
		Data []struct {
			QueryID string       `json:"query_id"`
			Results []metaResult `json:"results"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &root); err != nil {
		return nil, "", fmt.Errorf("Meta 响应无法解析")
	}
	queryID := ""
	grouped := map[string]*ReportRow{}
	var order []string
	for _, block := range root.Data {
		if block.QueryID != "" {
			queryID = block.QueryID
		}
		for _, item := range block.Results {
			date := item.Time
			if len(date) >= 10 {
				date = date[:10]
			}
			country := ""
			for _, b := range item.Breakdowns {
				if b.Key == "country" {
					country = strings.ToUpper(b.Value)
				}
			}
			key := date + "|" + country
			row := grouped[key]
			if row == nil {
				row = &ReportRow{StatDate: date, Country: country, Currency: "USD"}
				grouped[key] = row
				order = append(order, key)
			}
			n, _ := strconv.ParseFloat(item.Value, 64)
			switch item.Metric {
			case "fb_ad_network_revenue":
				row.RevenueCents = int64(math.Round(n * 100))
			case "fb_ad_network_imp":
				row.Impressions = uint64(math.Round(n))
			case "fb_ad_network_click":
				row.Clicks = uint64(math.Round(n))
			case "fb_ad_network_request":
				row.Requests = uint64(math.Round(n))
			}
		}
	}
	out := make([]ReportRow, 0, len(order))
	for _, key := range order {
		out = append(out, *grouped[key])
	}
	return out, queryID, nil
}

func (c *Client) fetchTikTok(ctx context.Context, cred map[string]string, start, end string) ([]ReportRow, error) {
	userID := strings.TrimSpace(cred["user_id"])
	roleID := strings.TrimSpace(cred["role_id"])
	key := strings.TrimSpace(cred["security_key"])
	if userID == "" || roleID == "" || key == "" {
		return nil, fmt.Errorf("TikTok 需要 user_id、role_id 和 security_key")
	}
	tz := strings.TrimSpace(cred["time_zone"])
	if tz == "" {
		tz = "8"
	}
	cur := strings.ToLower(strings.TrimSpace(cred["currency"]))
	if cur == "" {
		cur = "usd"
	}
	days, err := eachDay(start, end)
	if err != nil {
		return nil, err
	}
	var all []ReportRow
	for _, day := range days {
		params := map[string]string{
			"user_id":   userID,
			"role_id":   roleID,
			"timestamp": strconv.FormatInt(time.Now().Unix(), 10),
			"version":   "2.0",
			"date":      day,
			"time_zone": tz,
			"currency":  cur,
			"sign_type": "MD5",
		}
		sign := SignPangle(params, key)
		q := url.Values{}
		for k, v := range params {
			q.Set(k, v)
		}
		q.Set("sign", sign)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, pangleURL+"?"+q.Encode(), nil)
		if err != nil {
			return nil, err
		}
		resp, err := c.httpClient().Do(req)
		if err != nil {
			return nil, fmt.Errorf("TikTok 请求失败")
		}
		b, readErr := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
		resp.Body.Close()
		if readErr != nil {
			return nil, readErr
		}
		if resp.StatusCode >= 400 {
			return nil, fmt.Errorf("TikTok HTTP %d", resp.StatusCode)
		}
		rows, err := ParsePangle(b, day)
		if err != nil {
			return all, err
		}
		all = append(all, rows...)
	}
	return all, nil
}

func SignPangle(params map[string]string, securityKey string) string {
	keys := make([]string, 0, len(params))
	for k, v := range params {
		if k == "sign" || v == "" {
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, k+"="+params[k])
	}
	sum := md5.Sum([]byte(strings.Join(parts, "&") + securityKey))
	return hex.EncodeToString(sum[:])
}

type flexNum float64

func (n *flexNum) UnmarshalJSON(b []byte) error {
	s := strings.TrimSpace(string(b))
	if s == "null" || s == `""` || s == "" {
		return nil
	}
	s = strings.Trim(s, `"`)
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return err
	}
	*n = flexNum(f)
	return nil
}

func ParsePangle(body []byte, fallbackDate string) ([]ReportRow, error) {
	var root struct {
		Code    json.RawMessage                  `json:"code"`
		Message string                           `json:"message"`
		Data    map[string][]map[string]flexHold `json:"data"`
	}
	if err := json.Unmarshal(body, &root); err != nil {
		return nil, fmt.Errorf("TikTok 响应无法解析")
	}
	if !pangleOK(root.Code) {
		msg := root.Message
		if msg == "" {
			msg = "拉取失败"
		}
		return nil, fmt.Errorf("TikTok: %s", msg)
	}
	var out []ReportRow
	for day, items := range root.Data {
		if len(day) < 10 {
			day = fallbackDate
		} else {
			day = day[:10]
		}
		for _, item := range items {
			row := ReportRow{
				StatDate:     day,
				Placement:    holdString(item["ad_slot_id"]),
				Country:      strings.ToUpper(holdString(item["region"])),
				Impressions:  uint64(math.Round(float64(item["show"].n))),
				Clicks:       uint64(math.Round(float64(item["click"].n))),
				Requests:     uint64(math.Round(float64(item["request"].n))),
				RevenueCents: int64(math.Round(float64(item["revenue"].n) * 100)),
				Currency:     strings.ToUpper(holdString(item["currency"])),
			}
			if row.Currency == "" {
				row.Currency = "USD"
			}
			out = append(out, row)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].StatDate == out[j].StatDate {
			return out[i].Country < out[j].Country
		}
		return out[i].StatDate < out[j].StatDate
	})
	return out, nil
}

type flexHold struct {
	raw string
	n   flexNum
}

func (h *flexHold) UnmarshalJSON(b []byte) error {
	h.raw = strings.Trim(strings.TrimSpace(string(b)), `"`)
	var n flexNum
	if err := n.UnmarshalJSON(b); err == nil {
		h.n = n
	}
	return nil
}

func holdString(h flexHold) string {
	if h.raw == "null" {
		return ""
	}
	if _, err := strconv.ParseFloat(h.raw, 64); err == nil {
		if f, err := strconv.ParseFloat(h.raw, 64); err == nil && f == math.Trunc(f) {
			return strconv.FormatInt(int64(f), 10)
		}
	}
	return h.raw
}

func pangleOK(raw json.RawMessage) bool {
	s := strings.Trim(strings.TrimSpace(string(raw)), `"`)
	return s == "100" || s == "0" || s == ""
}

func eachDay(start, end string) ([]string, error) {
	s, err := time.Parse("2006-01-02", start)
	if err != nil {
		return nil, fmt.Errorf("开始日期无效")
	}
	e, err := time.Parse("2006-01-02", end)
	if err != nil {
		return nil, fmt.Errorf("结束日期无效")
	}
	if e.Before(s) {
		return nil, fmt.Errorf("结束日期不能早于开始日期")
	}
	var out []string
	for !s.After(e) {
		out = append(out, s.Format("2006-01-02"))
		s = s.AddDate(0, 0, 1)
		if len(out) > 31 {
			return nil, fmt.Errorf("一次最多拉取 31 天")
		}
	}
	return out, nil
}
