package text

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestScales(t *testing.T) {
	var ok bool
	tt := ui.NewTester(func(c *ui.Context) {
		theme := c.Theme()
		ok = Tiny(c) == theme.Rem(0.75) &&
			Small(c) == theme.Rem(0.85) &&
			Medium(c) == theme.Rem(1) &&
			Large(c) == theme.Rem(1.3) &&
			Huge(c) == theme.Rem(1.6)
		ui.Text(c, "x")
	}, 100, 100)
	tt.Frame()
	if !ok {
		t.Fatal("text scale values do not match")
	}
}

func TestLinkOpensURL(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		Link(c, "docs", "https://example.com")
	}, 200, 80)
	tt.Frame()
	if err := tt.Click("docs"); err != nil {
		t.Fatal(err)
	}
	if got := tt.OpenedURLs(); len(got) != 1 || got[0] != "https://example.com" {
		t.Fatalf("opened = %v", got)
	}
}

func TestLinkUsesPointerCursor(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		Link(c, "docs", "https://example.com")
	}, 200, 80)
	tt.Frame()
	rect, ok := tt.Find("docs")
	if !ok {
		t.Fatal("link not found")
	}
	tt.Move(rect.X+rect.W/2, rect.Y+rect.H/2)
	if got := tt.Cursor(); got != ui.CursorPointer {
		t.Fatalf("cursor = %v", got)
	}
}
