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
	tt := ui.NewTester(func(c *ui.Context) {
		base = c.Theme().Radius
		control = DefaultRadius(c)
		overlay = OverlayRadius(c)
		media = MediaRadius(c)
		pill = PillRadius(c)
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
}
