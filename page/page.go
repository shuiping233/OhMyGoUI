// Package page provides page scaffolding and section composition.
package page

import (
	s "github.com/egoist/mygo/style"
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

func theme() *ui.Theme {
	return ui.Untrack(func() *ui.Theme { return ui.Current().Theme() })
}

// Page is a scrolling page with the default maximum content width.
func Page(body func()) ui.Element {
	return page(0, body)
}

// PageWidth is a scrolling page with an explicit maximum content width.
func PageWidth(maxWidth float32, body func()) ui.Element {
	return page(maxWidth, body)
}

// PageFill is a page that fills the remaining height without scrolling.
func PageFill(body func()) ui.Element {
	return layout.Column().Style(
		s.Grow(1), s.MinHeight(0), s.Width(s.Fill),
		s.Padding(theme().Space(pagePaddingYUnits), theme().Space(pagePaddingXUnits), theme().Space(pagePaddingYUnits), theme().Space(pagePaddingXUnits)),
	).Children(body)
}

// PageFillWidth is a non-scrolling page with a centered maximum content width.
func PageFillWidth(maxWidth float32, body func()) ui.Element {
	return ui.Column().Style(
		s.Grow(1), s.MinHeight(0), s.Width(s.Fill),
		s.Padding(theme().Space(pagePaddingYUnits), theme().Space(pagePaddingXUnits), theme().Space(pagePaddingYUnits), theme().Space(pagePaddingXUnits)),
	).Children(func() {
		ui.Column().Style(
			s.Grow(1), s.MinHeight(0), s.Width(s.Fill),
			s.MaxWidth(maxWidth), s.Margin(0, s.AutoMargin),
			s.Gap(layout.GapLoose()),
		).Children(body)
	})
}

// PageHeader is a page title with an optional subtitle and action row.
func PageHeader(title, subtitle string, actions func()) ui.Element {
	root := layout.RowGap(layout.GapSection())
	root.Children(func() {
		ui.Column().Style(s.Grow(1), s.Gap(layout.GapTight())).Children(func() {
			text.PageTitle(title)
			if subtitle != "" {
				text.Muted(subtitle)
			}
		})
		if actions != nil {
			ui.Row().Style(s.NoShrink(true), s.Gap(layout.GapDefault())).Children(actions)
		}
	})
	return root
}

// Section is a titled page block with optional description and body.
func Section(title, subtitle string, body func()) ui.Element {
	root := layout.Column()
	root.Children(func() {
		text.Heading(title)
		if subtitle != "" {
			text.Description(subtitle)
		}
		body()
	})
	return root
}

func page(maxWidth float32, body func()) ui.Element {
	colStyle := s.Of(s.Width(s.Fill), s.Margin(0, s.AutoMargin), s.Gap(layout.GapPage()))
	if maxWidth > 0 {
		colStyle = s.Of(colStyle, s.MaxWidth(maxWidth))
	} else {
		colStyle = s.Of(colStyle, s.MaxWidth(BigPagesMaxWidthPx))
	}
	return ui.ScrollView().Style(
		s.Grow(1),
		s.Padding(theme().Space(pagePaddingYUnits), theme().Space(pagePaddingXUnits), theme().Space(pagePaddingYUnits), theme().Space(pagePaddingXUnits)),
	).Children(func() {
		ui.Column().Style(colStyle).Children(body)
	})
}
