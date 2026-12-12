package layout

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestRowAndColumnRenderChildren(t *testing.T) {
	tt := ui.NewTester(func() {
		Column().Children(func() {
			Row().Children(func() {
				ui.Text("left")
				ui.Text("right")
			})
			Divider()
		})
	}, 200, 120)
	tt.Frame()
	if !tt.HasText("left") || !tt.HasText("right") {
		t.Fatalf("texts = %v", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Fatalf("untracked reads: %v", u)
	}
}

func TestGapRolesReferenceTiers(t *testing.T) {
	tt := ui.NewTester(func() {
		if GapFlush() != 0 {
			t.Fatal("GapFlush should be zero")
		}
		if GapControl() != GapDefault() {
			t.Fatal("GapControl should use GapDefault")
		}
		if GapListRow() != GapLoose() {
			t.Fatal("GapListRow should use GapLoose")
		}
		if GapMenu() != GapDefault() {
			t.Fatal("GapMenu should use GapDefault")
		}
		if GapCard() != GapSection() {
			t.Fatal("GapCard should use GapSection")
		}
	}, 10, 10)
	tt.Frame()
	if u := tt.Untracked(); len(u) > 0 {
		t.Fatalf("untracked reads: %v", u)
	}
}

func TestGapTiersAndFlexContainersRender(t *testing.T) {
	tt := ui.NewTester(func() {
		ColumnGap(GapSection()).Children(func() {
			RowGap(GapHair()).Children(func() {
				ui.Text("a")
				ui.Text("b")
			})
			RowGap(GapSection()).Children(func() {
				ui.Text("c")
				ui.Text("d")
			})
			FlexRow(GapTight()).Children(func() {
				ui.Text("flex row")
			})
			FillColumn(GapDefault()).Children(func() {
				ui.Text("fill column")
			})
		})
	}, 400, 240)
	tt.Frame()
	for _, want := range []string{"a", "b", "c", "d", "flex row", "fill column"} {
		if !tt.HasText(want) {
			t.Fatalf("%q not rendered: %v", want, tt.Texts())
		}
	}
	hair, ok := tt.Find("a")
	if !ok {
		t.Fatal("a not found")
	}
	hairRight, ok := tt.Find("b")
	if !ok {
		t.Fatal("b not found")
	}
	section, ok := tt.Find("c")
	if !ok {
		t.Fatal("c not found")
	}
	sectionRight, ok := tt.Find("d")
	if !ok {
		t.Fatal("d not found")
	}
	if sectionRight.X-section.X <= hairRight.X-hair.X {
		t.Fatalf("GapSection should be larger than GapHair")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Fatalf("untracked reads: %v", u)
	}
}
