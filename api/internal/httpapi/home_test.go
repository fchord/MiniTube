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
	if page.StatusCode != 200 || !strings.Contains(page.body, "/v1/feed/home") || !strings.Contains(page.body, `id="recLongTop"`) || !strings.Contains(page.body, `class="ch-section is-empty"`) || !strings.Contains(page.body, "media-face") || !strings.Contains(page.body, "repeat(4, minmax(0, 1fr))") || !strings.Contains(page.body, "minmax(200px, 1fr)") || !strings.Contains(page.body, "min-width: 641px") {
		t.Fatalf("home page recommend: %d", page.StatusCode)
	}
	if strings.Contains(page.body, "home-links") || strings.Contains(page.body, "订阅时间线") {
		t.Fatalf("home still has nav links")
	}

	longs := do(t, h.ts, http.MethodGet, "/v1/feed/home?kind=long&limit=20", "", nil)
	if longs.StatusCode != 200 {
		t.Fatalf("home long: %d %s", longs.StatusCode, longs.body)
	}
	longBody := longs.body
	if !strings.Contains(longBody, longID) || !strings.Contains(longBody, audioID) {
		t.Fatalf("expected public long+audio in home feed: %s", longBody)
	}
	if strings.Contains(longBody, shortID) {
		t.Fatalf("short leaked into long feed: %s", longBody)
	}
	if strings.Contains(longBody, privID) {
		t.Fatalf("private video in home feed: %s", longBody)
	}

	shorts := do(t, h.ts, http.MethodGet, "/v1/feed/home?kind=short&limit=20", "", nil)
	if shorts.StatusCode != 200 || !strings.Contains(shorts.body, shortID) || strings.Contains(shorts.body, longID) {
		t.Fatalf("home short: %d %s", shorts.StatusCode, shorts.body)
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
