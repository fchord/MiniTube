package httpapi_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestRegisterSharedEmailChineseUsername(t *testing.T) {
	h := setup(t)
	suffix := strings.ReplaceAll(uuid.NewString(), "-", "")[:8]
	shared := "shared" + suffix + "@example.com"
	ascii := "reg" + suffix
	zh := "测试用户" + suffix[:4]

	a := do(t, h.ts, http.MethodPost, "/v1/auth/register", "", map[string]string{
		"username": ascii, "email": shared, "password": "password12", "passwordConfirm": "password12",
	})
	if a.StatusCode != http.StatusCreated {
		t.Fatalf("ascii register: %d %s", a.StatusCode, a.body)
	}
	b := do(t, h.ts, http.MethodPost, "/v1/auth/register", "", map[string]string{
		"username": zh, "email": shared, "password": "password99", "passwordConfirm": "password99",
	})
	if b.StatusCode != http.StatusCreated {
		t.Fatalf("chinese register: %d %s", b.StatusCode, b.body)
	}
	if b.str("user", "username") != zh {
		t.Fatalf("username not preserved: %s", b.body)
	}

	mismatch := do(t, h.ts, http.MethodPost, "/v1/auth/register", "", map[string]string{
		"username": "xx" + suffix, "email": "x" + shared, "password": "password12", "passwordConfirm": "password99",
	})
	if mismatch.StatusCode != http.StatusBadRequest || !strings.Contains(mismatch.body, "两次密码不一致") {
		t.Fatalf("confirm mismatch: %d %s", mismatch.StatusCode, mismatch.body)
	}
	reserved := do(t, h.ts, http.MethodPost, "/v1/auth/register", "", map[string]string{
		"username": "admin", "email": "adm" + shared, "password": "password12", "passwordConfirm": "password12",
	})
	if reserved.StatusCode != http.StatusBadRequest || !strings.Contains(reserved.body, "该用户名不可用") {
		t.Fatalf("reserved: %d %s", reserved.StatusCode, reserved.body)
	}
	shortZH := "张" + suffix[:2]
	two := do(t, h.ts, http.MethodPost, "/v1/auth/register", "", map[string]string{
		"username": shortZH, "email": "zs" + shared, "password": "password12", "passwordConfirm": "password12",
	})
	if two.StatusCode != http.StatusCreated {
		t.Fatalf("short chinese %s: %d %s", shortZH, two.StatusCode, two.body)
	}

	loginA := do(t, h.ts, http.MethodPost, "/v1/auth/login", "", map[string]string{
		"identifier": ascii, "password": "password12",
	})
	if loginA.StatusCode != 200 || loginA.str("user", "username") != ascii {
		t.Fatalf("login ascii: %d %s", loginA.StatusCode, loginA.body)
	}
	loginB := do(t, h.ts, http.MethodPost, "/v1/auth/login", "", map[string]string{
		"identifier": zh, "password": "password99",
	})
	if loginB.StatusCode != 200 || loginB.str("user", "username") != zh {
		t.Fatalf("login chinese: %d %s", loginB.StatusCode, loginB.body)
	}
	byMail := do(t, h.ts, http.MethodPost, "/v1/auth/login", "", map[string]string{
		"identifier": shared, "password": "password12",
	})
	if byMail.StatusCode != http.StatusUnauthorized {
		t.Fatalf("email login should fail: %d %s", byMail.StatusCode, byMail.body)
	}

	tokA := h.mail.Token(shared)
	if tokA == "" {
		t.Fatal("missing verify token")
	}
	if do(t, h.ts, http.MethodPost, "/v1/auth/verify-email", "", map[string]string{"token": tokA}).StatusCode != 204 {
		t.Fatal("verify last shared-email token")
	}

	loginPage := do(t, h.ts, http.MethodGet, "/login", "", nil)
	if loginPage.StatusCode != 200 || !strings.Contains(loginPage.body, "用户名") {
		t.Fatalf("login page: %d", loginPage.StatusCode)
	}
	if !strings.Contains(loginPage.body, "defaultChannel") || !strings.Contains(loginPage.body, "goAfterLogin") {
		t.Fatal("login page should send a successful login to the default channel")
	}
}
