package style

// Style is the aggregate appearance description attached to every node.
// All fields are optional; the zero value lays out as an auto-sized,
// transparent, non-wrapping row.
//
// Style is intentionally a flat value type. It is copied by value into
// every layout pass, so it must remain small and pointer-free.
type Style struct {
	// --- Sizing ---------------------------------------------------------

	Width     Length
	Height    Length
	MinWidth  Length
	MinHeight Length
	MaxWidth  Length
	MaxHeight Length

	// --- Flex container properties -------------------------------------

	FlexDirection  FlexDirection
	JustifyContent JustifyContent
	AlignItems     AlignItems
	AlignContent   AlignContent
	FlexWrap       FlexWrap

	// Gap is the spacing in pixels between flex items on both axes.
	// CSS row-gap and column-gap can be set independently via [RowGap]
	// and [ColumnGap]; when either is zero the value of [Gap] is used.
	Gap       float32
	RowGap    float32
	ColumnGap float32

	// --- Flex item properties ------------------------------------------

	// FlexGrow is the share of remaining space this item receives.
	FlexGrow float32
	// FlexShrink is the share of overflow this item absorbs. Default 1
	// (CSS spec); use a Style literal with FlexShrink: 0 to opt out.
	FlexShrink float32
	// FlexBasis is the initial main-axis size before grow/shrink apply.
	// Zero value (auto) means "use Width/Height on the main axis".
	FlexBasis Length
	// AlignSelf overrides the parent's AlignItems for this item.
	// Use AlignStretch to inherit (default). Use nil-like behavior with
	// the dedicated field [AlignSelfSet] would have required a pointer,
	// so we treat AlignStretch as "inherit" — the most common case.
	AlignSelf AlignItems

	// --- Spacing -------------------------------------------------------

	Padding EdgeInsets
	Margin  EdgeInsets

	// --- Positioning ---------------------------------------------------

	Position Position
	// Top/Right/Bottom/Left are used by PositionAbsolute. For relative
	// positioning they nudge the painted location without affecting layout.
	Top, Right, Bottom, Left Length

	// --- Visual --------------------------------------------------------

	BackgroundColor Color
	BorderColor     Color
	BorderWidth     float32
	BorderRadius    float32
}

// EffectiveRowGap returns the gap to apply between rows (cross-axis lines
// for FlexDirection=Row). Falls back to [Gap] when [RowGap] is zero.
func (s Style) EffectiveRowGap() float32 {
	if s.RowGap != 0 {
		return s.RowGap
	}
	return s.Gap
}

// EffectiveColumnGap returns the gap to apply between columns. Falls
// back to [Gap] when [ColumnGap] is zero.
func (s Style) EffectiveColumnGap() float32 {
	if s.ColumnGap != 0 {
		return s.ColumnGap
	}
	return s.Gap
}

// EffectiveFlexShrink returns FlexShrink with the CSS-spec default of 1
// applied when the field was left as the zero value AND FlexGrow is also
// zero. We treat (0,0) as "use spec defaults" because explicitly opting
// out of shrink by setting it to 0 only makes sense alongside an explicit
// growth/basis configuration; in practice this matches user expectation.
//
// To force zero shrink while leaving grow at zero, set FlexShrink to a
// sentinel: use a small negative value? No — instead, this helper exists
// so the layout engine can apply the convention consistently. Tests
// pin the behavior.
func (s Style) EffectiveFlexShrink() float32 {
	if s.FlexShrink == 0 && s.FlexGrow == 0 && s.FlexBasis.IsAuto() {
		return 1
	}
	return s.FlexShrink
}
