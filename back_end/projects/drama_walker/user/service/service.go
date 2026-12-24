package service

import (
	contentconst "github.com/glstr/futty_golang/back_end/projects/drama_walker/content/const"
	"github.com/glstr/futty_golang/back_end/projects/drama_walker/internal/account"
)

type User = account.User
type Device = account.Device
type History = account.History
type Favorite = account.Favorite
type MeResp = account.MeResp
type UserFilter = account.UserFilter
type UserView = account.UserView

var (
	ErrParamInvalid  = contentconst.ErrParamInvalid
	ErrUnauthorized  = contentconst.ErrUnauthorized
	ErrForbidden     = contentconst.ErrForbidden
	ErrNotFound      = contentconst.ErrNotFound
	ErrBadType       = contentconst.ErrBadType
	ErrConflict      = contentconst.ErrConflict
	ErrInsufficient  = contentconst.ErrInsufficient
	ErrAlreadyDone   = contentconst.ErrAlreadyDone
	ErrDailyLimit    = contentconst.ErrDailyLimit
	ErrNeedLogin     = contentconst.ErrNeedLogin
	ErrWrongPassword = contentconst.ErrWrongPassword
	ErrUserExists    = contentconst.ErrUserExists
)

// UserService 操作用户、会话、历史和收藏。
type UserService struct{}

func GetService() *UserService { return userSvc }

var userSvc = &UserService{}

func (s *UserService) RegisterDevice(platform, appVer, fingerprint string) (*Device, error) {
	return account.GetService().RegisterDevice(platform, appVer, fingerprint)
}

func (s *UserService) IssueGuest(deviceID, platform, channel string) (string, *User, int64, error) {
	return account.GetService().IssueGuest(deviceID, platform, channel)
}

func (s *UserService) Register(username, password, nickname string) (*User, error) {
	return account.GetService().Register(username, password, nickname)
}

func (s *UserService) Login(username, password string) (string, *User, int64, error) {
	return account.GetService().Login(username, password)
}

func (s *UserService) OAuthMock(provider, mockIDToken, guestToken, deviceID, platform, channel string) (string, *User, int64, error) {
	return account.GetService().OAuthMock(provider, mockIDToken, guestToken, deviceID, platform, channel)
}

func (s *UserService) Logout(token string) error {
	return account.GetService().Logout(token)
}

func (s *UserService) UserByToken(token string) (*User, error) {
	return account.GetService().UserByToken(token)
}

func (s *UserService) Me(userID uint64, deviceID string) (*MeResp, error) {
	return account.GetService().Me(userID, deviceID)
}

func (s *UserService) UpdateNickname(userID uint64, nickname string) (*User, error) {
	return account.GetService().UpdateNickname(userID, nickname)
}

func (s *UserService) SetAvatarURL(userID uint64, avatarURL string) error {
	return account.GetService().SetAvatarURL(userID, avatarURL)
}

func (s *UserService) Bindings(userID uint64) ([]account.Binding, error) {
	return account.GetService().Bindings(userID)
}

func (s *UserService) NotifyEnabled(userID uint64) (bool, error) {
	return account.GetService().NotifyEnabled(userID)
}

func (s *UserService) SetNotify(userID uint64, enabled bool) (bool, int, int, error) {
	return account.GetService().SetNotify(userID, enabled)
}

func (s *UserService) HistoryList(userID uint64, deviceID string) ([]History, error) {
	return account.GetService().HistoryList(userID, deviceID)
}

func (s *UserService) HistoryUpsert(userID uint64, deviceID string, h History) error {
	return account.GetService().HistoryUpsert(userID, deviceID, h)
}

func (s *UserService) FavoriteList(userID uint64) ([]Favorite, error) {
	return account.GetService().FavoriteList(userID)
}

func (s *UserService) FavoriteAdd(userID uint64, contentType, contentID string) error {
	return account.GetService().FavoriteAdd(userID, contentType, contentID)
}

func (s *UserService) FavoriteRemove(userID uint64, contentType, contentID string) error {
	return account.GetService().FavoriteRemove(userID, contentType, contentID)
}

func (s *UserService) FilterUsers(f UserFilter) []UserView {
	return account.GetService().FilterUsers(f)
}
