package layout

import (
	"testing"

	"github.com/redstone-md/Gale/pkg/style"
)

func TestAutoColumnChildUsesIntrinsicContentHeight(t *testing.T) {
	title := measuredBox(60, 10)
	body := measuredBox(120, 20)
	card := &Node{
		Style: style.Style{
			FlexDirection: style.Column,
			Padding:       style.All(5),
			Gap:           4,
		},
		Children: []*Node{title, body},
	}
	root := &Node{
		Style: style.Style{
			Width:         style.Px(200),
			Height:        style.Px(200),
			FlexDirection: style.Column,
		},
		Children: []*Node{card},
	}

	var e Engine
	e.Layout(root, Size{})

	assertBox(t, "card", card.Layout, Box{0, 0, 200, 44})
	assertBox(t, "title", title.Layout, Box{5, 5, 190, 10})
	assertBox(t, "body", body.Layout, Box{5, 19, 190, 20})
}

func TestAutoRowChildUsesIntrinsicContentWidth(t *testing.T) {
	left := measuredBox(30, 12)
	right := measuredBox(40, 20)
	group := &Node{
		Style: style.Style{
			Padding: style.Symmetric(2, 3),
			Gap:     7,
		},
		Children: []*Node{left, right},
	}
	root := &Node{
		Style:    style.Style{Width: style.Px(200), Height: style.Px(60)},
		Children: []*Node{group},
	}

	var e Engine
	e.Layout(root, Size{})

	assertBox(t, "group", group.Layout, Box{0, 0, 83, 60})
	assertBox(t, "left", left.Layout, Box{3, 2, 30, 56})
	assertBox(t, "right", right.Layout, Box{40, 2, 40, 56})
}

func measuredBox(w, h float32) *Node {
	return &Node{Measure: func(Constraints) Size { return Size{Width: w, Height: h} }}
}
