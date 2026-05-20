package component

import (
	"testing"

	"github.com/redstone-md/Gale/pkg/layout"
	"github.com/redstone-md/Gale/pkg/style"
)

func TestRowForcesDirection(t *testing.T) {
	n := Row(style.Style{FlexDirection: style.Column, Gap: 5})
	if n.Style.FlexDirection != style.Row {
		t.Errorf("Row should force FlexDirection: got %v", n.Style.FlexDirection)
	}
	if n.Style.Gap != 5 {
		t.Errorf("Other Style fields should pass through: got Gap=%v", n.Style.Gap)
	}
}

func TestColumnForcesDirection(t *testing.T) {
	n := Column(style.Style{})
	if n.Style.FlexDirection != style.Column {
		t.Errorf("Column should force FlexDirection: got %v", n.Style.FlexDirection)
	}
}

func TestChildrenFiltersNil(t *testing.T) {
	a := &Node{}
	c := &Node{}
	n := Row(style.Style{}, Children(a, nil, c, nil))
	if len(n.Children) != 2 {
		t.Fatalf("expected 2 children, got %v", len(n.Children))
	}
	if n.Children[0] != a || n.Children[1] != c {
		t.Errorf("children order or identity wrong: %v", n.Children)
	}
}

func TestChildrenDoesNotAliasCaller(t *testing.T) {
	// The builder must not retain a reference to the caller's variadic
	// backing array; mutating the caller's slice should not affect the
	// node.
	caller := []*Node{{}, {}}
	n := Row(style.Style{}, Children(caller...))
	caller[0] = nil
	if n.Children[0] == nil {
		t.Errorf("Children option aliased caller's variadic backing array")
	}
}

func TestKeyOption(t *testing.T) {
	n := Row(style.Style{}, Key("hello"))
	if n.Key != "hello" {
		t.Errorf("Key option failed: %v", n.Key)
	}
}

func TestHandlerOptions(t *testing.T) {
	n := Row(style.Style{},
		OnTap(func() {}),
		OnHover(func(bool) {}),
		OnFocus(func(bool) {}),
	)
	if n.Handlers.OnTap == nil {
		t.Error("OnTap not installed")
	}
	if n.Handlers.OnHover == nil {
		t.Error("OnHover not installed")
	}
	if n.Handlers.OnFocus == nil {
		t.Error("OnFocus not installed")
	}
}

func TestTextNodeShape(t *testing.T) {
	n := Text("hi", TextStyle{Size: 16})
	if n.Text == nil {
		t.Fatal("text content missing")
	}
	if n.Text.Value != "hi" {
		t.Errorf("value = %q", n.Text.Value)
	}
	if n.Text.Style.Size != 16 {
		t.Errorf("size = %v", n.Text.Style.Size)
	}
	if !n.IsLeaf() {
		t.Error("text node should be a leaf")
	}
	if n.Measure == nil {
		t.Error("text should provide a measure function")
	}
}

func TestTextMeasureUsesSizeAndLength(t *testing.T) {
	n := Text("hello", TextStyle{Size: 20})
	s := n.Measure(layout.Constraints{MaxWidth: 1000, MaxHeight: 1000})
	// Real shaping with the Go font at 20px sits around 43–55 wide for
	// "hello"; the exact value depends on glyph advances. Sanity-check
	// the ballpark and assert monotonic scaling further down.
	if s.Width < 30 || s.Width > 70 {
		t.Errorf("width out of plausible range: %v", s.Width)
	}
	if s.Height < 20 || s.Height > 30 {
		t.Errorf("line height out of plausible range: %v", s.Height)
	}
}

func TestTextMeasureClampsToMaxWidth(t *testing.T) {
	n := Text("hello world this is long", TextStyle{Size: 16})
	s := n.Measure(layout.Constraints{MaxWidth: 50})
	if s.Width > 50 {
		t.Errorf("measured width %v exceeded constraint 50", s.Width)
	}
}

func TestTextDefaultsApplied(t *testing.T) {
	n := Text("x", TextStyle{}) // no size, no line height
	s := n.Measure(layout.Constraints{MaxWidth: 1000})
	if s.Height <= 0 {
		t.Errorf("default line height not applied: %v", s.Height)
	}
}

