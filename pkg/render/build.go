package render

import (
	"github.com/redstone-md/Gale/pkg/component"
	"github.com/redstone-md/Gale/pkg/layout"
	"github.com/redstone-md/Gale/pkg/style"
	"github.com/redstone-md/Gale/pkg/text"
)

// Build flattens a laid-out tree into the ordered draw command stream a
// [Renderer] consumes. The function walks the tree depth-first so that
// children paint on top of their parents (CSS-style z-order).
//
// Build does not clear `into`; callers wishing to reuse a buffer should
// call [DrawList.Reset] beforehand. The result lives entirely in
// `into.Commands`, no other state is mutated.
//
// Build never reads anything from the layout pass that has not been
// computed yet: it relies only on Node.Layout and Node.Data, both of
// which are populated by [layout.Engine.Layout] and the component
// builders respectively.
func Build(root *layout.Node, into *DrawList) {
	if root == nil {
		return
	}
	walk(root, into)
}

func walk(n *layout.Node, list *DrawList) {
	s := n.Style
	box := n.Layout

	// Skip painting boxes that have zero area to avoid emitting noise
	// the GPU would then have to clip anyway.
	if box.Width <= 0 || box.Height <= 0 {
		return
	}

	hasFill := !s.BackgroundColor.IsTransparent()
	hasBorder := s.BorderWidth > 0 && !s.BorderColor.IsTransparent()
	hasRadius := s.BorderRadius > 0

	if hasFill || hasBorder {
		cmd := Command{
			Box:         box,
			Fill:        s.BackgroundColor,
			Stroke:      s.BorderColor,
			StrokeWidth: s.BorderWidth,
			Radius:      s.BorderRadius,
		}
		if hasRadius || hasBorder {
			cmd.Kind = CmdRoundedRect
		} else {
			cmd.Kind = CmdRect
		}
		list.Append(cmd)
	}

	// Surface text content from the component layer if the Data field
	// holds a component.Node leaf. Unknown Data types are silently
	// ignored so non-component callers (e.g., layout-only smoke tests)
	// remain valid users of the render package.
	if comp, ok := n.Data.(*component.Node); ok && comp != nil && comp.Text != nil {
		ts := comp.Text.Style
		fill := ts.Color
		if fill.IsTransparent() {
			fill = style.RGB(0, 0, 0)
		}
		size := ts.Size
		if size <= 0 {
			size = 14
		}
		font := ts.Font
		if font == nil {
			font = text.DefaultFont()
		}
		list.Append(Command{
			Kind:       CmdText,
			Box:        box,
			Text:       comp.Text.Value,
			TextSize:   size,
			TextWeight: uint16(ts.Weight),
			TextColor:  fill,
			TextFamily: ts.Family,
			TextFont:   font,
		})
	}

	// Recurse. We do not push an explicit clip per container yet because
	// overflow is not modelled in the Style struct. When overflow:hidden
	// arrives this will turn into CmdPushClip / CmdPopClip pair.
	for _, ch := range n.Children {
		walk(ch, list)
	}
}
