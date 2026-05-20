package layout

import (
	"math"
	"testing"

	"github.com/redstone-md/Gale/pkg/style"
)

const eps = 0.001

func near(a, b float32) bool {
	d := a - b
	if d < 0 {
		d = -d
	}
	return d < eps
}

func assertBox(t *testing.T, name string, got, want Box) {
	t.Helper()
	if !near(got.X, want.X) || !near(got.Y, want.Y) ||
		!near(got.Width, want.Width) || !near(got.Height, want.Height) {
		t.Errorf("%s: got Box{X:%.3f Y:%.3f W:%.3f H:%.3f} want Box{X:%.3f Y:%.3f W:%.3f H:%.3f}",
			name, got.X, got.Y, got.Width, got.Height, want.X, want.Y, want.Width, want.Height)
	}
}

func TestEmptyRoot(t *testing.T) {
	root := &Node{Style: style.Style{Width: style.Px(100), Height: style.Px(50)}}
	var e Engine
	e.Layout(root, Size{Width: 1000, Height: 1000})
	assertBox(t, "root", root.Layout, Box{0, 0, 100, 50})
}

func TestAutoRootFillsContainer(t *testing.T) {
	root := &Node{}
	var e Engine
	e.Layout(root, Size{Width: 800, Height: 600})
	assertBox(t, "root", root.Layout, Box{0, 0, 800, 600})
}

func TestSingleChildStretchesByDefault(t *testing.T) {
	child := &Node{}
	root := &Node{
		Style:    style.Style{Width: style.Px(200), Height: style.Px(100)},
		Children: []*Node{child},
	}
	var e Engine
	e.Layout(root, Size{Width: 0, Height: 0})

	// Default AlignItems=Stretch fills the cross axis; child main size is
	// 0 because it has no FlexBasis, no explicit Width, and no FlexGrow.
	assertBox(t, "child", child.Layout, Box{0, 0, 0, 100})
}

func TestSingleChildWithGrowFillsMain(t *testing.T) {
	child := &Node{Style: style.Style{FlexGrow: 1}}
	root := &Node{
		Style:    style.Style{Width: style.Px(200), Height: style.Px(100)},
		Children: []*Node{child},
	}
	var e Engine
	e.Layout(root, Size{Width: 0, Height: 0})
	assertBox(t, "child", child.Layout, Box{0, 0, 200, 100})
}

func TestThreeChildrenWithEqualGrow(t *testing.T) {
	a := &Node{Style: style.Style{FlexGrow: 1}}
	b := &Node{Style: style.Style{FlexGrow: 1}}
	c := &Node{Style: style.Style{FlexGrow: 1}}
	root := &Node{
		Style:    style.Style{Width: style.Px(300), Height: style.Px(100)},
		Children: []*Node{a, b, c},
	}
	var e Engine
	e.Layout(root, Size{})
	assertBox(t, "a", a.Layout, Box{0, 0, 100, 100})
	assertBox(t, "b", b.Layout, Box{100, 0, 100, 100})
	assertBox(t, "c", c.Layout, Box{200, 0, 100, 100})
}

func TestUnequalGrow(t *testing.T) {
	a := &Node{Style: style.Style{FlexGrow: 1}}
	b := &Node{Style: style.Style{FlexGrow: 2}}
	root := &Node{
		Style:    style.Style{Width: style.Px(300), Height: style.Px(50)},
		Children: []*Node{a, b},
	}
	var e Engine
	e.Layout(root, Size{})
	assertBox(t, "a", a.Layout, Box{0, 0, 100, 50})
	assertBox(t, "b", b.Layout, Box{100, 0, 200, 50})
}

func TestExplicitWidthsRespected(t *testing.T) {
	a := &Node{Style: style.Style{Width: style.Px(40)}}
	b := &Node{Style: style.Style{Width: style.Px(60)}}
	root := &Node{
		Style:    style.Style{Width: style.Px(200), Height: style.Px(50)},
		Children: []*Node{a, b},
	}
	var e Engine
	e.Layout(root, Size{})
	assertBox(t, "a", a.Layout, Box{0, 0, 40, 50})
	assertBox(t, "b", b.Layout, Box{40, 0, 60, 50})
}

