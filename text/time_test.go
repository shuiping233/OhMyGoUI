package text

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestTimeRendersRelativeText(t *testing.T) {
	at := time.Now().Add(-2 * time.Hour)
	tt := ui.NewTester(func(c *ui.Context) {
		TimeMuted(c, at).FontSize(Small(c))
	}, 300, 80)
	tt.Frame()
	if !tt.HasText(HumanizeTime(at)) {
		t.Fatalf("texts = %v", tt.Texts())
	}
}

func TestZeroTimeRendersEmpty(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		Time(c, time.Time{})
	}, 100, 40)
	tt.Frame()
	for _, value := range tt.Texts() {
		if value != "" {
			t.Fatalf("texts = %v", tt.Texts())
		}
	}
}
