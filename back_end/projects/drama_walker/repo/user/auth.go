// Package userrepo 保存 RD006 的设备、用户、三方绑定和会话。
// 进程内内存实现与 sql/drama_walker_device_auth.sql 的查询语义一致；接入 MySQL 时再增加 Mysql* 与 dal。
package userrepo

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strconv"
	"strings"
	"sync"
	"time"
)

var (
	ErrParam        = errors.New("参数无效")
	ErrNotFound     = errors.New("设备不存在")
	ErrUnauthorized = errors.New("token 已过期")
	ErrOAuth        = errors.New("三方令牌校验失败")
)

type Device struct {
	DeviceID     string
	Fingerprint  string
	Country      string
	OS           string
	AppVer       string
	RegisteredAt time.Time
}

type User struct {
	UserID      string
	AccountType string
	DeviceID    string
}

type Session struct {
	Token        string
	RefreshToken string
	UserID       string
	DeviceID     string
	AccountType  string
	ExpireAt     int64
	PrevToken    string
}

type Repo struct {
	mu             sync.Mutex
	devices        map[string]*Device
	byFP           map[string]string
	users          map[string]*User
	guestByDevice  map[string]string
	oauth          map[string]string // provider|subject -> userID
	byAccess       map[string]*storedSession
	byRefresh      map[string]*storedSession
	nextDevice     int
	nextUser       uint64
	userIDOccupied func(uint64) bool
	guestReusable  func(userID string) bool
}

type storedSession struct {
	accessHash  string
	refreshHash string
	accessRaw   string
	userID      string
	deviceID    string
	expireAt    int64
}

func NewMemory() *Repo {
	return &Repo{
		devices:       map[string]*Device{},
		byFP:          map[string]string{},
		users:         map[string]*User{},
		guestByDevice: map[string]string{},
		oauth:         map[string]string{},
		byAccess:      map[string]*storedSession{},
		byRefresh:     map[string]*storedSession{},
		nextUser:      1001,
	}
}

