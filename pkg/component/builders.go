package component

import (
	"github.com/redstone-md/Gale/pkg/layout"
	"github.com/redstone-md/Gale/pkg/style"
	"github.com/redstone-md/Gale/pkg/text"
)

// Container builds a flexible box without an opinion on direction.
// Use [Row] or [Column] when the direction is fixed; Container is the
// escape hatch when the direction comes from a Style literal computed
// at runtime.
func Container(s style.Style, opts ...Option) *Node {
	n := &Node{Style: s}
	for _, o := range opts {
		o(n)
	}
	return n
}

// Row builds a horizontal flex container. It is equivalent to
// [Container] with FlexDirection forced to Row, so a Style literal that
// sets FlexDirection is overridden — pass [Container] instead if the
// caller needs full control.
func Row(s style.Style, opts ...Option) *Node {
	s.FlexDirection = style.Row
	return Container(s, opts...)
}

// Column builds a vertical flex container. See [Row] for the override
// behaviour around FlexDirection.
func Column(s style.Style, opts ...Option) *Node {
	s.FlexDirection = style.Column
	return Container(s, opts...)
}

// Children attaches the given nodes as the new node's children. Passing
// nil nodes filters them out, which lets callers conditionally include
// children with `cond && node || nil` patterns.
func Children(children ...*Node) Option {
	return func(n *Node) {
		filtered := children[:0]
		for _, c := range children {
			if c != nil {
				filtered = append(filtered, c)
			}
		}
		// Allocate a fresh slice to avoid aliasing the caller's variadic.
		n.Children = append([]*Node(nil), filtered...)
	}
}

// Key sets the reconciliation key on a node.
func Key(k string) Option {
	return func(n *Node) { n.Key = k }
}

// OnTap installs a tap handler. The callback runs on the UI goroutine
// after the pointer-up event resolves to this node.
func OnTap(fn func()) Option {
	return func(n *Node) { n.Handlers.OnTap = fn }
}

// OnHover installs a hover handler. The boolean argument is true when
// the pointer enters the node's box and false when it leaves.
func OnHover(fn func(entered bool)) Option {
	return func(n *Node) { n.Handlers.OnHover = fn }
}

// OnFocus installs a focus handler. The boolean argument is true when
// keyboard focus enters the node and false when it leaves.
func OnFocus(fn func(focused bool)) Option {
	return func(n *Node) { n.Handlers.OnFocus = fn }
}

// Text builds a leaf text node. The default TextStyle is the
// platform-neutral fallback that the renderer fills in (regular weight,
// system font, foreground colour from the theme); explicit values in ts
// override the fallback.
func Text(value string, ts TextStyle) *Node {
	n := &Node{
		Text:      &TextContent{Value: value, Style: ts},
		A11yRole:  RoleStaticText,
		A11yLabel: value,
	}
	n.Measure = textMeasureFn(value, ts)
	return n
}

// Button builds a tappable rectangle with a text label inside. It is a
// convenience for the common pattern of a styled Container wrapping a
// Text leaf with an OnTap handler. To customise the visual appearance
// beyond the defaults, pass a Style override via [WithStyle].
func Button(label string, opts ...Option) *Node {
	n := &Node{
		Style: style.Style{
			Padding:        style.Symmetric(8, 16),
			BorderRadius:   4,
			JustifyContent: style.JustifyCenter,
			AlignItems:     style.AlignCenter,
		},
		Children: []*Node{
			Text(label, TextStyle{Size: 14, Weight: WeightMedium}),
		},
		A11yRole:  RoleButton,
		A11yLabel: label,
	}
	for _, o := range opts {
		o(n)
	}
	return n
}

// WithStyle replaces the node's Style. It is intended for builders like
// [Button] that ship with default styling but allow callers to opt out.
func WithStyle(s style.Style) Option {
	return func(n *Node) { n.Style = s }
}

// MergeStyle merges only the non-zero fields of s into the node's Style.
// This is the right primitive for theming layered on top of structural
// styling without having to re-declare every field.
func MergeStyle(s style.Style) Option {
	return func(n *Node) { mergeStyleInPlace(&n.Style, s) }
}

// WithA11yRole configures the accessibility role for the node.
func WithA11yRole(r Role) Option {
	return func(n *Node) { n.A11yRole = r }
}

// WithA11yLabel configures the accessibility label (e.g. text spoken by screen readers).
func WithA11yLabel(l string) Option {
	return func(n *Node) { n.A11yLabel = l }
}

