// Package userrpc 请求用户领域依赖的外部服务，并把返回转换成领域内使用的对象。
package userrpc

import (
	"context"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"strconv"
	"strings"
	"time"
)

var certsClient = &http.Client{
	Timeout:   5 * time.Second,
	Transport: &http.Transport{Proxy: http.ProxyFromEnvironment},
}

// GoogleCerts 是一次 JWKS 拉取结果；MaxAge 为 0 表示响应没有 Cache-Control: max-age。
type GoogleCerts struct {
	Keys   map[string]*rsa.PublicKey
	MaxAge time.Duration
}

type jwkSet struct {
	Keys []struct {
		Kty string `json:"kty"`
		Kid string `json:"kid"`
		N   string `json:"n"`
		E   string `json:"e"`
	} `json:"keys"`
}

// FetchGoogleCerts GET JWKS 地址，只保留 kty=RSA 且 n、e 可解析的公钥。
func FetchGoogleCerts(ctx context.Context, url string) (GoogleCerts, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return GoogleCerts{}, err
	}
	resp, err := certsClient.Do(req)
	if err != nil {
		return GoogleCerts{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return GoogleCerts{}, fmt.Errorf("jwks status %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return GoogleCerts{}, err
	}
	var set jwkSet
	if err := json.Unmarshal(body, &set); err != nil {
		return GoogleCerts{}, err
	}
	keys := make(map[string]*rsa.PublicKey, len(set.Keys))
	for _, k := range set.Keys {
		if k.Kty != "RSA" || k.Kid == "" {
			continue
		}
		pub, err := rsaKey(k.N, k.E)
		if err != nil {
			continue
		}
		keys[k.Kid] = pub
	}
	if len(keys) == 0 {
		return GoogleCerts{}, fmt.Errorf("jwks has no rsa key")
	}
	return GoogleCerts{Keys: keys, MaxAge: maxAge(resp.Header.Get("Cache-Control"))}, nil
}

func rsaKey(n, e string) (*rsa.PublicKey, error) {
	nb, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(n, "="))
	if err != nil || len(nb) == 0 {
		return nil, fmt.Errorf("bad n")
	}
	eb, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(e, "="))
	if err != nil || len(eb) == 0 || len(eb) > 4 {
		return nil, fmt.Errorf("bad e")
	}
	exp := 0
	for _, b := range eb {
		exp = exp<<8 | int(b)
	}
	if exp < 3 {
		return nil, fmt.Errorf("bad e")
	}
	return &rsa.PublicKey{N: new(big.Int).SetBytes(nb), E: exp}, nil
}

func maxAge(cacheControl string) time.Duration {
	for _, part := range strings.Split(cacheControl, ",") {
		part = strings.TrimSpace(part)
		if !strings.HasPrefix(strings.ToLower(part), "max-age=") {
			continue
		}
		sec, err := strconv.Atoi(part[len("max-age="):])
		if err != nil || sec <= 0 {
			return 0
		}
		return time.Duration(sec) * time.Second
	}
	return 0
}
