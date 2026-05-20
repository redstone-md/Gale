package software

import (
	"image/color"
	"testing"

	"github.com/redstone-md/Gale/pkg/component"
	"github.com/redstone-md/Gale/pkg/layout"
	"github.com/redstone-md/Gale/pkg/render"
	"github.com/redstone-md/Gale/pkg/style"
)

func buildAndSubmit(t *testing.T, tree *component.Node, viewport layout.Size) *Backend {
	t.Helper()
	lt := tree.ToLayout()
	var e layout.Engine
	e.Layout(lt, viewport)

	var list render.DrawList
	render.Build(lt, &list)

	b := New()
	b.Begin(layout.Box{Width: viewport.Width, Height: viewport.Height})
	b.Submit(&list)
	b.End()
	return b
}

func TestBackendBufferAllocation(t *testing.T) {
	b := New()
	b.Begin(layout.Box{Width: 80, Height: 60})
	img := b.Image()
	if img == nil {
		t.Fatal("nil image after Begin")
	}
	if dx := img.Bounds().Dx(); dx != 80 {
		t.Errorf("width = %d, want 80", dx)
	}
	if dy := img.Bounds().Dy(); dy != 60 {
		t.Errorf("height = %d, want 60", dy)
	}
}

func TestBackendResizesOnNewViewport(t *testing.T) {
	b := New()
	b.Begin(layout.Box{Width: 50, Height: 50})
	first := b.Image()
	b.Begin(layout.Box{Width: 100, Height: 100})
	second := b.Image()
	if first == second {
		t.Errorf("expected new buffer for new viewport")
	}
	if second.Bounds().Dx() != 100 {
		t.Errorf("resize failed: %v", second.Bounds())
	}
}

func TestFillRectPaintsPixels(t *testing.T) {
	tree := component.Container(style.Style{
		Width: style.Px(20), Height: style.Px(20),
		BackgroundColor: style.Hex("#ff0000"),
	})
	b := buildAndSubmit(t, tree, layout.Size{Width: 40, Height: 40})

	// Pixel inside the rect should be red; outside should be transparent.
	if got := b.Image().RGBAAt(10, 10); got.R != 255 || got.A != 255 {
		t.Errorf("inside pixel = %+v, want red", got)
	}
	if got := b.Image().RGBAAt(30, 30); got.A != 0 {
		t.Errorf("outside pixel should be transparent, got %+v", got)
	}
}

func TestRoundedRectClearsCorners(t *testing.T) {
	tree := component.Container(style.Style{
		Width: style.Px(20), Height: style.Px(20),
		BackgroundColor: style.Hex("#0000ff"),
		BorderRadius:    10, // maximum: fully circular
	})
	b := buildAndSubmit(t, tree, layout.Size{Width: 40, Height: 40})

	// Centre should be blue, corner should be transparent.
	if got := b.Image().RGBAAt(10, 10); got.B != 255 {
		t.Errorf("centre pixel not blue: %+v", got)
	}
	if got := b.Image().RGBAAt(1, 1); got.A != 0 {
		t.Errorf("rounded corner should be empty: %+v", got)
	}
}

func TestStrokeRectPaintsBorder(t *testing.T) {
	tree := component.Container(style.Style{
		Width: style.Px(20), Height: style.Px(20),
		BorderColor: style.Hex("#000000"),
		BorderWidth: 2,
	})
	b := buildAndSubmit(t, tree, layout.Size{Width: 40, Height: 40})

	// Pixel inside the border ring should be black.
	if got := b.Image().RGBAAt(0, 0); got.R != 0 || got.A != 255 {
		// Top-left corner pixel: black border.
		t.Errorf("border pixel = %+v, want black", got)
	}
	// Centre of the box should still be empty (no fill).
	if got := b.Image().RGBAAt(10, 10); got.A != 0 {
		t.Errorf("interior should be empty without fill: %+v", got)
	}
}

func TestTextDrawsSomePixels(t *testing.T) {
	tree := component.Text("Hi", component.TextStyle{
		Size:  16,
		Color: style.Hex("#ff00ff"),
	})
	b := buildAndSubmit(t, tree, layout.Size{Width: 80, Height: 40})

	// Scan the image; expect at least a few non-transparent magenta pixels.
	img := b.Image()
	hits := 0
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			c := img.RGBAAt(x, y)
			if c.A > 0 && c.R == 255 && c.B == 255 {
				hits++
			}
		}
	}
	if hits < 5 {
		t.Errorf("expected glyph pixels in magenta, got %d", hits)
	}
}

func TestClipStackScopesDrawing(t *testing.T) {
	b := New()
	b.Begin(layout.Box{Width: 50, Height: 50})

	var list render.DrawList
	list.Append(render.Command{
		Kind: render.CmdPushClip,
		Box:  layout.Box{X: 0, Y: 0, Width: 10, Height: 10},
	})
	list.Append(render.Command{
		Kind: render.CmdRect,
		Box:  layout.Box{X: 0, Y: 0, Width: 50, Height: 50},
		Fill: style.Hex("#00ff00"),
	})
	list.Append(render.Command{Kind: render.CmdPopClip})

	b.Submit(&list)
	b.End()

	// Pixel inside the clip is green.
	if got := b.Image().RGBAAt(5, 5); got.G != 255 {
		t.Errorf("inside clip pixel = %+v", got)
	}
	// Pixel outside the clip is untouched.
	if got := b.Image().RGBAAt(20, 20); got.A != 0 {
		t.Errorf("outside clip pixel = %+v", got)
	}
}

func TestTransparentFillSkipsDraw(t *testing.T) {
	b := New()
	b.Begin(layout.Box{Width: 10, Height: 10})
	var list render.DrawList
	list.Append(render.Command{
		Kind: render.CmdRect,
		Box:  layout.Box{X: 0, Y: 0, Width: 10, Height: 10},
		Fill: style.Color{}, // fully transparent
	})
	b.Submit(&list)
	b.End()
	if got := b.Image().RGBAAt(0, 0); got != (color.RGBA{}) {
		t.Errorf("transparent fill should be a no-op, got %+v", got)
	}
}

func BenchmarkSoftwareFrame(b *testing.B) {
	tree := component.Row(
		style.Style{Width: style.Px(300), Height: style.Px(80),
			BackgroundColor: style.Hex("#1a1a1a"),
			Padding:         style.All(10),
			BorderRadius:    8,
		},
		component.Children(
			component.Text("Title", component.TextStyle{Size: 18, Color: style.Hex("#ffffff")}),
			component.Button("OK"),
		),
	)
	lt := tree.ToLayout()
	var e layout.Engine
	e.Layout(lt, layout.Size{Width: 800, Height: 600})
	var list render.DrawList
	render.Build(lt, &list)

	bk := New()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		bk.Begin(layout.Box{Width: 800, Height: 600})
		bk.Submit(&list)
		bk.End()
	}
}
