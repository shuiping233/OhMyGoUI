package style

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestRadiusLevels(t *testing.T) {
	var (
		base    float32
		control float32
		overlay float32
		media   float32
		pill    float32
	)
	tt := ui.NewTester(func() {
		base = theme().Radius
		control = DefaultRadius()
		overlay = OverlayRadius()
		media = MediaRadius()
		pill = PillRadius()
	}, 100, 100)
	tt.Frame()

	if control != base {
		t.Fatalf("default radius = %v, theme radius = %v", control, base)
	}
	if overlay != base+6 {
		t.Fatalf("overlay radius = %v, want %v", overlay, base+6)
	}
	if media != base-2 {
		t.Fatalf("media radius = %v, want %v", media, base-2)
	}
	if pill != 999 {
		t.Fatalf("pill radius = %v, want 999", pill)
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Fatalf("untracked reads: %v", u)
	}
}
