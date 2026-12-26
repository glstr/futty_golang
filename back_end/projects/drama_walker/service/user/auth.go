// Package usersvc 实现 RD006 的设备注册、游客登录、三方绑定和刷新。
package usersvc

import (
	"strconv"
	"strings"

	"github.com/glstr/futty_golang/back_end/projects/drama_walker/internal/account"
	"github.com/glstr/futty_golang/back_end/projects/drama_walker/repo/user"
)

var (
	ErrParam        = userrepo.ErrParam
	ErrNotFound     = userrepo.ErrNotFound
	ErrUnauthorized = userrepo.ErrUnauthorized
	ErrOAuth        = userrepo.ErrOAuth
)

type Device = userrepo.Device
type Session = userrepo.Session
type User = userrepo.User

type AuthService struct {
	repo   *userrepo.Repo
	google *GoogleTokenVerifier
}

func New(repo *userrepo.Repo, google *GoogleTokenVerifier) *AuthService {
	s := &AuthService{repo: repo, google: google}
	s.bindOccupiedIDs()
	return s
}

func (s *AuthService) bindOccupiedIDs() {
	if s == nil || s.repo == nil {
		return
	}
	s.repo.SetUserIDOccupied(func(id uint64) bool {
		raw, ok := account.GetService().(*account.DefaultService)
		if !ok {
			return false
		}
		return raw.UserIDOccupied(id)
	})
	s.repo.SetGuestReusable(func(userID string) bool {
		raw, ok := account.GetService().(*account.DefaultService)
		if !ok {
			return true
		}
		uid, err := strconv.ParseUint(userID, 10, 64)
		if err != nil || uid == 0 {
			return false
		}
		return raw.AccountStillGuest(uid)
	})
}

var defaultSvc = newDefault()

func newDefault() *AuthService {
	conf := LoadGoogleConf()
	return New(userrepo.NewMemory(), NewGoogleTokenVerifier(conf, userrepo.NewGoogleKeys(conf.JWKSURL)))
}

func Default() *AuthService { return defaultSvc }

func (s *AuthService) RegisterDevice(fingerprint, country, osName, appVer string) (Device, error) {
	return s.repo.RegisterDevice(fingerprint, country, osName, appVer)
}

func (s *AuthService) GuestLogin(deviceID string) (Session, error) {
	s.bindOccupiedIDs()
	sess, err := s.repo.GuestLogin(deviceID)
	if err != nil {
		return Session{}, err
	}
	s.mirror(sess, "")
	return sess, nil
}

func (s *AuthService) BindOAuth(provider, idToken, deviceID, accessToken string) (Session, error) {
	var subject string
	var ident GoogleIdentity
	var err error
	if provider == "google" {
		ident, err = s.google.Identity(idToken)
		subject = ident.Subject
	} else {
		subject, err = testSubject(provider, idToken)
	}
	if err != nil {
		return Session{}, err
	}

	var restoreUID uint64
	var prevNick, prevAvatar string
	profileApplied := false
	if provider == "google" {
		uid, terr := s.googleProfileTarget(subject, accessToken)
		if terr != nil {
			return Session{}, terr
		}
		if me, merr := account.GetService().Me(uid, ""); merr == nil {
			restoreUID, prevNick, prevAvatar = uid, me.Nickname, me.AvatarURL
		} else {
			restoreUID = uid
		}
		if err := applyGoogleProfile(uid, ident); err != nil {
			return Session{}, err
		}
		profileApplied = true
	}

	sess, err := s.repo.BindOAuth(provider, subject, deviceID, accessToken)
	if err != nil {
		if profileApplied {
			_ = account.GetService().SetThirdPartyProfile(restoreUID, prevNick, prevAvatar)
		}
		return Session{}, err
	}
	s.mirror(sess, sess.PrevToken)
	return sess, nil
}

func (s *AuthService) googleProfileTarget(subject, accessToken string) (uint64, error) {
	if bound, ok := s.repo.BoundUserID("google", subject); ok {
		uid, err := strconv.ParseUint(bound, 10, 64)
		if err != nil || uid == 0 {
			return 0, ErrUnauthorized
		}
		return uid, nil
	}
	u, err := s.repo.UserByAccess(accessToken)
	if err != nil {
		return 0, err
	}
	uid, perr := strconv.ParseUint(u.UserID, 10, 64)
	if perr != nil || uid == 0 {
		return 0, ErrUnauthorized
	}
	return uid, nil
}

func applyGoogleProfile(uid uint64, ident GoogleIdentity) error {
	if uid == 0 {
		return ErrUnauthorized
	}
	nick := ident.Name
	if nick == "" {
		nick = account.FallbackProviderNick("google", ident.Subject)
	}
	avatarURL := ident.Picture
	if !strings.HasPrefix(avatarURL, "https://") {
		url, aerr := account.SaveProviderAvatar(uid, "google")
		if aerr != nil {
			return aerr
		}
		avatarURL = url
	}
	return account.GetService().SetThirdPartyProfile(uid, nick, avatarURL)
}

func (s *AuthService) Refresh(refreshToken string) (Session, error) {
	sess, err := s.repo.Refresh(refreshToken)
	if err != nil {
		return Session{}, err
	}
	s.mirror(sess, sess.PrevToken)
	return sess, nil
}

func (s *AuthService) CurrentUser(accessToken string) (User, error) {
	return s.repo.UserByAccess(accessToken)
}

// ResolveUserID 先认 RD006 会话，失败再认账号表会话。返回数字 userID 与设备 ID。
func (s *AuthService) ResolveUserID(token string) (uint64, string, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return 0, "", ErrUnauthorized
	}
	if u, err := s.repo.UserByAccess(token); err == nil {
		uid, perr := strconv.ParseUint(u.UserID, 10, 64)
		if perr != nil || uid == 0 {
			return 0, "", ErrUnauthorized
		}
		return uid, u.DeviceID, nil
	}
	au, err := account.GetService().UserByToken(token)
	if err != nil || au == nil {
		return 0, "", ErrUnauthorized
	}
	return au.ID, "", nil
}

// OAuthMethods 返回 RD006 oauth 表里该 userID 已绑定的 google/meta。
func (s *AuthService) OAuthMethods(userID uint64) []string {
	return s.repo.MethodsByUserID(strconv.FormatUint(userID, 10))
}

func testSubject(provider, idToken string) (string, error) {
	prefix := "test-" + provider + ":"
	if strings.HasPrefix(idToken, prefix) && len(idToken) > len(prefix) {
		return idToken[len(prefix):], nil
	}
	return "", ErrOAuth
}

func (s *AuthService) mirror(sess Session, drop string) {
	raw, ok := account.GetService().(*account.DefaultService)
	if !ok {
		return
	}
	uid, err := strconv.ParseUint(sess.UserID, 10, 64)
	if err != nil {
		return
	}
	raw.MirrorRDSession(uid, sess.DeviceID, "", "", "", sess.AccountType, sess.Token, sess.ExpireAt, drop)
}