func TestShrinkOnOverflow(t *testing.T) {
	// Two 100px items in a 150px container with default shrink should
	// share the 50px overflow proportionally to size (equal sizes => equal).
	a := &Node{Style: style.Style{Width: style.Px(100)}}
	b := &Node{Style: style.Style{Width: style.Px(100)}}
	root := &Node{
		Style:    style.Style{Width: style.Px(150), Height: style.Px(50)},
		Children: []*Node{a, b},
	}
	var e Engine
	e.Layout(root, Size{})

	if !near(a.Layout.Width, 75) || !near(b.Layout.Width, 75) {
		t.Errorf("shrink not applied: a.W=%v b.W=%v", a.Layout.Width, b.Layout.Width)
	}
}

func TestShrinkZeroProtects(t *testing.T) {
	// FlexShrink=0 should keep size; the other absorbs all overflow.
	a := &Node{Style: style.Style{Width: style.Px(100), FlexShrink: 0, FlexGrow: 1}}
	// FlexGrow=1 disables the spec-default shrink-of-1 in EffectiveFlexShrink.
	// To make this test meaningful, set a explicit non-zero shrink on b.
	b := &Node{Style: style.Style{Width: style.Px(100), FlexShrink: 1, FlexGrow: 1}}
	root := &Node{
		Style:    style.Style{Width: style.Px(150), Height: style.Px(50)},
		Children: []*Node{a, b},
	}
	var e Engine
	e.Layout(root, Size{})
	if !near(a.Layout.Width, 100) {
		t.Errorf("a should not shrink, got %v", a.Layout.Width)
	}
	if !near(b.Layout.Width, 50) {
		t.Errorf("b should absorb all overflow, got %v", b.Layout.Width)
	}
}

func TestPaddingReducesContent(t *testing.T) {
	child := &Node{Style: style.Style{FlexGrow: 1}}
	root := &Node{
		Style: style.Style{
			Width:   style.Px(200),
			Height:  style.Px(100),
			Padding: style.All(10),
		},
		Children: []*Node{child},
	}
	var e Engine
	e.Layout(root, Size{})
	assertBox(t, "child", child.Layout, Box{10, 10, 180, 80})
}

func TestMarginConsumesMain(t *testing.T) {
	child := &Node{Style: style.Style{FlexGrow: 1, Margin: style.All(5)}}
	root := &Node{
		Style:    style.Style{Width: style.Px(100), Height: style.Px(100)},
		Children: []*Node{child},
	}
	var e Engine
	e.Layout(root, Size{})
	// Child's outer box is 100x100 but margin eats 5 on each side,
	// so child's inner box is at (5,5) with size 90x90.
	assertBox(t, "child", child.Layout, Box{5, 5, 90, 90})
}

func TestGapInsertedBetween(t *testing.T) {
	a := &Node{Style: style.Style{Width: style.Px(40)}}
	b := &Node{Style: style.Style{Width: style.Px(40)}}
	c := &Node{Style: style.Style{Width: style.Px(40)}}
	root := &Node{
		Style: style.Style{
			Width:  style.Px(200),
			Height: style.Px(50),
			Gap:    10,
		},
		Children: []*Node{a, b, c},
	}
	var e Engine
	e.Layout(root, Size{})
	assertBox(t, "a", a.Layout, Box{0, 0, 40, 50})
	assertBox(t, "b", b.Layout, Box{50, 0, 40, 50})
	assertBox(t, "c", c.Layout, Box{100, 0, 40, 50})
}

func TestMinMaxClamping(t *testing.T) {
	// Grow wants to take all 300, but max-width caps at 100.
	a := &Node{Style: style.Style{FlexGrow: 1, MaxWidth: style.Px(100)}}
	b := &Node{Style: style.Style{FlexGrow: 1, MinWidth: style.Px(150)}}
	root := &Node{
		Style:    style.Style{Width: style.Px(300), Height: style.Px(50)},
		Children: []*Node{a, b},
	}
	var e Engine
	e.Layout(root, Size{})
	if !near(a.Layout.Width, 100) {
		t.Errorf("a clamped to MaxWidth: got %v want 100", a.Layout.Width)
	}
	if b.Layout.Width < 150-eps {
		t.Errorf("b respects MinWidth: got %v want >=150", b.Layout.Width)
	}
}

