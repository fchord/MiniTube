package transcode

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseDurationMs(t *testing.T) {
	cases := map[string]int{
		"":                   0,
		"N/A":                0,
		"269.417":            269417,
		"00:04:29.417000000": 269417,
		"4:29.5":             269500,
	}
	for in, want := range cases {
		if got := parseDurationMs(in); got != want {
			t.Errorf("parseDurationMs(%q)=%d want %d", in, got, want)
		}
	}
}

func TestPlaylistDurationMs(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "index.m3u8")
	body := "#EXTM3U\n#EXTINF:4.791667,\nseg_000.ts\n#EXTINF:4.000000,\nseg_001.ts\n#EXT-X-ENDLIST\n"
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	got := playlistDurationMs(p)
	if got != 8791 {
		t.Fatalf("playlistDurationMs=%d", got)
	}
}
