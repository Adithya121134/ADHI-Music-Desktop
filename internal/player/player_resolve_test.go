package player

import (
	"context"
	"errors"
	"testing"
)

func TestResolveFFmpegMissingDoesNotPermanentlyPoisonPlayer(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	p := &Player{}

	_, err := p.resolveFFmpeg(context.Background())
	if !errors.Is(err, ErrNoFFmpeg) {
		t.Fatalf("expected ErrNoFFmpeg, got %v", err)
	}
	if p.lookDone {
		t.Fatal("lookDone must remain false after ErrNoFFmpeg so a later PATH update can recover")
	}
}