func (r *Repo) RegisterDevice(fingerprint, country, osName, appVer string) (Device, error) {
	fingerprint = trim(fingerprint)
	if fingerprint == "" {
		return Device{}, ErrParam
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if id, ok := r.byFP[fingerprint]; ok {
		return *r.devices[id], nil
	}
	r.nextDevice++
	id := "dev_" + strconv.Itoa(r.nextDevice)
	d := &Device{
		DeviceID:     id,
		Fingerprint:  fingerprint,
		Country:      country,
		OS:           osName,
		AppVer:       appVer,
		RegisteredAt: time.Now().UTC().Truncate(time.Second),
	}
	r.devices[id] = d
	r.byFP[fingerprint] = id
	return *d, nil
}

// SetUserIDOccupied 让游客发号跳过账号表里已经占用的 userID，避免和账密账号撞号。
func (r *Repo) SetUserIDOccupied(fn func(uint64) bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.userIDOccupied = fn
}

// SetGuestReusable 让游客签发同时认账号表类型。mock 升级只改账号表，RD006 用户仍可能是 guest。
func (r *Repo) SetGuestReusable(fn func(userID string) bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.guestReusable = fn
}

func (r *Repo) GuestLogin(deviceID string) (Session, error) {
	deviceID = trim(deviceID)
	r.mu.Lock()
	defer r.mu.Unlock()
	d := r.devices[deviceID]
	if d == nil {
		return Session{}, ErrNotFound
	}
	u := r.users[r.guestByDevice[deviceID]]
	if !r.reusableGuestLocked(u) {
		u = r.allocGuestLocked(deviceID)
	}
	return r.issueLocked(u, deviceID, ""), nil
}

func (r *Repo) reusableGuestLocked(u *User) bool {
	if u == nil {
		return false
	}
	if u.AccountType != "" && u.AccountType != "guest" {
		return false
	}
	if r.guestReusable != nil && !r.guestReusable(u.UserID) {
		return false
	}
	return true
}

func (r *Repo) allocGuestLocked(deviceID string) *User {
	for {
		cand := r.nextUser
		r.nextUser++
		sid := strconv.FormatUint(cand, 10)
		if r.users[sid] != nil {
			continue
		}
		if r.userIDOccupied != nil && r.userIDOccupied(cand) {
			continue
		}
		u := &User{UserID: sid, AccountType: "guest", DeviceID: deviceID}
		r.users[sid] = u
		r.guestByDevice[deviceID] = sid
		return u
	}
}

// BoundUserID 返回该三方 subject 已绑定的 userID。
func (r *Repo) BoundUserID(provider, subject string) (string, bool) {
	provider = trim(provider)
	subject = trim(subject)
	if provider == "" || subject == "" {
		return "", false
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	uid, ok := r.oauth[provider+"|"+subject]
	if !ok || uid == "" {
		return "", false
	}
	return uid, true
}

func (r *Repo) BindOAuth(provider, subject, deviceID, accessToken string) (Session, error) {
	provider = trim(provider)
	subject = trim(subject)
	if provider == "" || subject == "" {
		return Session{}, ErrOAuth
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	key := provider + "|" + subject
	if bound, ok := r.oauth[key]; ok {
		u := r.users[bound]
		if u == nil {
			return Session{}, ErrOAuth
		}
		return r.issueLocked(u, deviceID, accessToken), nil
	}
	cur := r.userByAccessLocked(accessToken)
	if cur == nil {
		return Session{}, ErrUnauthorized
	}
	cur.AccountType = provider
	r.oauth[key] = cur.UserID
	dev := deviceID
	if dev == "" {
		dev = cur.DeviceID
	}
	return r.issueLocked(cur, dev, accessToken), nil
}

func (r *Repo) Refresh(refreshToken string) (Session, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	sess := r.byRefresh[hash(refreshToken)]
	if sess == nil {
		return Session{}, ErrUnauthorized
	}
	u := r.users[sess.userID]
	if u == nil {
		return Session{}, ErrUnauthorized
	}
	prev := sess.accessRaw
	delete(r.byAccess, sess.accessHash)
	delete(r.byRefresh, sess.refreshHash)
	out := r.issueLocked(u, sess.deviceID, "")
	out.PrevToken = prev
	return out, nil
}

func (r *Repo) MethodsByUserID(userID string) []string {
	userID = trim(userID)
	if userID == "" {
		return nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	seen := map[string]struct{}{}
	out := make([]string, 0)
	for key, uid := range r.oauth {
		if uid != userID {
			continue
		}
		provider, _, _ := strings.Cut(key, "|")
		if provider != "google" && provider != "meta" {
			continue
		}
		if _, ok := seen[provider]; ok {
			continue
		}
		seen[provider] = struct{}{}
		out = append(out, provider)
	}
	return out
}

func (r *Repo) UserByAccess(token string) (User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	u := r.userByAccessLocked(token)
	if u == nil {
		return User{}, ErrUnauthorized
	}
	return *u, nil
}

func (r *Repo) userByAccessLocked(token string) *User {
	if token == "" {
		return nil
	}
	sess := r.byAccess[hash(token)]
	if sess == nil || sess.expireAt <= time.Now().Unix() {
		return nil
	}
	return r.users[sess.userID]
}

func (r *Repo) issueLocked(u *User, deviceID, dropAccess string) Session {
	if dropAccess != "" {
		if old := r.byAccess[hash(dropAccess)]; old != nil {
			delete(r.byAccess, old.accessHash)
			delete(r.byRefresh, old.refreshHash)
		}
	}
	access := randToken(24)
	refresh := randToken(24)
	exp := time.Now().Add(2 * time.Hour).Unix()
	stored := &storedSession{
		accessHash:  hash(access),
		refreshHash: hash(refresh),
		accessRaw:   access,
		userID:      u.UserID,
		deviceID:    deviceID,
		expireAt:    exp,
	}
	r.byAccess[stored.accessHash] = stored
	r.byRefresh[stored.refreshHash] = stored
	return Session{
		Token:        access,
		RefreshToken: refresh,
		UserID:       u.UserID,
		DeviceID:     deviceID,
		AccountType:  u.AccountType,
		ExpireAt:     exp,
		PrevToken:    dropAccess,
	}
}

func hash(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func randToken(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return hex.EncodeToString([]byte(time.Now().Format(time.RFC3339Nano)))
	}
	return hex.EncodeToString(b)
}

func trim(s string) string {
	for len(s) > 0 && (s[0] == ' ' || s[0] == '\n' || s[0] == '\t') {
		s = s[1:]
	}
	for len(s) > 0 && (s[len(s)-1] == ' ' || s[len(s)-1] == '\n' || s[len(s)-1] == '\t') {
		s = s[:len(s)-1]
	}
	return s
}
