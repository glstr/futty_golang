package usersvc

import (
	"context"
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/glstr/futty_golang/back_end/projects/drama_walker/repo/user"
)

var (
	ErrGoogleNotConfigured = errors.New("未配置 Google Client ID")
	ErrGoogleToken         = errors.New("Google 令牌校验失败")
	ErrTestTokenDisabled   = errors.New("测试令牌已关闭")
)

const (
	googleTestPrefix = "test-google:"
	googleClockSkew  = 30 * time.Second
)

var googleIssuers = map[string]bool{
	"accounts.google.com":         true,
	"https://accounts.google.com": true,
}

type googleKeySource interface {
	Key(ctx context.Context, kid string) (*rsa.PublicKey, error)
}

// GoogleTokenVerifier 把 Google id_token 校验成 sub。测试令牌只在开关打开时可用。
type GoogleTokenVerifier struct {
	conf GoogleConf
	keys googleKeySource
	now  func() time.Time
}

func NewGoogleTokenVerifier(conf GoogleConf, keys googleKeySource) *GoogleTokenVerifier {
	return &GoogleTokenVerifier{conf: conf, keys: keys, now: time.Now}
}

type googleHeader struct {
	Alg string `json:"alg"`
	Kid string `json:"kid"`
}

type googleClaims struct {
	Iss     string          `json:"iss"`
	Aud     json.RawMessage `json:"aud"`
	Exp     *float64        `json:"exp"`
	Sub     string          `json:"sub"`
	Name    string          `json:"name"`
	Picture string          `json:"picture"`
}

// GoogleIdentity 是校验通过后的 Google 身份与可选资料。
type GoogleIdentity struct {
	Subject string
	Name    string
	Picture string
}

// Subject 的校验顺序固定：测试令牌分流 → Client ID 是否配置 → JWT 校验，保证 2003 / 2001 / 2002 可区分。
func (v *GoogleTokenVerifier) Subject(idToken string) (string, error) {
	id, err := v.Identity(idToken)
	if err != nil {
		return "", err
	}
	return id.Subject, nil
}

// Identity 沿用 Subject 的校验顺序，成功后再取出 JWT 的 name、picture。测试令牌没有这两项。
func (v *GoogleTokenVerifier) Identity(idToken string) (GoogleIdentity, error) {
	idToken = strings.TrimSpace(idToken)
	if strings.HasPrefix(idToken, googleTestPrefix) {
		if !v.conf.TestToken {
			return GoogleIdentity{}, ErrTestTokenDisabled
		}
		subject := idToken[len(googleTestPrefix):]
		if subject == "" {
			return GoogleIdentity{}, ErrOAuth
		}
		return GoogleIdentity{Subject: subject}, nil
	}
	if v.conf.ClientID == "" {
		return GoogleIdentity{}, ErrGoogleNotConfigured
	}

	parts := strings.Split(idToken, ".")
	if len(parts) != 3 {
		return GoogleIdentity{}, tokenErr("格式错误")
	}
	var head googleHeader
	if err := decodeSegment(parts[0], &head); err != nil {
		return GoogleIdentity{}, tokenErr("格式错误")
	}
	if head.Alg != "RS256" {
		return GoogleIdentity{}, tokenErr("不支持的算法")
	}
	if head.Kid == "" {
		return GoogleIdentity{}, tokenErr(userrepo.ErrGoogleKid.Error())
	}
	pub, err := v.keys.Key(context.Background(), head.Kid)
	if err != nil {
		if errors.Is(err, userrepo.ErrGoogleKid) {
			return GoogleIdentity{}, tokenErr(userrepo.ErrGoogleKid.Error())
		}
		return GoogleIdentity{}, tokenErr(userrepo.ErrGoogleCerts.Error())
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || len(sig) == 0 {
		return GoogleIdentity{}, tokenErr("签名无效")
	}
	digest := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if rsa.VerifyPKCS1v15(pub, crypto.SHA256, digest[:], sig) != nil {
		return GoogleIdentity{}, tokenErr("签名无效")
	}

	var claims googleClaims
	if err := decodeSegment(parts[1], &claims); err != nil {
		return GoogleIdentity{}, tokenErr("格式错误")
	}
	if !googleIssuers[claims.Iss] {
		return GoogleIdentity{}, tokenErr("iss 不是 Google")
	}
	if !audMatches(claims.Aud, v.conf.ClientID) {
		return GoogleIdentity{}, tokenErr("aud 不匹配")
	}
	if claims.Exp == nil || time.Unix(int64(*claims.Exp), 0).Add(googleClockSkew).Before(v.now()) {
		return GoogleIdentity{}, tokenErr("令牌已过期")
	}
	if strings.TrimSpace(claims.Sub) == "" {
		return GoogleIdentity{}, tokenErr("sub 为空")
	}
	return GoogleIdentity{
		Subject: claims.Sub,
		Name:    strings.TrimSpace(claims.Name),
		Picture: strings.TrimSpace(claims.Picture),
	}, nil
}

func tokenErr(reason string) error {
	return fmt.Errorf("%w：%s", ErrGoogleToken, reason)
}

func decodeSegment(seg string, out any) error {
	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(seg, "="))
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, out)
}

func audMatches(raw json.RawMessage, clientID string) bool {
	var one string
	if json.Unmarshal(raw, &one) == nil {
		return one == clientID
	}
	var many []string
	if json.Unmarshal(raw, &many) == nil {
		for _, a := range many {
			if a == clientID {
				return true
			}
		}
	}
	return false
}
