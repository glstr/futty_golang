// Package geocode 逆地理：经纬度 → 可读地点（Nominatim 代理 + 进程缓存）。
package geocode

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

const (
	nominatimReverseURL = "https://nominatim.openstreetmap.org/reverse"
	userAgent          = "futty_golang-baby-journal/1.0 (family private use)"
	cacheTTL            = 24 * time.Hour
	httpTimeout         = 8 * time.Second
	maxPlaceRunes       = 256
)

var coordFallbackRe = regexp.MustCompile(`^\s*-?\d+(\.\d+)?\s*,\s*-?\d+(\.\d+)?\s*$`)

type cacheEntry struct {
	place     string
	expiresAt time.Time
}

type Client struct {
	httpClient *http.Client
	mu         sync.Mutex
	cache      map[string]cacheEntry
}

var defaultClient = &Client{
	httpClient: &http.Client{Timeout: httpTimeout},
	cache:      make(map[string]cacheEntry),
}

func Default() *Client {
	return defaultClient
}

// NeedsReverse 地点文案为空或仍是「lat, lng」坐标兜底串时需要逆地理。
func NeedsReverse(location string) bool {
	loc := strings.TrimSpace(location)
	if loc == "" {
		return true
	}
	return coordFallbackRe.MatchString(loc)
}

func ValidLatLng(lat, lng float64) bool {
	if lat == 0 && lng == 0 {
		return false
	}
	return lat >= -90 && lat <= 90 && lng >= -180 && lng <= 180
}

func cacheKey(lat, lng float64) string {
	return fmt.Sprintf("%.4f,%.4f", lat, lng)
}

func truncatePlace(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	if utf8.RuneCountInString(s) <= maxPlaceRunes {
		return s
	}
	runes := []rune(s)
	return string(runes[:maxPlaceRunes])
}

type nominatimResp struct {
	DisplayName string `json:"display_name"`
	Name        string `json:"name"`
	Address     struct {
		Neighbourhood string `json:"neighbourhood"`
		Suburb        string `json:"suburb"`
		CityDistrict  string `json:"city_district"`
		District      string `json:"district"`
		City          string `json:"city"`
		Town          string `json:"town"`
		Village       string `json:"village"`
		County        string `json:"county"`
		State         string `json:"state"`
		Country       string `json:"country"`
	} `json:"address"`
}

func pickPlace(r *nominatimResp) string {
	if r == nil {
		return ""
	}
	parts := make([]string, 0, 4)
	add := func(v string) {
		v = strings.TrimSpace(v)
		if v == "" {
			return
		}
		for _, p := range parts {
			if p == v {
				return
			}
		}
		parts = append(parts, v)
	}
	add(r.Address.Neighbourhood)
	add(r.Address.Suburb)
	add(r.Address.CityDistrict)
	add(r.Address.District)
	add(r.Name)
	add(r.Address.City)
	add(r.Address.Town)
	add(r.Address.Village)
	add(r.Address.County)
	add(r.Address.State)
	if len(parts) > 0 {
		if len(parts) > 3 {
			parts = parts[:3]
		}
		return truncatePlace(strings.Join(parts, " · "))
	}
	return truncatePlace(r.DisplayName)
}

// Reverse 将经纬度转为地点文案。失败返回 error，调用方不得阻塞业务保存。
func (c *Client) Reverse(lat, lng float64) (string, error) {
	if c == nil {
		c = Default()
	}
	if !ValidLatLng(lat, lng) {
		return "", fmt.Errorf("invalid lat/lng")
	}
	key := cacheKey(lat, lng)
	now := time.Now()
	c.mu.Lock()
	if ent, ok := c.cache[key]; ok && now.Before(ent.expiresAt) {
		place := ent.place
		c.mu.Unlock()
		return place, nil
	}
	c.mu.Unlock()

	q := url.Values{}
	q.Set("format", "jsonv2")
	q.Set("lat", fmt.Sprintf("%.7f", lat))
	q.Set("lon", fmt.Sprintf("%.7f", lng))
	q.Set("accept-language", "zh-CN")
	q.Set("zoom", "16")
	req, err := http.NewRequest(http.MethodGet, nominatimReverseURL+"?"+q.Encode(), nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", err
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("nominatim status %d", resp.StatusCode)
	}
	var parsed nominatimResp
	if err := json.Unmarshal(body, &parsed); err != nil {
		return "", err
	}
	place := pickPlace(&parsed)
	if place == "" {
		return "", fmt.Errorf("empty place")
	}
	c.mu.Lock()
	c.cache[key] = cacheEntry{place: place, expiresAt: now.Add(cacheTTL)}
	c.mu.Unlock()
	return place, nil
}
