// Package page provides page scaffolding and section composition.
package page

import (
	"github.com/egoist/mygo/ui"

	"github.com/shuiping233/ohmygoui/layout"
	"github.com/shuiping233/ohmygoui/text"
)

const (
	// BigPagesMaxWidthPx is the default content width for a large page.
	BigPagesMaxWidthPx = 1240

	pagePaddingYUnits = 4
	pagePaddingXUnits = 8
)

// Page is a scrolling page with the default maximum content width.
func Page(c *ui.Context, body func()) ui.Element {
	return page(c, 0, body)
}

// PageWidth is a scrolling page with an explicit maximum content width.
func PageWidth(c *ui.Context, maxWidth float32, body func()) ui.Element {
	return page(c, maxWidth, body)
}

// PageFill is a page that fills the remaining height without scrolling.
func PageFill(c *ui.Context, body func()) ui.Element {
	t := c.Theme()
	return layout.Column(c).Grow(1).MinHeight(0).FillWidth().
		Padding(t.Space(pagePaddingYUnits), t.Space(pagePaddingXUnits), t.Space(pagePaddingYUnits), t.Space(pagePaddingXUnits)).
		Children(body)
}

// PageFillWidth is a non-scrolling page with a centered maximum content width.
func PageFillWidth(c *ui.Context, maxWidth float32, body func()) ui.Element {
	t := c.Theme()
	return ui.Column(c).Grow(1).MinHeight(0).FillWidth().
		Padding(t.Space(pagePaddingYUnits), t.Space(pagePaddingXUnits), t.Space(pagePaddingYUnits), t.Space(pagePaddingXUnits)).
		Children(func() {
			ui.Column(c).Grow(1).MinHeight(0).FillWidth().
				MaxWidth(maxWidth).Margin(0, ui.Auto).
				Gap(layout.GapLoose(c)).Children(body)
		})
}

// PageHeader is a page title with an optional subtitle and action row.
func PageHeader(c *ui.Context, title, subtitle string, actions func()) ui.Element {
	root := layout.RowGap(c, layout.GapSection(c))
	root.Children(func() {
		ui.Column(c).Grow(1).Gap(layout.GapTight(c)).Children(func() {
			text.PageTitle(c, title)
			if subtitle != "" {
				text.Muted(c, subtitle)
			}
		})
		if actions != nil {
			ui.Row(c).Shrink(0).Gap(layout.GapDefault(c)).Children(actions)
		}
	})
	return root
}

// Section is a titled page block with optional description and body.
func Section(c *ui.Context, title, subtitle string, body func()) ui.Element {
	root := layout.Column(c)
	root.Children(func() {
		text.Heading(c, title)
		if subtitle != "" {
			text.Description(c, subtitle)
		}
		body()
	})
	return root
}

func page(c *ui.Context, maxWidth float32, body func()) ui.Element {
	t := c.Theme()
	return ui.Scroll(c).Grow(1).
		Padding(t.Space(pagePaddingYUnits), t.Space(pagePaddingXUnits), t.Space(pagePaddingYUnits), t.Space(pagePaddingXUnits)).
		Children(func() {
			col := ui.Column(c).FillWidth()
			if maxWidth > 0 {
				col = col.MaxWidth(maxWidth)
			} else {
				col = col.MaxWidth(BigPagesMaxWidthPx)
			}
			col.Margin(0, ui.Auto).Gap(layout.GapPage(c)).Children(body)
		})
}
