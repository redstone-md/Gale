// Package gale is the public entry point of the Gale UI framework.
//
// It re-exports the most commonly used types, constants, and constructor
// functions from the internal sub-packages so that user code reads as
// shown in the project's DESIGN document:
//
//	gale.Row(
//	    gale.Style{
//	        Width:           gale.Percent(100),
//	        Height:          gale.Px(80),
//	        JustifyContent:  gale.JustifySpaceBetween,
//	        BackgroundColor: gale.Hex("#1a1a1a"),
//	        Padding:         gale.All(16),
//	    },
//	    gale.Children(
//	        gale.Text("Hello", gale.TextStyle{Size: 18}),
//	        gale.Button("Click", gale.OnTap(func() {})),
//	    ),
//	)
//
// Advanced features (custom layout passes, raw renderer access, signal
// internals) remain accessible through the sub-packages under pkg/.
package gale

import (
	"github.com/redstone-md/Gale/pkg/animation"
	"github.com/redstone-md/Gale/pkg/component"
	"github.com/redstone-md/Gale/pkg/layout"
	"github.com/redstone-md/Gale/pkg/signal"
	"github.com/redstone-md/Gale/pkg/style"
	"github.com/redstone-md/Gale/pkg/theme"
)

// --- Style types ----------------------------------------------------------

type (
	Style      = style.Style
	Length     = style.Length
	Color      = style.Color
	EdgeInsets = style.EdgeInsets

	FlexDirection  = style.FlexDirection
	JustifyContent = style.JustifyContent
	AlignItems     = style.AlignItems
	FlexWrap       = style.FlexWrap
	Position       = style.Position
)

// --- Length constructors --------------------------------------------------

var (
	Px      = style.Px
	Percent = style.Percent
	Auto    = style.Auto
)

// --- Color constructors ---------------------------------------------------

var (
	Hex      = style.Hex
	ParseHex = style.ParseHex
	RGB      = style.RGB
	RGBA     = style.RGBA
)

// Transparent is the zero-alpha color shared across the framework.
var Transparent = style.Transparent

// --- Edge-inset constructors ---------------------------------------------

var (
	All       = style.All
	Symmetric = style.Symmetric
	Only      = style.Only
)

// --- Justify content constants -------------------------------------------

const (
	JustifyStart        = style.JustifyStart
	JustifyEnd          = style.JustifyEnd
	JustifyCenter       = style.JustifyCenter
	JustifySpaceBetween = style.JustifySpaceBetween
	JustifySpaceAround  = style.JustifySpaceAround
	JustifySpaceEvenly  = style.JustifySpaceEvenly
)

// --- Align items constants -----------------------------------------------

const (
	AlignStretch  = style.AlignStretch
	AlignStart    = style.AlignStart
	AlignEnd      = style.AlignEnd
	AlignCenter   = style.AlignCenter
	AlignBaseline = style.AlignBaseline
)

// --- Flex wrap constants -------------------------------------------------

const (
	NoWrap      = style.NoWrap
	Wrap        = style.Wrap
	WrapReverse = style.WrapReverse
)

// --- Position constants --------------------------------------------------

const (
	PositionRelative = style.PositionRelative
	PositionAbsolute = style.PositionAbsolute
)

// --- Flex direction constants (named to avoid colliding with the Row /
// Column container builders).  Use these inside a Style literal when you
// need an explicit direction; for the common case prefer Row / Column.

const (
	DirectionRow           = style.Row
	DirectionRowReverse    = style.RowReverse
	DirectionColumn        = style.Column
	DirectionColumnReverse = style.ColumnReverse
)

// --- Component types -----------------------------------------------------

type (
	Node      = component.Node
	Handlers  = component.Handlers
	TextStyle = component.TextStyle
	Patch     = component.Patch
	PatchKind = component.PatchKind

	TextWeight = component.TextWeight
	Role       = component.Role
)

const (
	RoleNone       = component.RoleNone
	RoleButton     = component.RoleButton
	RoleCheckbox   = component.RoleCheckbox
	RoleTextInput  = component.RoleTextInput
	RoleStaticText = component.RoleStaticText
	RoleHeading    = component.RoleHeading
	RoleImage      = component.RoleImage
	RoleLink       = component.RoleLink
	RoleDialog     = component.RoleDialog
)

