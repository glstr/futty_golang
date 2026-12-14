package usersvc

import (
	"os"
	"strings"
)

const defaultGoogleJWKSURL = "https://www.googleapis.com/oauth2/v3/certs"

// GoogleConf 是 Google 登录配置，进程启动时从环境变量读一次，改配置需重启。
type GoogleConf struct {
	ClientID  string
	JWKSURL   string
	TestToken bool
}

func LoadGoogleConf() GoogleConf {
	jwks := strings.TrimSpace(os.Getenv("DRAMA_WALKER_GOOGLE_JWKS_URL"))
	if jwks == "" {
		jwks = defaultGoogleJWKSURL
	}
	return GoogleConf{
		ClientID:  strings.TrimSpace(os.Getenv("DRAMA_WALKER_GOOGLE_CLIENT_ID")),
		JWKSURL:   jwks,
		TestToken: switchOn(os.Getenv("DRAMA_WALKER_GOOGLE_TEST_TOKEN")),
	}
}

func switchOn(v string) bool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "on", "1", "true":
		return true
	}
	return false
}