func TestPercentResolvesAgainstParent(t *testing.T) {
	child := &Node{Style: style.Style{Width: style.Percent(25), Height: style.Percent(50)}}
	root := &Node{
		Style:    style.Style{Width: style.Px(400), Height: style.Px(200)},
		Children: []*Node{child},
	}
	var e Engine
	e.Layout(root, Size{})
	assertBox(t, "child", child.Layout, Box{0, 0, 100, 100})
}

func TestMeasureUsedForLeaf(t *testing.T) {
	leaf := &Node{Measure: func(c Constraints) Size {
		return Size{Width: 80, Height: 12}
	}}
	root := &Node{
		Style:    style.Style{Width: style.Px(200), Height: style.Px(50)},
		Children: []*Node{leaf},
	}
	var e Engine
	e.Layout(root, Size{})
	if !near(leaf.Layout.Width, 80) {
		t.Errorf("leaf width from Measure = %v want 80", leaf.Layout.Width)
	}
}

func TestColumnDirection(t *testing.T) {
	a := &Node{Style: style.Style{Height: style.Px(20)}}
	b := &Node{Style: style.Style{Height: style.Px(30)}}
	root := &Node{
		Style: style.Style{
			Width: style.Px(100), Height: style.Px(100),
			FlexDirection: style.Column,
		},
		Children: []*Node{a, b},
	}
	var e Engine
	e.Layout(root, Size{})
	assertBox(t, "a", a.Layout, Box{0, 0, 100, 20})
	assertBox(t, "b", b.Layout, Box{0, 20, 100, 30})
}

func TestRowReverse(t *testing.T) {
	a := &Node{Style: style.Style{Width: style.Px(30)}}
	b := &Node{Style: style.Style{Width: style.Px(30)}}
	root := &Node{
		Style: style.Style{
			Width: style.Px(100), Height: style.Px(50),
			FlexDirection: style.RowReverse,
		},
		Children: []*Node{a, b},
	}
	var e Engine
	e.Layout(root, Size{})
	// First child placed at end, second to its left.
	assertBox(t, "a", a.Layout, Box{70, 0, 30, 50})
	assertBox(t, "b", b.Layout, Box{40, 0, 30, 50})
}

func TestJustifyCenter(t *testing.T) {
	a := &Node{Style: style.Style{Width: style.Px(40)}}
	root := &Node{
		Style: style.Style{
			Width: style.Px(200), Height: style.Px(50),
			JustifyContent: style.JustifyCenter,
		},
		Children: []*Node{a},
	}
	var e Engine
	e.Layout(root, Size{})
	assertBox(t, "a", a.Layout, Box{80, 0, 40, 50})
}

func TestJustifyEnd(t *testing.T) {
	a := &Node{Style: style.Style{Width: style.Px(40)}}
	root := &Node{
		Style: style.Style{
			Width: style.Px(200), Height: style.Px(50),
			JustifyContent: style.JustifyEnd,
		},
		Children: []*Node{a},
	}
	var e Engine
	e.Layout(root, Size{})
	assertBox(t, "a", a.Layout, Box{160, 0, 40, 50})
}

func TestJustifySpaceBetween(t *testing.T) {
	a := &Node{Style: style.Style{Width: style.Px(40)}}
	b := &Node{Style: style.Style{Width: style.Px(40)}}
	c := &Node{Style: style.Style{Width: style.Px(40)}}
	root := &Node{
		Style: style.Style{
			Width: style.Px(300), Height: style.Px(50),
			JustifyContent: style.JustifySpaceBetween,
		},
		Children: []*Node{a, b, c},
	}
	var e Engine
	e.Layout(root, Size{})
	assertBox(t, "a", a.Layout, Box{0, 0, 40, 50})
	assertBox(t, "b", b.Layout, Box{130, 0, 40, 50})
	assertBox(t, "c", c.Layout, Box{260, 0, 40, 50})
}

