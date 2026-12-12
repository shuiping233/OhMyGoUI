package page

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestPageHeaderAndSectionRender(t *testing.T) {
	tt := ui.NewTester(func() {
		Page(func() {
			PageHeader("Title", "Subtitle", nil)
			Section("Section", "Description", func() {
				ui.Text("body")
			})
		})
	}, 640, 480)
	tt.Frame()
	for _, want := range []string{"Title", "Subtitle", "Section", "Description", "body"} {
		if !tt.HasText(want) {
			t.Fatalf("%q not rendered: %v", want, tt.Texts())
		}
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Fatalf("untracked reads: %v", u)
	}
}
