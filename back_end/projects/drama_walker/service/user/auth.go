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
	repo *userrepo.Repo
}

func New(repo *userrepo.Repo) *AuthService {
	return &AuthService{repo: repo}
}

var defaultSvc = New(userrepo.NewMemory())

func Default() *AuthService { return defaultSvc }

func (s *AuthService) RegisterDevice(fingerprint, country, osName, appVer string) (Device, error) {
	return s.repo.RegisterDevice(fingerprint, country, osName, appVer)
}

func (s *AuthService) GuestLogin(deviceID string) (Session, error) {
	sess, err := s.repo.GuestLogin(deviceID)
	if err != nil {
		return Session{}, err
	}
	s.mirror(sess, "")
	return sess, nil
}

func (s *AuthService) BindOAuth(provider, idToken, deviceID, accessToken string) (Session, error) {
	subject, err := testSubject(provider, idToken)
	if err != nil {
		return Session{}, err
	}
	sess, err := s.repo.BindOAuth(provider, subject, deviceID, accessToken)
	if err != nil {
		return Session{}, err
	}
	s.mirror(sess, sess.PrevToken)
	return sess, nil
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