func TestJustifySpaceAround(t *testing.T) {
	a := &Node{Style: style.Style{Width: style.Px(40)}}
	b := &Node{Style: style.Style{Width: style.Px(40)}}
	root := &Node{
		Style: style.Style{
			Width: style.Px(200), Height: style.Px(50),
			JustifyContent: style.JustifySpaceAround,
		},
		Children: []*Node{a, b},
	}
	var e Engine
	e.Layout(root, Size{})
	// freeFinal = 200-80 = 120, extra = 60 per item, mainStart = 30.
	assertBox(t, "a", a.Layout, Box{30, 0, 40, 50})
	assertBox(t, "b", b.Layout, Box{130, 0, 40, 50})
}

func TestJustifySpaceEvenly(t *testing.T) {
	a := &Node{Style: style.Style{Width: style.Px(40)}}
	b := &Node{Style: style.Style{Width: style.Px(40)}}
	root := &Node{
		Style: style.Style{
			Width: style.Px(200), Height: style.Px(50),
			JustifyContent: style.JustifySpaceEvenly,
		},
		Children: []*Node{a, b},
	}
	var e Engine
	e.Layout(root, Size{})
	// freeFinal = 120, extra = 40 (3 gaps), so positions 40 and 120.
	assertBox(t, "a", a.Layout, Box{40, 0, 40, 50})
	assertBox(t, "b", b.Layout, Box{120, 0, 40, 50})
}

func TestAlignItemsCenter(t *testing.T) {
	a := &Node{Style: style.Style{Width: style.Px(40), Height: style.Px(20)}}
	root := &Node{
		Style: style.Style{
			Width: style.Px(100), Height: style.Px(100),
			AlignItems: style.AlignCenter,
		},
		Children: []*Node{a},
	}
	var e Engine
	e.Layout(root, Size{})
	// Cross axis 100, item 20 -> offset 40.
	assertBox(t, "a", a.Layout, Box{0, 40, 40, 20})
}

func TestAlignItemsEnd(t *testing.T) {
	a := &Node{Style: style.Style{Width: style.Px(40), Height: style.Px(20)}}
	root := &Node{
		Style: style.Style{
			Width: style.Px(100), Height: style.Px(100),
			AlignItems: style.AlignEnd,
		},
		Children: []*Node{a},
	}
	var e Engine
	e.Layout(root, Size{})
	assertBox(t, "a", a.Layout, Box{0, 80, 40, 20})
}

func TestAlignSelfOverride(t *testing.T) {
	a := &Node{Style: style.Style{Width: style.Px(40), Height: style.Px(20), AlignSelf: style.AlignEnd}}
	b := &Node{Style: style.Style{Width: style.Px(40), Height: style.Px(20)}}
	root := &Node{
		Style: style.Style{
			Width: style.Px(200), Height: style.Px(100),
			AlignItems: style.AlignStart,
		},
		Children: []*Node{a, b},
	}
	var e Engine
	e.Layout(root, Size{})
	// a overrides to End; b inherits Start.
	if !near(a.Layout.Y, 80) {
		t.Errorf("a Y = %v want 80", a.Layout.Y)
	}
	if !near(b.Layout.Y, 0) {
		t.Errorf("b Y = %v want 0", b.Layout.Y)
	}
}

func TestAbsolutePositioning(t *testing.T) {
	// flow has only an explicit Width; cross axis stretches via the
	// default AlignStretch. The absolutely positioned sibling must not
	// affect the flow item's box.
	flow := &Node{Style: style.Style{Width: style.Px(40)}}
	pos := &Node{Style: style.Style{
		Width:    style.Px(20),
		Height:   style.Px(20),
		Position: style.PositionAbsolute,
		Top:      style.Px(10),
		Left:     style.Px(70),
	}}
	root := &Node{
		Style:    style.Style{Width: style.Px(100), Height: style.Px(100)},
		Children: []*Node{flow, pos},
	}
	var e Engine
	e.Layout(root, Size{})
	assertBox(t, "flow", flow.Layout, Box{0, 0, 40, 100})
	assertBox(t, "pos", pos.Layout, Box{70, 10, 20, 20})
}

