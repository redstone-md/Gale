package render

import (
	"testing"

	"github.com/redstone-md/Gale/pkg/component"
	"github.com/redstone-md/Gale/pkg/layout"
	"github.com/redstone-md/Gale/pkg/style"
)

func runLayout(root *component.Node, container layout.Size) *layout.Node {
	lt := root.ToLayout()
	var e layout.Engine
	e.Layout(lt, container)
	return lt
}

func TestBuildSkipsTransparentBoxes(t *testing.T) {
	tree := component.Container(style.Style{Width: style.Px(50), Height: style.Px(50)})
	lt := runLayout(tree, layout.Size{Width: 100, Height: 100})
	var list DrawList
	Build(lt, &list)
	if list.Len() != 0 {
		t.Errorf("transparent box should not emit commands: got %d", list.Len())
	}
}

func TestBuildEmitsFilledRect(t *testing.T) {
	tree := component.Container(style.Style{
		Width: style.Px(50), Height: style.Px(50),
		BackgroundColor: style.Hex("#abcdef"),
	})
	lt := runLayout(tree, layout.Size{Width: 100, Height: 100})
	var list DrawList
	Build(lt, &list)
	if list.Len() != 1 {
		t.Fatalf("expected 1 command, got %d", list.Len())
	}
	c := list.Commands[0]
	if c.Kind != CmdRect {
		t.Errorf("kind = %v, want CmdRect", c.Kind)
	}
	if c.Fill != style.Hex("#abcdef") {
		t.Errorf("fill = %+v", c.Fill)
	}
}

func TestBuildEmitsRoundedRectForRadius(t *testing.T) {
	tree := component.Container(style.Style{
		Width: style.Px(50), Height: style.Px(50),
		BackgroundColor: style.Hex("#fff"),
		BorderRadius:    8,
	})
	lt := runLayout(tree, layout.Size{Width: 100, Height: 100})
	var list DrawList
	Build(lt, &list)
	if list.Len() != 1 || list.Commands[0].Kind != CmdRoundedRect {
		t.Errorf("expected rounded rect, got %+v", list.Commands)
	}
	if list.Commands[0].Radius != 8 {
		t.Errorf("radius lost: %v", list.Commands[0].Radius)
	}
}

func TestBuildEmitsBorder(t *testing.T) {
	tree := component.Container(style.Style{
		Width: style.Px(50), Height: style.Px(50),
		BorderColor: style.Hex("#000"),
		BorderWidth: 2,
	})
	lt := runLayout(tree, layout.Size{Width: 100, Height: 100})
	var list DrawList
	Build(lt, &list)
	if list.Len() != 1 || list.Commands[0].Kind != CmdRoundedRect {
		t.Errorf("border-only box should emit rounded-rect-with-stroke")
	}
	if list.Commands[0].StrokeWidth != 2 {
		t.Errorf("stroke width lost: %v", list.Commands[0].StrokeWidth)
	}
}

func TestBuildEmitsText(t *testing.T) {
	tree := component.Text("hello", component.TextStyle{Size: 16, Color: style.Hex("#123456")})
	lt := runLayout(tree, layout.Size{Width: 200, Height: 100})
	var list DrawList
	Build(lt, &list)
	if list.Len() != 1 {
		t.Fatalf("expected 1 text command, got %d", list.Len())
	}
	c := list.Commands[0]
	if c.Kind != CmdText {
		t.Errorf("kind = %v, want CmdText", c.Kind)
	}
	if c.Text != "hello" {
		t.Errorf("text = %q", c.Text)
	}
	if c.TextSize != 16 {
		t.Errorf("size = %v", c.TextSize)
	}
	if c.TextColor != style.Hex("#123456") {
		t.Errorf("color lost: %+v", c.TextColor)
	}
}

func TestBuildOrderingDepthFirst(t *testing.T) {
	bg := component.Container(style.Style{
		Width:           style.Px(100),
		Height:          style.Px(100),
		BackgroundColor: style.Hex("#f00"),
	}, component.Children(
		component.Container(style.Style{
			Width:           style.Px(20),
			Height:          style.Px(20),
			BackgroundColor: style.Hex("#0f0"),
		}),
	))
	lt := runLayout(bg, layout.Size{Width: 200, Height: 200})
	var list DrawList
	Build(lt, &list)
	if list.Len() != 2 {
		t.Fatalf("expected 2 commands, got %d", list.Len())
	}
	if list.Commands[0].Fill != style.Hex("#f00") {
		t.Errorf("parent must paint first, got %+v first", list.Commands[0].Fill)
	}
	if list.Commands[1].Fill != style.Hex("#0f0") {
		t.Errorf("child must paint after parent, got %+v second", list.Commands[1].Fill)
	}
}

func TestBuildIgnoresZeroAreaBoxes(t *testing.T) {
	tree := component.Container(style.Style{
		Width: style.Px(0), Height: style.Px(20),
		BackgroundColor: style.Hex("#f00"),
	})
	lt := runLayout(tree, layout.Size{Width: 100, Height: 100})
	var list DrawList
	Build(lt, &list)
	if list.Len() != 0 {
		t.Errorf("zero-area box should be skipped, got %d cmds", list.Len())
	}
}

func TestBuildReuseBuffer(t *testing.T) {
	tree := component.Container(style.Style{
		Width: style.Px(10), Height: style.Px(10),
		BackgroundColor: style.Hex("#fff"),
	})
	lt := runLayout(tree, layout.Size{Width: 100, Height: 100})

	var list DrawList
	Build(lt, &list)
	first := list.Len()
	cap1 := cap(list.Commands)

	list.Reset()
	Build(lt, &list)
	if list.Len() != first {
		t.Errorf("second build produced different size: %d vs %d", list.Len(), first)
	}
	if cap(list.Commands) != cap1 {
		t.Errorf("capacity changed across frames: %d -> %d", cap1, cap(list.Commands))
	}
}

func TestBuildNilSafe(t *testing.T) {
	var list DrawList
	Build(nil, &list)
	if list.Len() != 0 {
		t.Errorf("nil root produced commands")
	}
}

func TestNoopRendererCounters(t *testing.T) {
	r := &NoopRenderer{}
	r.Begin(layout.Box{Width: 100, Height: 100})

	list := &DrawList{Commands: []Command{
		{Kind: CmdRect},
		{Kind: CmdText, Text: "x"},
	}}
	r.Submit(list)
	r.End()

	if r.FrameCount != 1 {
		t.Errorf("FrameCount = %d", r.FrameCount)
	}
	if r.CommandCount != 2 {
		t.Errorf("CommandCount = %d", r.CommandCount)
	}
}

func BenchmarkBuildSmallTree(b *testing.B) {
	tree := component.Row(
		style.Style{Width: style.Px(300), Height: style.Px(80),
			BackgroundColor: style.Hex("#1a1a1a"),
			Padding:         style.All(10),
		},
		component.Children(
			component.Text("Title", component.TextStyle{Size: 18, Color: style.Hex("#fff")}),
			component.Button("OK"),
		),
	)
	lt := runLayout(tree, layout.Size{Width: 800, Height: 600})

	var list DrawList
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		list.Reset()
		Build(lt, &list)
	}
}
