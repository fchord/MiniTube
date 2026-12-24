package ident

import (
	"crypto/rand"
	"fmt"
	"net/mail"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

const VideoIDLen = 10
const videoIDAlphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"

var (
	nameRE    = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_]{2,31}$`)
	videoIDRE = regexp.MustCompile(`^[A-Za-z0-9]{10}$`)
)

func ValidVideoID(s string) bool {
	return videoIDRE.MatchString(s)
}

func NewVideoID() string {
	out := make([]byte, VideoIDLen)
	buf := make([]byte, VideoIDLen)
	for {
		if _, err := rand.Read(buf); err != nil {
			panic("video id: " + err.Error())
		}
		ok := true
		for i := 0; i < VideoIDLen; i++ {
			if buf[i] >= 248 {
				ok = false
				break
			}
			out[i] = videoIDAlphabet[int(buf[i])%62]
		}
		if ok {
			return string(out)
		}
	}
}

func NormalizeUsername(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", fmt.Errorf("请填写用户名")
	}
	n := utf8.RuneCountInString(s)
	if n < 2 || n > 32 {
		return "", fmt.Errorf("用户名须为 2–32 个字符")
	}
	if s == "." || s == ".." {
		return "", fmt.Errorf("该用户名不可用")
	}
	if reservedUsername(s) {
		return "", fmt.Errorf("该用户名不可用")
	}
	for _, r := range s {
		if !usernameRuneOK(r) {
			return "", fmt.Errorf("用户名含有不能使用的字符")
		}
	}
	return s, nil
}

func usernameRuneOK(r rune) bool {
	if r == '_' || r == '-' {
		return true
	}
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}

func reservedUsername(s string) bool {
	_, ok := usernameReserved[strings.ToLower(s)]
	if ok {
		return true
	}
	_, ok = usernameReserved[s]
	return ok
}

var usernameReserved = map[string]struct{}{
	"admin": {}, "administrator": {}, "root": {}, "system": {}, "official": {},
	"login": {}, "logout": {}, "register": {}, "signup": {}, "signin": {}, "settings": {},
	"static": {}, "api": {}, "v1": {}, "www": {}, "mail": {}, "ftp": {}, "help": {}, "about": {},
	"support": {}, "webmaster": {}, "security": {}, "null": {}, "undefined": {}, "true": {}, "false": {},
	"watch": {}, "shorts": {}, "live": {}, "lives": {}, "compose": {}, "feed": {}, "publish": {},
	"post": {}, "posts": {}, "user": {}, "users": {}, "me": {}, "channel": {}, "channels": {},
	"video": {}, "videos": {}, "healthz": {}, "readyz": {}, "assets": {}, "public": {},
	"登录": {}, "注册": {}, "管理": {}, "管理员": {}, "官方": {},
}

func NormalizeHandle(s string) (string, error) {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "@")
	s = strings.ToLower(s)
	if !nameRE.MatchString(s) {
		return "", fmt.Errorf("频道地址须为 3–32 个字符，字母开头，只能含字母、数字、下划线")
	}
	return s, nil
}

func NormalizeEmail(s string) (string, error) {
	s = strings.TrimSpace(s)
	addr, err := mail.ParseAddress(s)
	if err != nil || addr.Address == "" || !strings.Contains(addr.Address, ".") {
		return "", fmt.Errorf("邮箱格式不正确")
	}
	return strings.ToLower(addr.Address), nil
}

func NormalizeNickname(s, fallback string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		s = fallback
	}
	n := utf8.RuneCountInString(s)
	if n > 64 {
		return "", fmt.Errorf("昵称不能超过 64 个字符")
	}
	return s, nil
}

func ValidPassword(s string) error {
	if len(s) < 8 || len(s) > 128 {
		return fmt.Errorf("密码须为 8–128 个字符")
	}
	return nil
}

func ValidBio(s string) error {
	if utf8.RuneCountInString(s) > 2000 {
		return fmt.Errorf("简介不能超过 2000 个字符")
	}
	return nil
}

func ValidChannelName(s string) error {
	n := utf8.RuneCountInString(strings.TrimSpace(s))
	if n < 1 || n > 64 {
		return fmt.Errorf("频道名须为 1–64 个字符")
	}
	return nil
}

func HandleFromUsername(username string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(username) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '_':
			b.WriteRune(r)
		case r == '-':
			b.WriteByte('_')
		}
	}
	if h, err := NormalizeHandle(b.String()); err == nil {
		return h
	}
	return UniqueHandle("u")
}

func UniqueHandle(base string) string {
	suffix := make([]byte, 2)
	_, _ = rand.Read(suffix)
	if len(base) > 27 {
		base = base[:27]
	}
	return fmt.Sprintf("%s_%x", base, suffix)
}
