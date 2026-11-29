package layout

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestRowAndColumnRenderChildren(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		Column(c).Children(func() {
			Row(c).Children(func() {
				ui.Text(c, "left")
				ui.Text(c, "right")
			})
			Divider(c)
		})
	}, 200, 120)
	tt.Frame()
	if !tt.HasText("left") || !tt.HasText("right") {
		t.Fatalf("texts = %v", tt.Texts())
	}
}

func TestGapRolesReferenceTiers(t *testing.T) {
	ui.NewTester(func(c *ui.Context) {
		if GapFlush(c) != 0 {
			t.Fatal("GapFlush should be zero")
		}
		if GapControl(c) != GapDefault(c) {
			t.Fatal("GapControl should use GapDefault")
		}
		if GapListRow(c) != GapLoose(c) {
			t.Fatal("GapListRow should use GapLoose")
		}
		if GapMenu(c) != GapDefault(c) {
			t.Fatal("GapMenu should use GapDefault")
		}
		if GapCard(c) != GapSection(c) {
			t.Fatal("GapCard should use GapSection")
		}
	}, 10, 10).Frame()
}

func TestGapTiersAndFlexContainersRender(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		ColumnGap(c, GapSection(c)).Children(func() {
			RowGap(c, GapHair(c)).Children(func() {
				ui.Text(c, "a")
				ui.Text(c, "b")
			})
			RowGap(c, GapSection(c)).Children(func() {
				ui.Text(c, "c")
				ui.Text(c, "d")
			})
			FlexRow(c, GapTight(c)).Children(func() {
				ui.Text(c, "flex row")
			})
			FillColumn(c, GapDefault(c)).Children(func() {
				ui.Text(c, "fill column")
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
}
