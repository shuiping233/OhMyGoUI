package text

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestTimeRendersRelativeText(t *testing.T) {
	at := time.Now().Add(-2 * time.Hour)
	tt := ui.NewTester(func() {
		TimeMuted(at).Style(s.FontSize(Small()))
	}, 300, 80)
	tt.Frame()
	if !tt.HasText(HumanizeTime(at)) {
		t.Fatalf("texts = %v", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Fatalf("untracked reads: %v", u)
	}
}

func TestZeroTimeRendersEmpty(t *testing.T) {
	tt := ui.NewTester(func() {
		Time(time.Time{})
	}, 100, 40)
	tt.Frame()
	for _, value := range tt.Texts() {
		if value != "" {
			t.Fatalf("texts = %v", tt.Texts())
		}
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Fatalf("untracked reads: %v", u)
	}
}