func TestButtonHasDefaultStyle(t *testing.T) {
	b := Button("Save", OnTap(func() {}))
	if b.Style.BorderRadius == 0 {
		t.Error("button should have default border radius")
	}
	if b.Style.Padding.IsZero() {
		t.Error("button should have default padding")
	}
	if b.Handlers.OnTap == nil {
		t.Error("button OnTap not installed")
	}
	if len(b.Children) != 1 || b.Children[0].Text == nil {
		t.Fatalf("button should contain a text child")
	}
	if b.Children[0].Text.Value != "Save" {
		t.Errorf("label = %q", b.Children[0].Text.Value)
	}
}

func TestSpacerGrowsToOne(t *testing.T) {
	s := Spacer()
	if s.Style.FlexGrow != 1 {
		t.Errorf("spacer FlexGrow = %v want 1", s.Style.FlexGrow)
	}
}

func TestMergeStylePreservesUnset(t *testing.T) {
	n := Row(style.Style{Padding: style.All(10), Gap: 4})
	MergeStyle(style.Style{Gap: 8, BackgroundColor: style.Hex("#ff0000")})(n)
	if n.Style.Padding != style.All(10) {
		t.Errorf("Padding overwritten: %+v", n.Style.Padding)
	}
	if n.Style.Gap != 8 {
		t.Errorf("Gap not merged: %v", n.Style.Gap)
	}
	if n.Style.BackgroundColor == (style.Color{}) {
		t.Error("BackgroundColor not merged")
	}
}

func TestWithStyleReplaces(t *testing.T) {
	n := Row(style.Style{Padding: style.All(10)})
	WithStyle(style.Style{BackgroundColor: style.Hex("#fff")})(n)
	if !n.Style.Padding.IsZero() {
		t.Error("WithStyle should fully replace, not merge")
	}
}

func TestToLayoutShapesTree(t *testing.T) {
	tree := Row(
		style.Style{Gap: 8, Width: style.Px(200)},
		Children(
			Text("Hi", TextStyle{Size: 14}),
			Button("Go"),
		),
	)
	lt := tree.ToLayout()
	if lt.Style.Width != style.Px(200) {
		t.Errorf("style not copied: %v", lt.Style.Width)
	}
	if len(lt.Children) != 2 {
		t.Fatalf("children = %v", len(lt.Children))
	}
	if lt.Children[0].Measure == nil {
		t.Error("text measure should propagate to layout node")
	}
	if lt.Data != tree {
		t.Error("Data should point back at component node")
	}
}

func TestToLayoutNilSafe(t *testing.T) {
	var n *Node
	if n.ToLayout() != nil {
		t.Error("nil component should produce nil layout")
	}
}

func TestAccessibilityAttributes(t *testing.T) {
	// Text default accessibility
	t1 := Text("Hello World", TextStyle{Size: 14})
	if t1.A11yRole != RoleStaticText {
		t.Errorf("expected RoleStaticText, got %q", t1.A11yRole)
	}
	if t1.A11yLabel != "Hello World" {
		t.Errorf("expected label 'Hello World', got %q", t1.A11yLabel)
	}

	// Button default accessibility
	b1 := Button("Click Me")
	if b1.A11yRole != RoleButton {
		t.Errorf("expected RoleButton, got %q", b1.A11yRole)
	}
	if b1.A11yLabel != "Click Me" {
		t.Errorf("expected label 'Click Me', got %q", b1.A11yLabel)
	}

	// Custom Options
	container := Container(style.Style{},
		WithA11yRole(RoleCheckbox),
		WithA11yLabel("Enable Notifications"),
		WithA11yHint("Toggles push notifications"),
		WithA11yValue("true"),
	)
	if container.A11yRole != RoleCheckbox {
		t.Errorf("expected RoleCheckbox, got %q", container.A11yRole)
	}
	if container.A11yLabel != "Enable Notifications" {
		t.Errorf("expected label 'Enable Notifications', got %q", container.A11yLabel)
	}
	if container.A11yHint != "Toggles push notifications" {
		t.Errorf("expected hint 'Toggles push notifications', got %q", container.A11yHint)
	}
	if container.A11yValue != "true" {
		t.Errorf("expected value 'true', got %q", container.A11yValue)
	}
}
