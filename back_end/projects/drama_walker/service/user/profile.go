package usersvc

import (
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/glstr/futty_golang/back_end/projects/drama_walker/internal/account"
	"github.com/glstr/futty_golang/back_end/projects/drama_walker/repo/user"
)

var (
	ErrNickname    = errors.New("昵称须为 1～20 个字符")
	ErrGuestNotify = errors.New("游客不能设置通知开关")
	ErrNotifyParam = errors.New("参数无效")
	ErrAvatarType  = userrepo.ErrAvatarType
	ErrAvatarSize  = userrepo.ErrAvatarSize
	ErrAvatarMiss  = userrepo.ErrAvatarMiss
	ErrAvatarNone  = userrepo.ErrAvatarNone
)

type Binding = account.Binding
type ProfileMe = account.MeResp

func NormalizeNickname(raw string) (string, error) {
	nick := strings.TrimSpace(raw)
	n := utf8.RuneCountInString(nick)
	if n < 1 || n > 20 {
		return "", ErrNickname
	}
	return nick, nil
}

func LoadProfile(token, deviceHeader string) (*ProfileMe, error) {
	uid, deviceID, err := Default().ResolveUserID(token)
	if err != nil {
		return nil, ErrUnauthorized
	}
	if deviceID == "" {
		deviceID = deviceHeader
	}
	me, err := account.GetService().Me(uid, deviceID)
	if err != nil {
		return nil, err
	}
	me.Bindings = mergeBindings(uid, me.Bindings)
	if me.Bindings == nil {
		me.Bindings = []Binding{}
	}
	return me, nil
}

func UpdateNickname(token, raw string) (nickname, avatarURL string, err error) {
	uid, _, err := Default().ResolveUserID(token)
	if err != nil {
		return "", "", ErrUnauthorized
	}
	nick, err := NormalizeNickname(raw)
	if err != nil {
		return "", "", err
	}
	u, err := account.GetService().UpdateNickname(uid, nick)
	if err != nil {
		return "", "", err
	}
	return u.Nickname, u.AvatarURL, nil
}

func UploadAvatar(token string, data []byte) (nickname, avatarURL string, err error) {
	uid, _, err := Default().ResolveUserID(token)
	if err != nil {
		return "", "", ErrUnauthorized
	}
	if len(data) == 0 {
		return "", "", ErrAvatarMiss
	}
	_, url, err := userrepo.SaveAvatar(uid, data)
	if err != nil {
		return "", "", err
	}
	if err := account.GetService().SetAvatarURL(uid, url); err != nil {
		return "", "", err
	}
	me, err := account.GetService().Me(uid, "")
	if err != nil {
		return "", "", err
	}
	return me.Nickname, me.AvatarURL, nil
}

func ReadAvatarFile(name string) ([]byte, string, error) {
	return userrepo.ReadAvatar(name)
}

func SetNotify(token string, enabled *bool) (notify bool, reward int, coins int, err error) {
	if enabled == nil {
		return false, 0, 0, ErrNotifyParam
	}
	uid, _, err := Default().ResolveUserID(token)
	if err != nil {
		return false, 0, 0, ErrUnauthorized
	}
	me, err := account.GetService().Me(uid, "")
	if err != nil {
		return false, 0, 0, err
	}
	if me.AccountType == "guest" || me.AccountType == "" {
		return false, 0, 0, ErrGuestNotify
	}
	return account.GetService().SetNotify(uid, *enabled)
}

func mergeBindings(userID uint64, base []Binding) []Binding {
	out := make([]Binding, 0, len(base)+2)
	seen := map[string]struct{}{}
	for _, b := range base {
		if b.Method == "" {
			continue
		}
		if _, ok := seen[b.Method]; ok {
			continue
		}
		seen[b.Method] = struct{}{}
		out = append(out, b)
	}
	for _, method := range Default().OAuthMethods(userID) {
		if _, ok := seen[method]; ok {
			continue
		}
		seen[method] = struct{}{}
		out = append(out, Binding{Method: method})
	}
	return out
}
