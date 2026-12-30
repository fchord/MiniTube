package httpapi_test

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestChannelListReturnsAllLongAndAudio(t *testing.T) {
	h := setup(t)
	suffix := strings.ReplaceAll(uuid.NewString(), "-", "")[:8]
	user := "clist" + suffix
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
	handle := alice.str("user", "defaultChannel", "handle")
	ctx := context.Background()
	markReady := func(kind, title string) {
		t.Helper()
		v, err := h.store.CreateVideo(ctx, chID, kind, title, "", "public", "src/"+title, 12)
		if err != nil {
			t.Fatal(err)
		}
		_, err = h.store.Pool().Exec(ctx, `UPDATE videos SET status='ready', published_at=now() WHERE id=$1`, v.ID)
		if err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 12; i++ {
		markReady("long", fmt.Sprintf("long-%02d", i))
	}
	for i := 0; i < 10; i++ {
		markReady("audio", fmt.Sprintf("audio-%02d", i))
	}
	for i := 0; i < 21; i++ {
		markReady("short", fmt.Sprintf("short-%02d", i))
	}

	ch := do(t, h.ts, http.MethodGet, "/v1/channels/"+handle, "", nil)
	if ch.StatusCode != 200 || ch.int("videoCount") != 12 || ch.int("audioCount") != 10 || ch.int("shortCount") != 21 {
		t.Fatalf("channel counts: %d %s", ch.StatusCode, ch.body)
	}

	list := do(t, h.ts, http.MethodGet, "/v1/channels/"+handle+"/videos", "", nil)
	items := list.slice("items")
	if list.StatusCode != 200 || len(items) != 22 {
		t.Fatalf("channel long+audio list should return all 22, got %d: %d %s", len(items), list.StatusCode, list.body)
	}

	capped := do(t, h.ts, http.MethodGet, "/v1/channels/"+handle+"/videos?limit=20", "", nil)
	if capped.StatusCode != 200 || len(capped.slice("items")) != 20 {
		t.Fatalf("explicit limit=20 should still cap: %d %s", capped.StatusCode, capped.body)
	}

	shorts := do(t, h.ts, http.MethodGet, "/v1/channels/"+handle+"/videos?kind=short", "", nil)
	if shorts.StatusCode != 200 || len(shorts.slice("items")) != 21 {
		t.Fatalf("channel short list should return all 21, got %d: %d %s", len(shorts.slice("items")), shorts.StatusCode, shorts.body)
	}
}