func TestAbsolutePositioningRightBottom(t *testing.T) {
	pos := &Node{Style: style.Style{
		Width:    style.Px(20),
		Height:   style.Px(20),
		Position: style.PositionAbsolute,
		Right:    style.Px(5),
		Bottom:   style.Px(5),
	}}
	root := &Node{
		Style:    style.Style{Width: style.Px(100), Height: style.Px(100)},
		Children: []*Node{pos},
	}
	var e Engine
	e.Layout(root, Size{})
	assertBox(t, "pos", pos.Layout, Box{75, 75, 20, 20})
}

func TestNestedTree(t *testing.T) {
	leaf := &Node{Style: style.Style{FlexGrow: 1}}
	mid := &Node{
		Style: style.Style{
			FlexGrow:      1,
			Padding:       style.All(5),
			FlexDirection: style.Column,
		},
		Children: []*Node{leaf},
	}
	root := &Node{
		Style:    style.Style{Width: style.Px(100), Height: style.Px(100)},
		Children: []*Node{mid},
	}
	var e Engine
	e.Layout(root, Size{})
	assertBox(t, "mid", mid.Layout, Box{0, 0, 100, 100})
	assertBox(t, "leaf", leaf.Layout, Box{5, 5, 90, 90})
}

func TestNegativeFreeSpaceClampsAtZero(t *testing.T) {
	// Aggressive overflow with all shrink disabled — items should not
	// produce negative widths or negative positions.
	a := &Node{Style: style.Style{Width: style.Px(500), FlexShrink: 0, FlexGrow: 0}}
	b := &Node{Style: style.Style{Width: style.Px(500), FlexShrink: 0, FlexGrow: 0}}
	root := &Node{
		Style:    style.Style{Width: style.Px(200), Height: style.Px(50)},
		Children: []*Node{a, b},
	}
	var e Engine
	e.Layout(root, Size{})
	if a.Layout.Width < 0 || b.Layout.Width < 0 {
		t.Errorf("negative width produced: a=%v b=%v", a.Layout.Width, b.Layout.Width)
	}
}

func TestDeepRecursionDoesNotCrossContaminateScratch(t *testing.T) {
	// Regression guard: layoutChildren must not share its scratch with
	// deeper recursive calls. We construct a tree where a sibling B
	// would observe stale data if scratch were reused across recursion.
	deepLeaf := &Node{Style: style.Style{Width: style.Px(10), Height: style.Px(10)}}
	deepWrap := &Node{
		Style:    style.Style{FlexGrow: 1},
		Children: []*Node{deepLeaf},
	}
	a := &Node{Style: style.Style{FlexGrow: 1}, Children: []*Node{deepWrap}}
	b := &Node{Style: style.Style{FlexGrow: 1}}
	root := &Node{
		Style:    style.Style{Width: style.Px(200), Height: style.Px(50)},
		Children: []*Node{a, b},
	}
	var e Engine
	e.Layout(root, Size{})
	assertBox(t, "a", a.Layout, Box{0, 0, 100, 50})
	assertBox(t, "b", b.Layout, Box{100, 0, 100, 50})
}

func TestMeasureReceivesFiniteOrInfiniteCrossConstraint(t *testing.T) {
	got := Constraints{MaxWidth: -1, MaxHeight: -1}
	leaf := &Node{Measure: func(c Constraints) Size {
		got = c
		return Size{Width: 10, Height: 10}
	}}
	root := &Node{
		Style:    style.Style{Width: style.Px(100), Height: style.Px(50)},
		Children: []*Node{leaf},
	}
	var e Engine
	e.Layout(root, Size{})
	if math.IsNaN(float64(got.MaxWidth)) || math.IsNaN(float64(got.MaxHeight)) {
		t.Errorf("Measure constraints contained NaN: %+v", got)
	}
}

