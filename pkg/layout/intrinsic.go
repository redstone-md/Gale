package layout

import (
	"math"

	"github.com/redstone-md/Gale/pkg/style"
)

// intrinsicSize computes the natural border-box size of an auto-sized
// subtree. It is intentionally conservative: it handles the common flex
// container cases needed by layout, while the main layout pass remains the
// authority for final grow, shrink, wrapping, and absolute positioning.
func intrinsicSize(n *Node, maxW, maxH float32) Size {
	if n == nil {
		return Size{}
	}
	if n.Measure != nil && len(n.Children) == 0 {
		return measuredIntrinsic(n, maxW, maxH)
	}

	s := n.Style
	contentMaxW := subtractPadding(maxW, s.Padding.Horizontal())
	contentMaxH := subtractPadding(maxH, s.Padding.Vertical())

	var contentW, contentH float32
	flowCount := 0
	for _, ch := range n.Children {
		if ch == nil || ch.Style.Position == style.PositionAbsolute {
			continue
		}
		child := intrinsicSize(ch, contentMaxW, contentMaxH)
		outerW := child.Width + ch.Style.Margin.Horizontal()
		outerH := child.Height + ch.Style.Margin.Vertical()

		if s.FlexDirection.IsRow() {
			if flowCount > 0 {
				contentW += s.EffectiveColumnGap()
			}
			contentW += outerW
			contentH = maxFloat32(contentH, outerH)
		} else {
			if flowCount > 0 {
				contentH += s.EffectiveRowGap()
			}
			contentH += outerH
			contentW = maxFloat32(contentW, outerW)
		}
		flowCount++
	}

	result := Size{
		Width:  contentW + s.Padding.Horizontal(),
		Height: contentH + s.Padding.Vertical(),
	}
	return applyIntrinsicConstraints(s, result, maxW, maxH)
}

func measuredIntrinsic(n *Node, maxW, maxH float32) Size {
	measured := n.Measure(Constraints{MaxWidth: maxW, MaxHeight: maxH})
	return applyIntrinsicConstraints(n.Style, measured, maxW, maxH)
}

func applyIntrinsicConstraints(s style.Style, size Size, parentW, parentH float32) Size {
	if v, ok := resolveIntrinsicLength(s.Width, parentW); ok {
		size.Width = v
	}
	if v, ok := resolveIntrinsicLength(s.Height, parentH); ok {
		size.Height = v
	}
	if v, ok := resolveIntrinsicLength(s.MinWidth, parentW); ok && size.Width < v {
		size.Width = v
	}
	if v, ok := resolveIntrinsicLength(s.MinHeight, parentH); ok && size.Height < v {
		size.Height = v
	}
	if v, ok := resolveIntrinsicLength(s.MaxWidth, parentW); ok && size.Width > v {
		size.Width = v
	}
	if v, ok := resolveIntrinsicLength(s.MaxHeight, parentH); ok && size.Height > v {
		size.Height = v
	}
	if size.Width < 0 || !isFinite(size.Width) {
		size.Width = 0
	}
	if size.Height < 0 || !isFinite(size.Height) {
		size.Height = 0
	}
	return size
}

func resolveIntrinsicLength(l style.Length, parent float32) (float32, bool) {
	if l.IsAuto() {
		return 0, false
	}
	if l.Unit == style.UnitPercent && !isFinite(parent) {
		return 0, false
	}
	return l.Resolve(parent)
}

func parentCrossForWidth(dir style.FlexDirection, parentMain, parentCross float32) float32 {
	if dir.IsRow() {
		return parentMain
	}
	return parentCross
}

func parentCrossForHeight(dir style.FlexDirection, parentMain, parentCross float32) float32 {
	if dir.IsRow() {
		return parentCross
	}
	return parentMain
}

func subtractPadding(v, padding float32) float32 {
	if !isFinite(v) {
		return v
	}
	v -= padding
	if v < 0 {
		return 0
	}
	return v
}

func isFinite(v float32) bool {
	return !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0)
}

func maxFloat32(a, b float32) float32 {
	if b > a {
		return b
	}
	return a
}
