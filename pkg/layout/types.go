// Package layout implements a pure-Go subset of the CSS Flexbox layout
// algorithm. It has no dependencies outside the Go standard library and
// the sibling style package, which lets the layout pass run entirely
// off the OS thread without touching the renderer or windowing system.
//
// The current implementation covers single-line flex layouts with
// flex-grow, flex-shrink, justify-content, align-items, align-self,
// padding, margin, gap, min/max constraints, and absolute positioning.
// Flex-wrap is intentionally out of scope for the initial release and
// will be added once the no-wrap algorithm is fully exercised in
// production.
package layout

import "github.com/redstone-md/Gale/pkg/style"

// Size is a 2D dimension in device-independent pixels.
type Size struct {
	Width, Height float32
}

// Box is an axis-aligned rectangle in device-independent pixels.
// The X and Y fields are in the root's coordinate system: the layout
// engine writes absolute positions, so the renderer can stream draw
// commands without any per-node coordinate fixup.
type Box struct {
	X, Y, Width, Height float32
}

// Constraints carries the available size envelope passed to a Node's
// optional [Node.Measure] callback. Width and height bounds may be
// infinite (math.Inf) when the parent imposes no upper limit; callers
// should not assume they are always finite.
type Constraints struct {
	MinWidth, MaxWidth   float32
	MinHeight, MaxHeight float32
}

// Node is both the input and the output of the layout engine.
//
// The caller populates Style, Children, and optionally Measure. After
// [Engine.Layout] returns, the Layout field of every reachable node
// contains its computed box in absolute coordinates. The engine never
// allocates new Nodes or reorders Children; it only writes Layout.
//
// Data is opaque to the layout engine and is reserved for higher layers
// to attach state (component references, event handlers, render keys).
type Node struct {
	Style    style.Style
	Children []*Node

	// Measure, when non-nil, supplies the intrinsic content size for a
	// leaf node such as a text run or an image. The engine calls Measure
	// during the base-size pass with the constraints derived from the
	// parent's main and cross axes. Implementations must be pure: given
	// the same constraints they must return the same size.
	Measure func(c Constraints) Size

	// Layout is the computed result. The engine overwrites it on every
	// pass; callers must not read it before [Engine.Layout] returns.
	Layout Box

	// Data is reserved for use by higher layers. The engine ignores it.
	Data any
}

// itemState is per-child scratch used during a single call to
// layoutChildren. It is local to one parent and never shared across
// the recursion stack; sharing would race because layoutChildren
// recurses into each child before finishing its siblings would have
// caused a buffer overwrite bug.
type itemState struct {
	base         float32
	hypothetical float32
	target       float32
	cross        float32
	marginMain   float32
	marginCross  float32
}