// WithA11yHint configures the accessibility hint (describing the action result).
func WithA11yHint(h string) Option {
	return func(n *Node) { n.A11yHint = h }
}

// WithA11yValue configures the current value (e.g. checkbox state or input text).
func WithA11yValue(v string) Option {
	return func(n *Node) { n.A11yValue = v }
}

// Spacer is a flexible empty box that takes up free space along the
// parent's main axis. It is a convenience for the common idiom of
// pushing siblings apart inside a Row or Column.
func Spacer() *Node {
	return &Node{Style: style.Style{FlexGrow: 1}}
}

// textMeasureFn returns a layout-engine measure function that runs
// real glyph shaping through the [text] package. The closure captures
// the resolved font so the layout pass does not have to look it up on
// every measure call.
func textMeasureFn(value string, ts TextStyle) func(c layout.Constraints) layout.Size {
	f := resolveFont(ts)
	return func(c layout.Constraints) layout.Size {
		size := ts.Size
		if size <= 0 {
			size = 14
		}
		req := text.ShapeRequest{
			Text:       value,
			Size:       size,
			Weight:     int(ts.Weight),
			LineHeight: ts.LineHeight,
			MaxWidth:   c.MaxWidth,
		}
		m := f.Measure(req)
		return layout.Size{Width: m.Width, Height: m.Height}
	}
}

// mergeStyleInPlace copies non-zero fields from src into dst. The list of
// fields to merge mirrors the public surface of [style.Style]; new fields
// added there must be reflected here. The cost of the explicit list is a
// merge that semantically respects zero values (e.g., leaving Padding
// unchanged when src.Padding is the zero EdgeInsets).
func mergeStyleInPlace(dst *style.Style, src style.Style) {
	if !src.Width.IsAuto() {
		dst.Width = src.Width
	}
	if !src.Height.IsAuto() {
		dst.Height = src.Height
	}
	if !src.MinWidth.IsAuto() {
		dst.MinWidth = src.MinWidth
	}
	if !src.MinHeight.IsAuto() {
		dst.MinHeight = src.MinHeight
	}
	if !src.MaxWidth.IsAuto() {
		dst.MaxWidth = src.MaxWidth
	}
	if !src.MaxHeight.IsAuto() {
		dst.MaxHeight = src.MaxHeight
	}
	if src.FlexDirection != style.Row {
		dst.FlexDirection = src.FlexDirection
	}
	if src.JustifyContent != style.JustifyStart {
		dst.JustifyContent = src.JustifyContent
	}
	if src.AlignItems != style.AlignStretch {
		dst.AlignItems = src.AlignItems
	}
	if src.FlexWrap != style.NoWrap {
		dst.FlexWrap = src.FlexWrap
	}
	if src.Gap != 0 {
		dst.Gap = src.Gap
	}
	if src.RowGap != 0 {
		dst.RowGap = src.RowGap
	}
	if src.ColumnGap != 0 {
		dst.ColumnGap = src.ColumnGap
	}
	if src.FlexGrow != 0 {
		dst.FlexGrow = src.FlexGrow
	}
	if src.FlexShrink != 0 {
		dst.FlexShrink = src.FlexShrink
	}
	if !src.FlexBasis.IsAuto() {
		dst.FlexBasis = src.FlexBasis
	}
	if src.AlignSelf != style.AlignStretch {
		dst.AlignSelf = src.AlignSelf
	}
	if !src.Padding.IsZero() {
		dst.Padding = src.Padding
	}
	if !src.Margin.IsZero() {
		dst.Margin = src.Margin
	}
	if src.Position != style.PositionRelative {
		dst.Position = src.Position
	}
	if !src.Top.IsAuto() {
		dst.Top = src.Top
	}
	if !src.Right.IsAuto() {
		dst.Right = src.Right
	}
	if !src.Bottom.IsAuto() {
		dst.Bottom = src.Bottom
	}
	if !src.Left.IsAuto() {
		dst.Left = src.Left
	}
	if !src.BackgroundColor.IsTransparent() {
		dst.BackgroundColor = src.BackgroundColor
	}
	if !src.BorderColor.IsTransparent() {
		dst.BorderColor = src.BorderColor
	}
	if src.BorderWidth != 0 {
		dst.BorderWidth = src.BorderWidth
	}
	if src.BorderRadius != 0 {
		dst.BorderRadius = src.BorderRadius
	}
}
