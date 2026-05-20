package style

// EdgeInsets describes a non-negative inset on each side of a box. It is
// used for both padding and margin. Negative values are allowed and
// pass through unchanged; the layout engine clamps where required by
// the flexbox spec.
//
// The zero value is no inset on any side.
type EdgeInsets struct {
	Top, Right, Bottom, Left float32
}

// All returns insets where every side equals v.
func All(v float32) EdgeInsets {
	return EdgeInsets{Top: v, Right: v, Bottom: v, Left: v}
}

// Symmetric returns insets where vertical and horizontal sides are
// each given a uniform value. This mirrors CSS shorthand "padding: v h".
func Symmetric(vertical, horizontal float32) EdgeInsets {
	return EdgeInsets{Top: vertical, Right: horizontal, Bottom: vertical, Left: horizontal}
}

// Only returns insets where each side is set independently. Unspecified
// sides default to zero. Pass via named struct literal if you want to
// set a subset without remembering positional order.
func Only(top, right, bottom, left float32) EdgeInsets {
	return EdgeInsets{Top: top, Right: right, Bottom: bottom, Left: left}
}

// Horizontal returns the sum of the left and right insets.
func (e EdgeInsets) Horizontal() float32 { return e.Left + e.Right }

// Vertical returns the sum of the top and bottom insets.
func (e EdgeInsets) Vertical() float32 { return e.Top + e.Bottom }

// IsZero reports whether every side is exactly zero. Useful for the
// renderer and layout engine to skip the inset math entirely.
func (e EdgeInsets) IsZero() bool {
	return e.Top == 0 && e.Right == 0 && e.Bottom == 0 && e.Left == 0
}