func TestFlexWrapBasic(t *testing.T) {
	// Three 60-px items in a 150-px row with Wrap: items 1+2 fit on the
	// first line (60+60=120<=150), item 3 wraps onto the second line.
	a := &Node{Style: style.Style{Width: style.Px(60), Height: style.Px(20)}}
	b := &Node{Style: style.Style{Width: style.Px(60), Height: style.Px(20)}}
	c := &Node{Style: style.Style{Width: style.Px(60), Height: style.Px(20)}}
	root := &Node{
		Style: style.Style{
			Width: style.Px(150), Height: style.Px(100),
			FlexWrap: style.Wrap,
		},
		Children: []*Node{a, b, c},
	}
	var e Engine
	e.Layout(root, Size{})

	if !near(a.Layout.Y, 0) || !near(b.Layout.Y, 0) {
		t.Errorf("a/b should be on first line at Y=0: a.Y=%v b.Y=%v", a.Layout.Y, b.Layout.Y)
	}
	if c.Layout.Y <= 0 {
		t.Errorf("c should wrap to second line: c.Y=%v", c.Layout.Y)
	}
	if !near(c.Layout.X, 0) {
		t.Errorf("c should restart at main-start: c.X=%v", c.Layout.X)
	}
}

func TestFlexWrapWithGapAffectsBreak(t *testing.T) {
	// Two 60-px items with main-gap=40 in a 150-px row: total 160 > 150,
	// so the second item wraps even though raw widths sum to 120.
	a := &Node{Style: style.Style{Width: style.Px(60), Height: style.Px(20)}}
	b := &Node{Style: style.Style{Width: style.Px(60), Height: style.Px(20)}}
	root := &Node{
		Style: style.Style{
			Width: style.Px(150), Height: style.Px(80),
			Gap:      40,
			FlexWrap: style.Wrap,
		},
		Children: []*Node{a, b},
	}
	var e Engine
	e.Layout(root, Size{})
	if !near(a.Layout.Y, 0) {
		t.Errorf("a Y = %v want 0", a.Layout.Y)
	}
	if b.Layout.Y <= 0 {
		t.Errorf("b should wrap due to gap: Y=%v", b.Layout.Y)
	}
}

func TestFlexWrapReverseStacksFromEnd(t *testing.T) {
	// WrapReverse: second line is laid out above the first.
	a := &Node{Style: style.Style{Width: style.Px(60), Height: style.Px(20)}}
	b := &Node{Style: style.Style{Width: style.Px(60), Height: style.Px(20)}}
	c := &Node{Style: style.Style{Width: style.Px(60), Height: style.Px(20)}}
	root := &Node{
		Style: style.Style{
			Width: style.Px(100), Height: style.Px(100),
			FlexWrap:     style.WrapReverse,
			AlignContent: style.AlignContentStart,
		},
		Children: []*Node{a, b, c},
	}
	var e Engine
	e.Layout(root, Size{})
	// First line (a) ends up below second line (b,c). With three items in
	// 100-wide rows of 60, each item gets its own line: a alone, b alone, c alone.
	// Reverse stacks them so c at top, b middle, a bottom.
	if !(c.Layout.Y < b.Layout.Y && b.Layout.Y < a.Layout.Y) {
		t.Errorf("expected reverse cross order: a=%v b=%v c=%v", a.Layout.Y, b.Layout.Y, c.Layout.Y)
	}
}

func TestFlexWrapStretchExpandsLines(t *testing.T) {
	// Two lines in a 100-tall container with AlignContent=Stretch.
	// Each line's natural cross is 20, so they should grow to 50 each.
	a := &Node{Style: style.Style{Width: style.Px(80), Height: style.Px(20)}}
	b := &Node{Style: style.Style{Width: style.Px(80), Height: style.Px(20)}}
	root := &Node{
		Style: style.Style{
			Width: style.Px(100), Height: style.Px(100),
			FlexWrap:     style.Wrap,
			AlignContent: style.AlignContentStretch,
		},
		Children: []*Node{a, b},
	}
	var e Engine
	e.Layout(root, Size{})
	if !near(b.Layout.Y-a.Layout.Y, 50) {
		t.Errorf("expected stretched line spacing of 50, got %v", b.Layout.Y-a.Layout.Y)
	}
}

