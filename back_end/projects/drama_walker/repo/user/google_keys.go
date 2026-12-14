package userrepo

import (
	"context"
	"crypto/rsa"
	"errors"
	"sync"
	"time"

	userrpc "github.com/glstr/futty_golang/back_end/projects/drama_walker/repo/user/dal/rpc"
)

var (
	ErrGoogleKid   = errors.New("未知的 kid")
	ErrGoogleCerts = errors.New("获取 Google 公钥失败")
)

const (
	googleKeysDefaultTTL = time.Hour
	googleKeysMinRefetch = time.Second
)

// GoogleKeys 按 kid 返回 Google 公钥。懒加载，按 max-age 过期；未知 kid 触发重新拉取，
// 两次拉取至少间隔 1 秒，并发请求只拉一次。
type GoogleKeys struct {
	url   string
	fetch func(ctx context.Context, url string) (userrpc.GoogleCerts, error)

	fetchMu sync.Mutex

	mu        sync.Mutex
	keys      map[string]*rsa.PublicKey
	expireAt  time.Time
	lastFetch time.Time
	lastErr   error
}

func NewGoogleKeys(url string) *GoogleKeys {
	return &GoogleKeys{url: url, fetch: userrpc.FetchGoogleCerts}
}

func (g *GoogleKeys) Key(ctx context.Context, kid string) (*rsa.PublicKey, error) {
	if pub := g.cached(kid); pub != nil {
		return pub, nil
	}
	g.fetchMu.Lock()
	defer g.fetchMu.Unlock()
	if pub := g.cached(kid); pub != nil {
		return pub, nil
	}

	g.mu.Lock()
	if time.Since(g.lastFetch) < googleKeysMinRefetch {
		pub, lastErr := g.keys[kid], g.lastErr
		g.mu.Unlock()
		if pub != nil {
			return pub, nil
		}
		if lastErr != nil {
			return nil, ErrGoogleCerts
		}
		return nil, ErrGoogleKid
	}
	g.lastFetch = time.Now()
	g.mu.Unlock()

	certs, err := g.fetch(ctx, g.url)

	g.mu.Lock()
	defer g.mu.Unlock()
	g.lastErr = err
	if err != nil {
		return nil, ErrGoogleCerts
	}
	ttl := certs.MaxAge
	if ttl <= 0 {
		ttl = googleKeysDefaultTTL
	}
	g.keys = certs.Keys
	g.expireAt = time.Now().Add(ttl)
	if pub := g.keys[kid]; pub != nil {
		return pub, nil
	}
	return nil, ErrGoogleKid
}

func (g *GoogleKeys) cached(kid string) *rsa.PublicKey {
	g.mu.Lock()
	defer g.mu.Unlock()
	if time.Now().After(g.expireAt) {
		return nil
	}
	return g.keys[kid]
}
