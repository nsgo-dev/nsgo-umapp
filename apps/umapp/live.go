package main

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

// track has the running computation follow the state.
func (a *app) track() {
	if a.rev != nil {
		a.rev.Get()
	}
}

// live is fn following the state, for a binding such as Disabled or a label.
func live[T any](a *app, fn func() T) func() T {
	return func() T {
		a.track()
		return fn()
	}
}

// region builds its nodes again only when key or the language changes, keeping what the user
// is doing inside it across other changes of the state.
func (a *app) region(key func() string, build func(cx *core.Scope) core.Node) core.Node {
	return core.Func(func(cx *core.Scope) core.Node {
		// The language shown is part of every key, so its words follow.
		memo := core.NewMemo(cx, func() string { return cx.Env().Language() + "\x00" + live(a, key)() })
		return core.Dynamic(func(cx *core.Scope) core.Node {
			memo.Get()
			var node core.Node
			cx.Untrack(func() { node = build(cx) })
			return node
		})
	})
}

func row(gap core.Points, children ...core.Node) core.View {
	return core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: gap, MinWidth: core.Pt(0)}, Children: children}
}

func column(gap core.Points, children ...core.Node) core.View {
	return core.View{Style: core.Style{Gap: gap, MinWidth: core.Pt(0)}, Children: children}
}

func oneLine(t core.Text) core.Text {
	t.MaxLines = 1
	t.Style = t.Style.Merge(core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)})
	return t
}

// styled is text of a size, weight and color.
func styled(content string, size core.Points, weight core.FontWeight, color core.Color) core.Text {
	return core.Text{Content: content, Style: core.Style{FontSize: size, FontWeight: weight, Color: color}}
}

// colored is t in a color that changes.
func colored(t core.Text, color func() core.Color) core.Text {
	t.StyleFunc = func() core.Style { return core.Style{Color: color()} }
	return t
}

// tabular is t with figures of one width, for values that change.
func tabular(t core.Text) core.Text {
	t.Style.FontVariant = core.FontTabularNums
	return t
}

// glyph is an icon size points square in a color.
func glyph(svg func() *core.SVG, size core.Points, color core.Color) core.Icon {
	return core.Icon{SVG: svg(), Style: core.Style{Width: core.Pt(size), Height: core.Pt(size), Color: color}}
}

func caption(text string) core.Text { return oneLine(muted(text, 12)) }

func muted(text string, size core.Points) core.Text {
	return styled(text, size, ui.Regular, core.ColorTextMuted)
}

func constant[T any](v T) func() T { return func() T { return v } }
