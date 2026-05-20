package component

// PatchKind enumerates the kinds of incremental updates the diff
// algorithm emits when comparing two component trees.
type PatchKind uint8

const (
	// PatchReplace replaces the node at Path with NewNode entirely.
	PatchReplace PatchKind = iota
	// PatchUpdateStyle replaces the Style of the node at Path.
	PatchUpdateStyle
	// PatchUpdateText replaces the TextContent of the node at Path.
	PatchUpdateText
	// PatchUpdateHandlers replaces the Handlers of the node at Path.
	PatchUpdateHandlers
	// PatchInsertChild inserts NewNode as a child of the node at Path
	// at position Index.
	PatchInsertChild
	// PatchRemoveChild removes the child at Index of the node at Path.
	PatchRemoveChild
	// PatchMoveChild relocates the child at Index of the node at Path
	// to NewIndex while preserving its subtree.
	PatchMoveChild
)

// Patch is a single edit to apply to the previously-rendered tree to
// bring it into agreement with the new tree.
type Patch struct {
	Kind     PatchKind
	Path     []int
	Index    int
	NewIndex int
	NewNode  *Node
}

// Diff computes the minimal sequence of patches that transforms the
// retained tree `old` into the freshly-rendered tree `next`. Both
// inputs may be nil; nil-to-nil yields no patches, nil-to-X yields a
// single PatchReplace at the empty path, and X-to-nil also yields a
// single PatchReplace at the empty path with NewNode=nil.
//
// The algorithm handles keyed children: when any sibling has a non-empty
// Key, the entire sibling list is matched by key rather than by
// position. Mixing keyed and unkeyed siblings is allowed; unkeyed
// children are matched positionally relative to the first available
// slot left by the keyed pass.
//
// Diff itself does not apply patches; it only describes the work. See
// [Apply] for the in-memory application.
func Diff(old, next *Node) []Patch {
	if old == nil && next == nil {
		return nil
	}
	if old == nil || next == nil {
		return []Patch{{Kind: PatchReplace, Path: []int{}, NewNode: next}}
	}
	var patches []Patch
	diffNode(old, next, []int{}, &patches)
	return patches
}

func diffNode(a, b *Node, path []int, out *[]Patch) {
	if differentShape(a, b) {
		*out = append(*out, Patch{Kind: PatchReplace, Path: clonePath(path), NewNode: b})
		return
	}
	if a.Style != b.Style {
		*out = append(*out, Patch{Kind: PatchUpdateStyle, Path: clonePath(path), NewNode: b})
	}
	if a.IsLeaf() {
		if !textEqual(a.Text, b.Text) {
			*out = append(*out, Patch{Kind: PatchUpdateText, Path: clonePath(path), NewNode: b})
		}
	}
	if !handlersEqual(a.Handlers, b.Handlers) {
		*out = append(*out, Patch{Kind: PatchUpdateHandlers, Path: clonePath(path), NewNode: b})
	}
	if !a.IsLeaf() {
		diffChildren(a, b, path, out)
	}
}

// differentShape reports whether a and b cannot be reconciled into the
// same retained node and must be replaced wholesale. A leaf becoming a
// container (or vice versa) qualifies, as does a key mismatch on a
// keyed node.
func differentShape(a, b *Node) bool {
	if a.IsLeaf() != b.IsLeaf() {
		return true
	}
	if a.Key != b.Key {
		return true
	}
	return false
}

func textEqual(a, b *TextContent) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.Value == b.Value && a.Style == b.Style
}

func handlersEqual(a, b Handlers) bool {
	// Function values cannot be compared with ==, so we treat handlers
	// as equal only when both are nil. Any non-nil handler is conserva-
	// tively considered a change so the new closure replaces the old.
	if (a.OnTap == nil) != (b.OnTap == nil) {
		return false
	}
	if (a.OnHover == nil) != (b.OnHover == nil) {
		return false
	}
	if (a.OnFocus == nil) != (b.OnFocus == nil) {
		return false
	}
	// If any handler is present on both, assume it may have changed.
	if a.OnTap != nil || a.OnHover != nil || a.OnFocus != nil {
		return false
	}
	return true
}

func diffChildren(a, b *Node, path []int, out *[]Patch) {
	if anyKeyed(a.Children) || anyKeyed(b.Children) {
		diffChildrenKeyed(a, b, path, out)
		return
	}

	// Positional diff: common prefix is reconciled in place, the
	// remainder is added or removed at the tail.
	la := len(a.Children)
	lb := len(b.Children)
	min := la
	if lb < min {
		min = lb
	}
	for i := 0; i < min; i++ {
		diffNode(a.Children[i], b.Children[i], append(path, i), out)
	}
	for i := la; i < lb; i++ {
		*out = append(*out, Patch{
			Kind:    PatchInsertChild,
			Path:    clonePath(path),
			Index:   i,
			NewNode: b.Children[i],
		})
	}
	for i := la - 1; i >= lb; i-- {
		*out = append(*out, Patch{
			Kind:  PatchRemoveChild,
			Path:  clonePath(path),
			Index: i,
		})
	}
}

func diffChildrenKeyed(a, b *Node, path []int, out *[]Patch) {
	// Build an index from key -> position in old.children. Unkeyed nodes
	// participate via a positional fallback queue.
	oldKeyed := map[string]int{}
	oldUnkeyed := make([]int, 0, len(a.Children))
	for i, c := range a.Children {
		if c.Key != "" {
			oldKeyed[c.Key] = i
		} else {
			oldUnkeyed = append(oldUnkeyed, i)
		}
	}

	// Mark which old indexes have been consumed by the new tree.
	consumed := make([]bool, len(a.Children))

	// Phase 1: emit updates and moves in new order.
	unkeyedCursor := 0
	for newIdx, c := range b.Children {
		var oldIdx int
		var found bool
		if c.Key != "" {
			oldIdx, found = oldKeyed[c.Key]
		} else if unkeyedCursor < len(oldUnkeyed) {
			oldIdx = oldUnkeyed[unkeyedCursor]
			unkeyedCursor++
			found = true
		}
		if found {
			consumed[oldIdx] = true
			diffNode(a.Children[oldIdx], c, append(path, oldIdx), out)
			if oldIdx != newIdx {
				*out = append(*out, Patch{
					Kind:     PatchMoveChild,
					Path:     clonePath(path),
					Index:    oldIdx,
					NewIndex: newIdx,
				})
			}
		} else {
			*out = append(*out, Patch{
				Kind:    PatchInsertChild,
				Path:    clonePath(path),
				Index:   newIdx,
				NewNode: c,
			})
		}
	}

	// Phase 2: remove old children that weren't consumed by anyone.
	// Walk back-to-front so earlier indices remain valid.
	for i := len(a.Children) - 1; i >= 0; i-- {
		if !consumed[i] {
			*out = append(*out, Patch{
				Kind:  PatchRemoveChild,
				Path:  clonePath(path),
				Index: i,
			})
		}
	}
}

func anyKeyed(nodes []*Node) bool {
	for _, c := range nodes {
		if c.Key != "" {
			return true
		}
	}
	return false
}

func clonePath(p []int) []int {
	out := make([]int, len(p))
	copy(out, p)
	return out
}
