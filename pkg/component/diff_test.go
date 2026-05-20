package component

import (
	"testing"

	"github.com/redstone-md/Gale/pkg/style"
)

func TestDiffNilNil(t *testing.T) {
	if got := Diff(nil, nil); got != nil {
		t.Errorf("nil/nil should be no patches, got %v", got)
	}
}

func TestDiffNilToTree(t *testing.T) {
	next := Row(style.Style{})
	got := Diff(nil, next)
	if len(got) != 1 || got[0].Kind != PatchReplace || got[0].NewNode != next {
		t.Errorf("expected single replace patch, got %+v", got)
	}
}

func TestDiffTreeToNil(t *testing.T) {
	old := Row(style.Style{})
	got := Diff(old, nil)
	if len(got) != 1 || got[0].Kind != PatchReplace || got[0].NewNode != nil {
		t.Errorf("expected single replace-with-nil patch, got %+v", got)
	}
}

func TestDiffIdenticalEmptyTree(t *testing.T) {
	a := Row(style.Style{Gap: 4})
	b := Row(style.Style{Gap: 4})
	if got := Diff(a, b); len(got) != 0 {
		t.Errorf("identical trees should produce no patches, got %v", got)
	}
}

func TestDiffStyleChange(t *testing.T) {
	a := Row(style.Style{Gap: 4})
	b := Row(style.Style{Gap: 8})
	got := Diff(a, b)
	if len(got) != 1 || got[0].Kind != PatchUpdateStyle {
		t.Errorf("expected single style update, got %+v", got)
	}
}

func TestDiffTextChange(t *testing.T) {
	a := Text("hi", TextStyle{Size: 14})
	b := Text("bye", TextStyle{Size: 14})
	got := Diff(a, b)
	if len(got) != 1 || got[0].Kind != PatchUpdateText {
		t.Errorf("expected text update, got %+v", got)
	}
}

func TestDiffLeafToContainer(t *testing.T) {
	a := Text("hi", TextStyle{})
	b := Row(style.Style{})
	got := Diff(a, b)
	if len(got) != 1 || got[0].Kind != PatchReplace {
		t.Errorf("leaf->container should be replace, got %+v", got)
	}
}

func TestDiffPositionalInsert(t *testing.T) {
	a := Row(style.Style{}, Children(Text("a", TextStyle{})))
	b := Row(style.Style{}, Children(Text("a", TextStyle{}), Text("b", TextStyle{})))
	got := Diff(a, b)
	if len(got) != 1 || got[0].Kind != PatchInsertChild || got[0].Index != 1 {
		t.Errorf("expected single insert at 1, got %+v", got)
	}
}

func TestDiffPositionalRemove(t *testing.T) {
	a := Row(style.Style{}, Children(Text("a", TextStyle{}), Text("b", TextStyle{})))
	b := Row(style.Style{}, Children(Text("a", TextStyle{})))
	got := Diff(a, b)
	if len(got) != 1 || got[0].Kind != PatchRemoveChild || got[0].Index != 1 {
		t.Errorf("expected single remove at 1, got %+v", got)
	}
}

func TestDiffKeyedReorder(t *testing.T) {
	mk := func(k string) *Node { return Row(style.Style{}, Key(k)) }
	a := Row(style.Style{}, Children(mk("x"), mk("y"), mk("z")))
	b := Row(style.Style{}, Children(mk("z"), mk("x"), mk("y")))
	got := Diff(a, b)

	// We expect moves but no inserts/removes since the set of keys is identical.
	for _, p := range got {
		if p.Kind == PatchInsertChild || p.Kind == PatchRemoveChild {
			t.Errorf("keyed reorder should not insert/remove: %+v", p)
		}
	}
	moves := 0
	for _, p := range got {
		if p.Kind == PatchMoveChild {
			moves++
		}
	}
	if moves == 0 {
		t.Errorf("expected at least one move patch")
	}
}

func TestDiffKeyedInsertAndRemove(t *testing.T) {
	mk := func(k string) *Node { return Row(style.Style{}, Key(k)) }
	a := Row(style.Style{}, Children(mk("x"), mk("y")))
	b := Row(style.Style{}, Children(mk("y"), mk("z")))
	got := Diff(a, b)

	var inserts, removes int
	for _, p := range got {
		switch p.Kind {
		case PatchInsertChild:
			inserts++
		case PatchRemoveChild:
			removes++
		}
	}
	if inserts != 1 {
		t.Errorf("expected 1 insert (z), got %v: %+v", inserts, got)
	}
	if removes != 1 {
		t.Errorf("expected 1 remove (x), got %v: %+v", removes, got)
	}
}

func TestDiffPathPropagates(t *testing.T) {
	leaf := func(s string) *Node { return Text(s, TextStyle{Size: 14}) }
	a := Row(style.Style{}, Children(leaf("a"), Row(style.Style{}, Children(leaf("b")))))
	b := Row(style.Style{}, Children(leaf("a"), Row(style.Style{}, Children(leaf("changed")))))
	got := Diff(a, b)
	if len(got) != 1 {
		t.Fatalf("expected one patch, got %+v", got)
	}
	if got[0].Kind != PatchUpdateText {
		t.Errorf("expected text update, got %v", got[0].Kind)
	}
	if len(got[0].Path) != 2 || got[0].Path[0] != 1 || got[0].Path[1] != 0 {
		t.Errorf("path = %v, want [1 0]", got[0].Path)
	}
}

func TestDiffHandlerChange(t *testing.T) {
	a := Row(style.Style{})
	b := Row(style.Style{}, OnTap(func() {}))
	got := Diff(a, b)
	found := false
	for _, p := range got {
		if p.Kind == PatchUpdateHandlers {
			found = true
		}
	}
	if !found {
		t.Errorf("expected handler update patch, got %+v", got)
	}
}

func TestDiffPathIsolation(t *testing.T) {
	// Path slices must not alias each other across patches, otherwise
	// downstream consumers that retain patches would observe corruption
	// when the diff function appends to its internal path buffer.
	leaf := func(s string) *Node { return Text(s, TextStyle{Size: 14}) }
	a := Row(style.Style{}, Children(leaf("a"), leaf("b")))
	b := Row(style.Style{}, Children(leaf("aa"), leaf("bb")))
	got := Diff(a, b)
	if len(got) != 2 {
		t.Fatalf("expected 2 patches, got %+v", got)
	}
	// Mutate path of first patch; second patch must remain intact.
	got[0].Path[0] = 99
	if got[1].Path[0] == 99 {
		t.Errorf("paths aliased: mutating one corrupted the other")
	}
}