// --- Text weight constants -----------------------------------------------

const (
	WeightThin       = component.WeightThin
	WeightExtraLight = component.WeightExtraLight
	WeightLight      = component.WeightLight
	WeightRegular    = component.WeightRegular
	WeightMedium     = component.WeightMedium
	WeightSemiBold   = component.WeightSemiBold
	WeightBold       = component.WeightBold
	WeightExtraBold  = component.WeightExtraBold
	WeightBlack      = component.WeightBlack
)

// --- Patch kind constants ------------------------------------------------

const (
	PatchReplace        = component.PatchReplace
	PatchUpdateStyle    = component.PatchUpdateStyle
	PatchUpdateText     = component.PatchUpdateText
	PatchUpdateHandlers = component.PatchUpdateHandlers
	PatchInsertChild    = component.PatchInsertChild
	PatchRemoveChild    = component.PatchRemoveChild
	PatchMoveChild      = component.PatchMoveChild
)

// --- Component builders --------------------------------------------------

var (
	Container = component.Container
	Row       = component.Row
	Column    = component.Column
	Text      = component.Text
	Button    = component.Button
	Spacer    = component.Spacer

	Children   = component.Children
	Key        = component.Key
	OnTap      = component.OnTap
	OnHover    = component.OnHover
	OnFocus    = component.OnFocus
	WithStyle  = component.WithStyle
	MergeStyle = component.MergeStyle

	WithA11yRole  = component.WithA11yRole
	WithA11yLabel = component.WithA11yLabel
	WithA11yHint  = component.WithA11yHint
	WithA11yValue = component.WithA11yValue

	Diff = component.Diff
)

// --- Signal primitives ---------------------------------------------------

// Signal is the mutable reactive container used by Gale's state model.
// See [signal.Signal] for the full API and goroutine-safety contract.
type Signal[T any] = signal.Signal[T]

// Computed is a derived reactive value. See [signal.Computed].
type Computed[T any] = signal.Computed[T]

// NewSignal constructs a fresh [Signal] initialised to v.
func NewSignal[T any](v T, opts ...signal.Option[T]) *Signal[T] {
	return signal.New(v, opts...)
}

// NewComputed constructs a derived reactive value.
func NewComputed[T any](fn func() T, opts ...signal.ComputedOption[T]) *Computed[T] {
	return signal.NewComputed(fn, opts...)
}

// Effect runs fn once and re-runs it whenever any signal it reads
// changes. The returned function disposes the subscription.
var Effect = signal.Effect

// Batch defers signal notifications until fn returns; identical
// subscribers are notified at most once.
var Batch = signal.Batch

// WithName configures a signal with a unique name, registering it for state-preserved hot reload.
func WithName[T any](name string) signal.Option[T] {
	return signal.WithName[T](name)
}

var (
	SaveState = signal.SaveState
	LoadState = signal.LoadState
)

// --- Layout primitives ---------------------------------------------------

// LayoutEngine performs flex layout on a tree of nodes converted via
// [Node.ToLayout]. Most applications do not interact with the engine
// directly; the runtime owns one and runs it on every frame.
type LayoutEngine = layout.Engine

// LayoutSize is the available-space envelope passed to [LayoutEngine.Layout].
type LayoutSize = layout.Size

// LayoutBox is the computed output box for a node.
type LayoutBox = layout.Box

// LayoutConstraints is the measurement envelope passed to a Measure callback.
type LayoutConstraints = layout.Constraints

// --- Theming primitives --------------------------------------------------

type Theme = theme.Theme

var (
	ThemeLight   = theme.Light
	ThemeDark    = theme.Dark
	CurrentTheme = theme.Current
)

// --- Animation primitives ------------------------------------------------

type EasingFunc = animation.EasingFunc

var (
	EaseLinear = animation.Linear
	EaseIn     = animation.EaseIn
	EaseOut    = animation.EaseOut
	EaseInOut  = animation.EaseInOut
	Animate    = animation.Animate
)