func TestFlexWrapSpaceBetweenDistributesFree(t *testing.T) {
	a := &Node{Style: style.Style{Width: style.Px(80), Height: style.Px(20)}}
	b := &Node{Style: style.Style{Width: style.Px(80), Height: style.Px(20)}}
	root := &Node{
		Style: style.Style{
			Width: style.Px(100), Height: style.Px(100),
			FlexWrap:     style.Wrap,
			AlignContent: style.AlignContentSpaceBetween,
		},
		Children: []*Node{a, b},
	}
	var e Engine
	e.Layout(root, Size{})
	if !near(a.Layout.Y, 0) {
		t.Errorf("a should sit at start, Y=%v", a.Layout.Y)
	}
	if !near(b.Layout.Y, 80) {
		t.Errorf("b should sit at end (100-20), Y=%v", b.Layout.Y)
	}
}

func TestFlexWrapNoOpForSingleFittingLine(t *testing.T) {
	// All items fit in one line; wrap mode must be a no-op semantically.
	a := &Node{Style: style.Style{Width: style.Px(40)}}
	b := &Node{Style: style.Style{Width: style.Px(40)}}
	root := &Node{
		Style: style.Style{
			Width: style.Px(200), Height: style.Px(50),
			FlexWrap: style.Wrap,
		},
		Children: []*Node{a, b},
	}
	var e Engine
	e.Layout(root, Size{})
	if !near(a.Layout.Y, b.Layout.Y) {
		t.Errorf("single-line wrap should keep items co-linear: a.Y=%v b.Y=%v", a.Layout.Y, b.Layout.Y)
	}
}

func TestFlexWrapGrowDistributesPerLine(t *testing.T) {
	// Two items per line, FlexGrow=1; each line independently fills its
	// available main-axis space.
	mk := func() *Node {
		return &Node{Style: style.Style{Width: style.Px(40), Height: style.Px(20), FlexGrow: 1}}
	}
	a, b, c, d := mk(), mk(), mk(), mk()
	root := &Node{
		Style: style.Style{
			Width: style.Px(100), Height: style.Px(100),
			FlexWrap: style.Wrap,
		},
		Children: []*Node{a, b, c, d},
	}
	var e Engine
	e.Layout(root, Size{})

	// With wrap, items pack greedily: 40+40=80<=100 fits, third item
	// wraps. So lines are [a,b] and [c,d].
	if !near(a.Layout.Y, b.Layout.Y) || !near(c.Layout.Y, d.Layout.Y) {
		t.Errorf("expected pairs on same line: %v %v %v %v", a.Layout.Y, b.Layout.Y, c.Layout.Y, d.Layout.Y)
	}
	if a.Layout.Y == c.Layout.Y {
		t.Errorf("expected wrap to second line: %v == %v", a.Layout.Y, c.Layout.Y)
	}
	// Per-line grow: each line has 20px free; each item gets 10px extra → 50.
	if !near(a.Layout.Width, 50) {
		t.Errorf("a grew to %v, want 50", a.Layout.Width)
	}
}

func BenchmarkLayoutFlatRow100(b *testing.B) {
	children := make([]*Node, 100)
	for i := range children {
		children[i] = &Node{Style: style.Style{FlexGrow: 1}}
	}
	root := &Node{
		Style:    style.Style{Width: style.Px(1000), Height: style.Px(50)},
		Children: children,
	}
	var e Engine
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		e.Layout(root, Size{})
	}
}

func BenchmarkLayoutNestedDepth10(b *testing.B) {
	leaf := &Node{Style: style.Style{FlexGrow: 1}}
	cur := leaf
	for i := 0; i < 10; i++ {
		cur = &Node{
			Style:    style.Style{FlexGrow: 1, Padding: style.All(2)},
			Children: []*Node{cur},
		}
	}
	root := &Node{
		Style:    style.Style{Width: style.Px(500), Height: style.Px(500)},
		Children: []*Node{cur},
	}
	var e Engine
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		e.Layout(root, Size{})
	}
}
