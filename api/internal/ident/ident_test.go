package ident

import (
	"strings"
	"testing"
)

func TestNewVideoID(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 40; i++ {
		id := NewVideoID()
		if !ValidVideoID(id) {
			t.Fatalf("invalid %q", id)
		}
		if seen[id] {
			t.Fatalf("duplicate %q", id)
		}
		seen[id] = true
	}
	if ValidVideoID("short") || ValidVideoID("997c1363-5883-4a74-a78a-4cd06653aee9") || ValidVideoID("abcdefghij!") {
		t.Fatal("rejected ids must not pass")
	}
	if strings.ContainsAny(NewVideoID(), "-_") {
		t.Fatal("video id must be alphanumerics only")
	}
}

func TestNormalizeUsername(t *testing.T) {
	ok, err := NormalizeUsername("Alice_1")
	if err != nil || ok != "Alice_1" {
		t.Fatalf("got %q %v", ok, err)
	}
	if _, err := NormalizeUsername("你"); err == nil {
		t.Fatal("1-rune username should fail")
	}
	if got, err := NormalizeUsername("张三"); err != nil || got != "张三" {
		t.Fatalf("2-rune chinese: %q %v", got, err)
	}
	if got, err := NormalizeUsername("1abc"); err != nil || got != "1abc" {
		t.Fatalf("digit start: %q %v", got, err)
	}
	if got, err := NormalizeUsername("hello-world"); err != nil || got != "hello-world" {
		t.Fatalf("hyphen: %q %v", got, err)
	}
	if _, err := NormalizeUsername("admin"); err == nil {
		t.Fatal("reserved admin")
	}
	if _, err := NormalizeUsername("Login"); err == nil {
		t.Fatal("reserved login")
	}
	if _, err := NormalizeUsername("测 试"); err == nil {
		t.Fatal("space in username should fail")
	}
	if _, err := NormalizeUsername("a@b"); err == nil {
		t.Fatal("@ should fail")
	}
	if _, err := NormalizeUsername("😀三"); err == nil {
		t.Fatal("emoji username should fail")
	}
	zh, err := NormalizeUsername("测试用户甲")
	if err != nil || zh != "测试用户甲" {
		t.Fatalf("chinese username: %q %v", zh, err)
	}
	if h := HandleFromUsername("hello-world"); h != "hello_world" {
		t.Fatalf("handle from hyphen: %q", h)
	}
	if h := HandleFromUsername("测试用户甲"); len(h) < 3 {
		t.Fatalf("handle from chinese: %q", h)
	}
}

func TestNormalizeHandle(t *testing.T) {
	ok, err := NormalizeHandle("@Food")
	if err != nil || ok != "food" {
		t.Fatalf("got %q %v", ok, err)
	}
}

func TestNormalizeEmail(t *testing.T) {
	ok, err := NormalizeEmail("  A@B.COM ")
	if err != nil || ok != "a@b.com" {
		t.Fatalf("got %q %v", ok, err)
	}
	if _, err := NormalizeEmail("not-an-email"); err == nil {
		t.Fatal("expected error")
	}
}
