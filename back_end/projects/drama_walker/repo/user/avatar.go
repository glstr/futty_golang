package userrepo

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/glstr/futty_golang/back_end/infra/utils"
)

const maxAvatarBytes = 2 * 1024 * 1024

var (
	ErrAvatarType = errors.New("头像仅支持 JPG、PNG、WEBP")
	ErrAvatarSize = errors.New("头像不能超过 2MB")
	ErrAvatarMiss = errors.New("请选择头像文件")
	ErrAvatarNone = errors.New("头像不存在")
)

func avatarDir() string {
	return filepath.Join(utils.ResolveDataDir(), "drama_walker", "avatars")
}

func DetectAvatarExt(data []byte) (ext, contentType string, err error) {
	if len(data) == 0 {
		return "", "", ErrAvatarMiss
	}
	if len(data) > maxAvatarBytes {
		return "", "", ErrAvatarSize
	}
	if len(data) >= 3 && data[0] == 0xFF && data[1] == 0xD8 && data[2] == 0xFF {
		return "jpg", "image/jpeg", nil
	}
	if len(data) >= 4 && data[0] == 0x89 && data[1] == 0x50 && data[2] == 0x4E && data[3] == 0x47 {
		return "png", "image/png", nil
	}
	if len(data) >= 12 && string(data[0:4]) == "RIFF" && string(data[8:12]) == "WEBP" {
		return "webp", "image/webp", nil
	}
	return "", "", ErrAvatarType
}

func SaveAvatar(userID uint64, data []byte) (fileName, avatarURL string, err error) {
	ext, _, err := DetectAvatarExt(data)
	if err != nil {
		return "", "", err
	}
	dir := avatarDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", "", err
	}
	fileName = fmt.Sprintf("%d_%s.%s", userID, randHex(4), ext)
	path := filepath.Join(dir, fileName)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return "", "", err
	}
	return fileName, "/drama_walker/profile/avatar_file/" + fileName, nil
}

func ReadAvatar(name string) (data []byte, contentType string, err error) {
	name = strings.TrimSpace(name)
	if name == "" || strings.Contains(name, "..") || strings.ContainsAny(name, `/\`) {
		return nil, "", ErrAvatarNone
	}
	base := filepath.Base(name)
	if base != name {
		return nil, "", ErrAvatarNone
	}
	path := filepath.Join(avatarDir(), base)
	data, err = os.ReadFile(path)
	if err != nil {
		return nil, "", ErrAvatarNone
	}
	_, contentType, derr := DetectAvatarExt(data)
	if derr != nil {
		switch strings.ToLower(filepath.Ext(base)) {
		case ".jpg", ".jpeg":
			contentType = "image/jpeg"
		case ".png":
			contentType = "image/png"
		case ".webp":
			contentType = "image/webp"
		default:
			return nil, "", ErrAvatarNone
		}
	}
	return data, contentType, nil
}

func randHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return hex.EncodeToString([]byte("avatar"))
	}
	return hex.EncodeToString(b)
}
