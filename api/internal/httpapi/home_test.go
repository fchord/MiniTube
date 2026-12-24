package httpapi_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestHomeRecommendFeed(t *testing.T) {
	h := setup(t)
	suffix := strings.ReplaceAll(uuid.NewString(), "-", "")[:8]
	user := "hrec" + suffix
	email := user + "@example.com"
	alice := mustRegister(t, h, user, email, "password12")
	tok := h.mail.Token(email)
	vr := do(t, h.ts, http.MethodPost, "/v1/auth/verify-email", "", map[string]string{"token": tok})
	if vr.StatusCode != http.StatusNoContent {
		t.Fatalf("verify: %d %s", vr.StatusCode, vr.body)
	}
	chID, err := uuid.Parse(alice.str("user", "defaultChannel", "id"))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	markReady := func(kind, title, vis string) string {
		t.Helper()
		v, err := h.store.CreateVideo(ctx, chID, kind, title, "", vis, "src/"+title, 12)
		if err != nil {
			t.Fatal(err)
		}
		_, err = h.store.Pool().Exec(ctx, `UPDATE videos SET status='ready', published_at=now() WHERE id=$1`, v.ID)
		if err != nil {
			t.Fatal(err)
		}
		return v.ID
	}
	longID := markReady("long", "home-long", "public")
	audioID := markReady("audio", "home-audio", "public")
	shortID := markReady("short", "home-short", "public")
	privID := markReady("long", "home-private", "private")

	page := do(t, h.ts, http.MethodGet, "/", "", nil)
	if page.StatusCode != 200 || !strings.Contains(page.body, "/v1/feed/home") || !strings.Contains(page.body, `id="recLongTop"`) || !strings.Contains(page.body, `class="ch-section is-empty"`) || !strings.Contains(page.body, "media-face") || !strings.Contains(page.body, "repeat(4, minmax(0, 1fr))") || !strings.Contains(page.body, "minmax(200px, 1fr)") || !strings.Contains(page.body, "min-width: 641px") || !strings.Contains(page.body, "thumb-kind res") || !strings.Contains(page.body, ">HD<") || !strings.Contains(page.body, ">4K<") {
		t.Fatalf("home page recommend: %d", page.StatusCode)
	}
	if strings.Contains(page.body, "home-links") || strings.Contains(page.body, "订阅时间线") {
		t.Fatalf("home still has nav links")
	}

	longBody := drainHomeFeed(t, h, "long")
	if !strings.Contains(longBody, longID) || !strings.Contains(longBody, audioID) {
		t.Fatalf("expected public long+audio in home feed")
	}
	if strings.Contains(longBody, shortID) {
		t.Fatalf("short leaked into long feed")
	}
	if strings.Contains(longBody, privID) {
		t.Fatalf("private video in home feed")
	}

	shortBody := drainHomeFeed(t, h, "short")
	if !strings.Contains(shortBody, shortID) || strings.Contains(shortBody, longID) {
		t.Fatalf("home short missing or leaked long")
	}

	excl := do(t, h.ts, http.MethodGet, "/v1/feed/home?kind=long&limit=20&exclude="+longID, "", nil)
	if excl.StatusCode != 200 || strings.Contains(excl.body, longID) {
		t.Fatalf("exclude: %d %s", excl.StatusCode, excl.body)
	}

	bad := do(t, h.ts, http.MethodGet, "/v1/feed/home?kind=live", "", nil)
	if bad.StatusCode != 400 {
		t.Fatalf("bad kind: %d %s", bad.StatusCode, bad.body)
	}
}

func drainHomeFeed(t *testing.T, h harness, kind string) string {
	t.Helper()
	var b strings.Builder
	exclude := ""
	for i := 0; i < 40; i++ {
		q := "/v1/feed/home?kind=" + kind + "&limit=50"
		if exclude != "" {
			q += "&exclude=" + exclude
		}
		res := do(t, h.ts, http.MethodGet, q, "", nil)
		if res.StatusCode != 200 {
			t.Fatalf("home %s: %d %s", kind, res.StatusCode, res.body)
		}
		b.WriteString(res.body)
		items := res.slice("items")
		if len(items) == 0 {
			break
		}
		ids := make([]string, 0, len(items))
		if exclude != "" {
			ids = append(ids, exclude)
		}
		for _, it := range items {
			m, _ := it.(map[string]any)
			id, _ := m["id"].(string)
			if id != "" {
				ids = append(ids, id)
			}
		}
		exclude = strings.Join(ids, ",")
		if len(items) < 50 {
			break
		}
	}
	return b.String()
}
