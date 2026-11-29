package page

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestPageHeaderAndSectionRender(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		Page(c, func() {
			PageHeader(c, "Title", "Subtitle", nil)
			Section(c, "Section", "Description", func() {
				ui.Text(c, "body")
			})
		})
	}, 640, 480)
	tt.Frame()
	for _, want := range []string{"Title", "Subtitle", "Section", "Description", "body"} {
		if !tt.HasText(want) {
			t.Fatalf("%q not rendered: %v", want, tt.Texts())
		}
	}
}
