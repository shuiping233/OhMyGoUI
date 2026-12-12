package text

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestScales(t *testing.T) {
	var ok bool
	tt := ui.NewTester(func() {
		th := theme()
		ok = Tiny() == th.Rem(0.75) &&
			Small() == th.Rem(0.85) &&
			Medium() == th.Rem(1) &&
			Large() == th.Rem(1.3) &&
			Huge() == th.Rem(1.6)
		ui.Text("x")
	}, 100, 100)
	tt.Frame()
	if !ok {
		t.Fatal("text scale values do not match")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Fatalf("untracked reads: %v", u)
	}
}

func TestLinkOpensURL(t *testing.T) {
	tt := ui.NewTester(func() {
		Link("docs", "https://example.com")
	}, 200, 80)
	tt.Frame()
	if err := tt.Click("docs"); err != nil {
		t.Fatal(err)
	}
	if got := tt.OpenedURLs(); len(got) != 1 || got[0] != "https://example.com" {
		t.Fatalf("opened = %v", got)
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Fatalf("untracked reads: %v", u)
	}
}

func TestLinkUsesPointerCursor(t *testing.T) {
	tt := ui.NewTester(func() {
		Link("docs", "https://example.com")
	}, 200, 80)
	tt.Frame()
	rect, ok := tt.Find("docs")
	if !ok {
		t.Fatal("link not found")
	}
	tt.MoveTo(ui.Point{X: rect.X + rect.W/2, Y: rect.Y + rect.H/2})
	if got := tt.Cursor(); got != s.CursorPointer {
		t.Fatalf("cursor = %v", got)
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Fatalf("untracked reads: %v", u)
	}
}
