package gale_test

import (
	"testing"
	"time"

	"github.com/redstone-md/Gale"
)

// TestDesignDocExample reproduces the API surface promised by DESIGN.md
// to guarantee the public package keeps shipping that ergonomic.
func TestDesignDocExample(t *testing.T) {
	clicked := 0
	root := gale.Row(
		gale.Style{
			Width:           gale.Percent(100),
			Height:          gale.Px(80),
			JustifyContent:  gale.JustifySpaceBetween,
			BackgroundColor: gale.Hex("#1a1a1a"),
			Padding:         gale.All(16),
		},
		gale.Children(
			gale.Text("Hello World", gale.TextStyle{Color: gale.Hex("#ffffff"), Size: 18}),
			gale.Button("Click Me",
				gale.OnTap(func() { clicked++ }),
			),
		),
	)
	if root == nil {
		t.Fatal("Row returned nil")
	}
	if len(root.Children) != 2 {
		t.Fatalf("expected 2 children, got %d", len(root.Children))
	}
	if root.Children[0].Text == nil {
		t.Fatal("first child should be text")
	}
	if root.Children[1].Handlers.OnTap == nil {
		t.Fatal("button OnTap not wired")
	}
	root.Children[1].Handlers.OnTap()
	if clicked != 1 {
		t.Errorf("clicked = %d, want 1", clicked)
	}
}

// TestReactiveIntegration exercises a real signal+component composition.
// The component function reads a signal, and an Effect re-renders when
// the signal changes — modelling the runtime's render loop.
func TestReactiveIntegration(t *testing.T) {
	count := gale.NewSignal(0)
	renders := 0

	render := func() *gale.Node {
		renders++
		return gale.Column(
			gale.Style{Gap: 4},
			gale.Children(
				gale.Text("count", gale.TextStyle{}),
				gale.Button("inc", gale.OnTap(func() {
					count.Set(count.Peek() + 1)
				})),
			),
		)
	}

	var tree *gale.Node
	dispose := gale.Effect(func() {
		count.Get()
		tree = render()
	})
	defer dispose()

	if renders != 1 {
		t.Errorf("initial render missing: %d", renders)
	}
	if tree == nil {
		t.Fatal("tree not built")
	}
	tree.Children[1].Handlers.OnTap()
	if renders != 2 {
		t.Errorf("effect did not re-run on signal change: %d", renders)
	}
	if count.Get() != 1 {
		t.Errorf("counter not incremented: %d", count.Get())
	}
}

func TestLayoutIntegration(t *testing.T) {
	root := gale.Row(
		gale.Style{Width: gale.Px(300), Height: gale.Px(50), Gap: 10},
		gale.Children(
			gale.Container(gale.Style{Width: gale.Px(80)}),
			gale.Container(gale.Style{FlexGrow: 1}),
			gale.Container(gale.Style{Width: gale.Px(60)}),
		),
	)
	lt := root.ToLayout()
	var e gale.LayoutEngine
	e.Layout(lt, gale.LayoutSize{Width: 1000, Height: 1000})

	if got := lt.Children[1].Layout.Width; got != 140 {
		t.Errorf("middle width = %v, want 140 (300-80-60-2*gap)", got)
	}
}

func TestPhase3Integration(t *testing.T) {
	// 1. Accessibility attributes
	btn := gale.Button("Click Me", gale.WithA11yHint("Triggers an action"))
	if btn.A11yRole != gale.RoleButton {
		t.Errorf("expected RoleButton, got %q", btn.A11yRole)
	}
	if btn.A11yLabel != "Click Me" {
		t.Errorf("expected label 'Click Me', got %q", btn.A11yLabel)
	}
	if btn.A11yHint != "Triggers an action" {
		t.Errorf("expected hint 'Triggers an action', got %q", btn.A11yHint)
	}

	// 2. Theming
	gale.CurrentTheme.Set(gale.ThemeDark)
	if gale.CurrentTheme.Get().Background != gale.ThemeDark.Background {
		t.Errorf("expected dark background, got %v", gale.CurrentTheme.Get().Background)
	}
	gale.CurrentTheme.Set(gale.ThemeLight)
	if gale.CurrentTheme.Get().Background != gale.ThemeLight.Background {
		t.Errorf("expected light background, got %v", gale.CurrentTheme.Get().Background)
	}

	// 3. Animations
	sig := gale.NewSignal[float32](0.0)
	done := gale.Animate(sig, 100.0, 50*time.Millisecond, gale.EaseLinear)
	select {
	case <-done:
		if sig.Get() != 100.0 {
			t.Errorf("expected animated value to reach 100.0, got %v", sig.Get())
		}
	case <-time.After(300 * time.Millisecond):
		t.Fatal("animation timed out")
	}
}
