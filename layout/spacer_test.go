package layout

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestSpacerPushesRowEdges(t *testing.T) {
	tt := ui.NewTester(func() {
		RowGap(GapFlush()).Style(s.Width(s.Fill)).Children(func() {
			ui.Text("start")
			Spacer()
			ui.Text("end")
		})
	}, 400, 100)
	tt.Frame()

	start, ok := tt.Find("start")
	if !ok {
		t.Fatal("start not found")
	}
	end, ok := tt.Find("end")
	if !ok {
		t.Fatal("end not found")
	}
	if start.X > 4 {
		t.Fatalf("start x = %.2f, want near 0", start.X)
	}
	if end.X < 300 {
		t.Fatalf("end x = %.2f, want near the right edge", end.X)
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Fatalf("untracked reads: %v", u)
	}
}

func TestSpacerPushesColumnEdges(t *testing.T) {
	tt := ui.NewTester(func() {
		ColumnGap(GapFlush()).Style(s.Height(s.Fill)).Children(func() {
			ui.Text("top")
			Spacer()
			ui.Text("bottom")
		})
	}, 200, 300)
	tt.Frame()

	top, ok := tt.Find("top")
	if !ok {
		t.Fatal("top not found")
	}
	bottom, ok := tt.Find("bottom")
	if !ok {
		t.Fatal("bottom not found")
	}
	if top.Y > 4 {
		t.Fatalf("top y = %.2f, want near 0", top.Y)
	}
	if bottom.Y < 200 {
		t.Fatalf("bottom y = %.2f, want near the bottom edge", bottom.Y)
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Fatalf("untracked reads: %v", u)
	}
}
