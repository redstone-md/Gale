package style

// FlexDirection selects the main axis of a flex container and the
// direction items are laid out along it.
type FlexDirection uint8

const (
	// Row places items left-to-right along the horizontal main axis. Default.
	Row FlexDirection = iota
	// RowReverse places items right-to-left along the horizontal axis.
	RowReverse
	// Column places items top-to-bottom along the vertical main axis.
	Column
	// ColumnReverse places items bottom-to-top along the vertical axis.
	ColumnReverse
)

// IsRow reports whether the direction lays items along the horizontal axis.
func (d FlexDirection) IsRow() bool { return d == Row || d == RowReverse }

// IsReverse reports whether the direction reverses the natural order.
func (d FlexDirection) IsReverse() bool { return d == RowReverse || d == ColumnReverse }

// JustifyContent distributes free space along the main axis.
type JustifyContent uint8

const (
	JustifyStart JustifyContent = iota
	JustifyEnd
	JustifyCenter
	JustifySpaceBetween
	JustifySpaceAround
	JustifySpaceEvenly
)

// AlignItems distributes items along the cross axis when their cross
// size is smaller than the container's cross size.
type AlignItems uint8

const (
	// AlignStretch stretches items to fill the cross axis. CSS default.
	AlignStretch AlignItems = iota
	AlignStart
	AlignEnd
	AlignCenter
	AlignBaseline
)

// FlexWrap controls whether items wrap to additional lines when the
// container's main-axis size is exhausted.
type FlexWrap uint8

const (
	NoWrap FlexWrap = iota
	Wrap
	WrapReverse
)

// AlignContent distributes the cross-axis space between flex lines when
// [FlexWrap] is enabled. It has no effect on a single-line container.
type AlignContent uint8

const (
	// AlignContentStretch stretches each line to occupy its share of the
	// cross axis. This is the CSS default and the [AlignContent] zero value.
	AlignContentStretch AlignContent = iota
	AlignContentStart
	AlignContentEnd
	AlignContentCenter
	AlignContentSpaceBetween
	AlignContentSpaceAround
	AlignContentSpaceEvenly
)

// Position selects how an element participates in layout.
type Position uint8

const (
	// PositionRelative is the default: the element participates in flex
	// layout and any Offset is applied after layout for visual nudge only.
	PositionRelative Position = iota
	// PositionAbsolute removes the element from flex layout and positions
	// it relative to the nearest positioned ancestor.
	PositionAbsolute
)
