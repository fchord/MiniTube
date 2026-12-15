package httpapi_test

import (
	"bytes"
	"context"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"minitube/api/internal/transcode"
)

func makeTestAudio(t *testing.T) string {
	t.Helper()
	out := filepath.Join(t.TempDir(), "tone.mp3")
	cmd := exec.Command("ffmpeg", "-y",
		"-f", "lavfi", "-i", "sine=frequency=440:duration=1",
		"-c:a", "libmp3lame", "-b:a", "64k",
		out,
	)
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("ffmpeg audio: %v", err)
	}
	return out
}

func makeTestCover(t *testing.T) []byte {
	t.Helper()
	out := filepath.Join(t.TempDir(), "cover.jpg")
	cmd := exec.Command("ffmpeg", "-y",
		"-f", "lavfi", "-i", "color=c=red:s=64x64:d=1",
		"-frames:v", "1", "-q:v", "3",
		out,
	)
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("ffmpeg cover: %v", err)
	}
	raw, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestAudioVOD(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not installed")
	}
	h := setup(t)
	suffix := strings.ReplaceAll(uuid.NewString(), "-", "")[:8]
	user := "auser" + suffix
	email := user + "@example.com"
	alice := mustRegister(t, h, user, email, "password12")
	tok := h.mail.Token(email)
	vr := do(t, h.ts, http.MethodPost, "/v1/auth/verify-email", "", map[string]string{"token": tok})
	if vr.StatusCode != http.StatusNoContent {
		t.Fatalf("verify: %d %s", vr.StatusCode, vr.body)
	}
	chID := alice.str("user", "defaultChannel", "id")
	clip := makeTestAudio(t)
	raw, err := os.ReadFile(clip)
	if err != nil {
		t.Fatal(err)
	}
	bad := do(t, h.ts, http.MethodPost, "/v1/videos", alice.str("accessToken"), map[string]any{
		"channelId": chID, "title": "x", "kind": "podcast", "mimeType": "audio/mpeg", "filename": "a.mp3", "size": len(raw),
	})
	if bad.StatusCode != http.StatusBadRequest {
		t.Fatalf("bad kind: %d %s", bad.StatusCode, bad.body)
	}
	created := do(t, h.ts, http.MethodPost, "/v1/videos", alice.str("accessToken"), map[string]any{
		"channelId":  chID,
		"title":      "测试音频",
		"kind":       "audio",
		"mimeType":   "audio/mpeg",
		"filename":   "tone.mp3",
		"size":       len(raw),
		"visibility": "public",
	})
	if created.StatusCode != http.StatusCreated || created.str("video", "kind") != "audio" {
		t.Fatalf("create: %d %s", created.StatusCode, created.body)
	}
	videoID := created.str("video", "id")
	putVideoChunks(t, h.ts.URL, alice.str("accessToken"), videoID, raw)
	cover := makeTestCover(t)
	req, err := http.NewRequest(http.MethodPut, h.ts.URL+"/v1/videos/"+videoID+"/cover", bytes.NewReader(cover))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+alice.str("accessToken"))
	req.Header.Set("Content-Type", "image/jpeg")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("cover: %d", res.StatusCode)
	}
	done := do(t, h.ts, http.MethodPost, "/v1/videos/"+videoID+"/complete-upload", alice.str("accessToken"), nil)
	if done.StatusCode != http.StatusAccepted {
		t.Fatalf("complete: %d %s", done.StatusCode, done.body)
	}
	v, err := h.store.GetVideo(context.Background(), videoID)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	if err := transcode.Process(ctx, h.store, h.uploads, v); err != nil {
		t.Fatalf("transcode: %v", err)
	}
	got := do(t, h.ts, http.MethodGet, "/v1/videos/"+videoID, "", nil)
	if got.StatusCode != 200 || got.str("status") != "ready" || got.str("kind") != "audio" {
		t.Fatalf("ready: %d %s", got.StatusCode, got.body)
	}
	if got.str("thumbnailUrl") == "" {
		t.Fatalf("thumbnail missing: %s", got.body)
	}
	pb := do(t, h.ts, http.MethodGet, "/v1/videos/"+videoID+"/playback", "", nil)
	if pb.StatusCode != 200 || pb.str("codec") != "audio" || pb.str("masterPlaylistUrl") == "" {
		t.Fatalf("playback: %d %s", pb.StatusCode, pb.body)
	}
	handle := alice.str("user", "defaultChannel", "handle")
	list := do(t, h.ts, http.MethodGet, "/v1/channels/"+handle+"/videos", "", nil)
	items := list.slice("items")
	if list.StatusCode != 200 || len(items) != 1 {
		t.Fatalf("channel list: %d %s", list.StatusCode, list.body)
	}
	item, _ := items[0].(map[string]any)
	if item["kind"] != "audio" {
		t.Fatalf("channel list kind: %s", list.body)
	}
}
