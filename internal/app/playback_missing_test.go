package app

import (
	"testing"

	"github.com/EchoMusicApp/Echo-Music/internal/player"
	"github.com/EchoMusicApp/Echo-Music/internal/youtube"
	"github.com/EchoMusicApp/Echo-Music/internal/ytdlp"
)

func TestSkipUnplayableDoesNotAdvanceOnMissingDependencies(t *testing.T) {
	items := []youtube.MusicItem{
		{VideoID: "vid1", Title: "Track One"},
		{VideoID: "vid2", Title: "Track Two"},
	}

	for _, rawErr := range []string{player.ErrNoFFmpeg.Error(), ytdlp.ErrMissing.Error()} {
		a := newTestApp(t)
		a.queue.replace(items[0], items, 0, "Test")
		a.current = items[0]
		a.rawPlayErr = rawErr
		a.playErr = "missing playback tool"

		a.skipUnplayable(items[0])

		if a.current.VideoID != "vid1" || a.queue.index != 0 {
			t.Fatalf("skipUnplayable advanced queue on missing dependency %q: current=%q index=%d",
				rawErr, a.current.VideoID, a.queue.index)
		}
	}
}

func TestIsMissingPlaybackDependency(t *testing.T) {
	if !isMissingPlaybackDependency(player.ErrNoFFmpeg.Error()) {
		t.Fatal("expected ErrNoFFmpeg to be treated as missing dependency")
	}
	if !isMissingPlaybackDependency(ytdlp.ErrMissing.Error()) {
		t.Fatal("expected ytdlp.ErrMissing to be treated as missing dependency")
	}
	if isMissingPlaybackDependency("ffmpeg stopped: HTTP error 403 Forbidden") {
		t.Fatal("stream HTTP error should not be treated as missing dependency")
	}
}
