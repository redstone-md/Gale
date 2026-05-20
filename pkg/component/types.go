// Package component models the retained UI tree the user describes and
// that the layout engine consumes. A [Node] is a value-type description
// of a piece of UI: its visual style, its event handlers, and either
// child nodes or leaf content. Constructing nodes goes through the
// builders in this package ([Row], [Column], [Text], [Button], ...);
// users do not normally instantiate Node literally because that would
// couple their code to the field order and break when fields are added.
package component

import (
	"github.com/redstone-md/Gale/pkg/layout"
	"github.com/redstone-md/Gale/pkg/style"
	"github.com/redstone-md/Gale/pkg/text"
)

// Node is the retained representation of a UI element. It is mutated
// only through builder functions and options; the framework treats a
// Node as a value snapshot of a moment in time.
type Node struct {
	// Key uniquely identifies this node among its siblings. It is used by
	// the diff algorithm for keyed reconciliation. Empty Keys mean
	// positional matching.
	Key string

	// Style controls layout and visual properties on the container box.
	Style style.Style

	// Children is the ordered list of child nodes. Leaf nodes such as
	// text have no children and instead populate Text.
	Children []*Node

	// Text is non-nil only for text leaves. A node may have either Text
	// or Children; mixing the two is a programmer error and is detected
	// by the diff and layout passes.
	Text *TextContent

	// Handlers captures the event callbacks for this node.
	Handlers Handlers

	// Measure is an optional callback used by the layout engine for
	// nodes whose intrinsic size cannot be derived from style. Most
	// callers leave this nil; it is set by the [Text] builder.
	Measure func(c layout.Constraints) layout.Size

	// --- Accessibility --------------------------------------------------

	// A11yRole configures the semantic role of the component for screen readers.
	A11yRole Role
	// A11yLabel is the screen reader text spoken for this component.
	A11yLabel string
	// A11yHint describes what happens when activating the component.
	A11yHint string
	// A11yValue holds the current value of the component (e.g. checkbox state).
	A11yValue string
}

// Role defines the semantic role of a node for screen readers.
type Role string

const (
	RoleNone       Role = ""
	RoleButton     Role = "button"
	RoleCheckbox   Role = "checkbox"
	RoleTextInput  Role = "textinput"
	RoleStaticText Role = "statictext"
	RoleHeading    Role = "heading"
	RoleImage      Role = "image"
	RoleLink       Role = "link"
	RoleDialog     Role = "dialog"
)

// TextContent describes a text leaf.
type TextContent struct {
	Value string
	Style TextStyle
}

// TextStyle is the typography for a text leaf. The renderer consumes
// these values directly; the layout engine only reads Size, LineHeight,
// and Family/Font to compute intrinsic size during the measure pass.
//
// Font is optional. When nil the package-level [DefaultFont] is used,
// which lazily loads the embedded Go typeface from x/image. Pass an
// explicit Font value to opt into a different family per text leaf.
type TextStyle struct {
	Color      style.Color
	Size       float32
	LineHeight float32
	Weight     TextWeight
	Family     string
	Font       *text.Font
}

// TextWeight selects font weight on the standard CSS scale where 400 is
// regular and 700 is bold. Values outside the standard range are passed
// to the font shaper which may snap them to the nearest available weight.
type TextWeight uint16

const (
	WeightThin       TextWeight = 100
	WeightExtraLight TextWeight = 200
	WeightLight      TextWeight = 300
	WeightRegular    TextWeight = 400
	WeightMedium     TextWeight = 500
	WeightSemiBold   TextWeight = 600
	WeightBold       TextWeight = 700
	WeightExtraBold  TextWeight = 800
	WeightBlack      TextWeight = 900
)

// Handlers groups the event callbacks attached to a node. Callbacks are
// invoked on the UI goroutine after hit testing succeeds.
type Handlers struct {
	OnTap   func()
	OnHover func(entered bool)
	OnFocus func(focused bool)
}

// Option mutates a [Node] under construction. Options compose through
// the variadic argument of the builder functions.
type Option func(*Node)

// IsLeaf reports whether n is a leaf node (carries text content with
// no children).
func (n *Node) IsLeaf() bool { return n.Text != nil }

// ToLayout converts the component tree rooted at n into a layout-engine
// tree. The component node is referenced from the layout node's Data
// field so the renderer and hit tester can recover the original handlers
// and text content after layout completes.
func (n *Node) ToLayout() *layout.Node {
	if n == nil {
		return nil
	}
	ln := &layout.Node{
		Style:   n.Style,
		Measure: n.Measure,
		Data:    n,
	}
	if len(n.Children) > 0 {
		ln.Children = make([]*layout.Node, len(n.Children))
		for i, c := range n.Children {
			ln.Children[i] = c.ToLayout()
		}
	}
	return ln
}
