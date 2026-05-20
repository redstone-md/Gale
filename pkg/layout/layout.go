package layout

import (
	"math"

	"github.com/redstone-md/Gale/pkg/style"
)

// Engine runs flex layout passes. A single Engine value may be reused
// across frames; it carries no state between calls today but reserves
// the right to do so for future scratch-pool optimizations.
type Engine struct{}

// Layout positions root and all of its descendants given a container
// size. The container size is the area into which the root may grow:
// if root.Style.Width is auto the root takes container.Width, and the
// same for height. After Layout returns, root.Layout and every
// reachable child's Layout field hold absolute pixel coordinates.
//
// Layout is safe to call from any goroutine as long as the caller
// guarantees that no other goroutine is reading or writing the same
// node tree. The engine does no I/O and does not touch package globals.
func (e *Engine) Layout(root *Node, container Size) {
	w := resolveSelfMain(root.Style.Width, root.Style.MinWidth, root.Style.MaxWidth, container.Width)
	h := resolveSelfMain(root.Style.Height, root.Style.MinHeight, root.Style.MaxHeight, container.Height)
	root.Layout = Box{X: 0, Y: 0, Width: w, Height: h}
	e.layoutChildren(root)
}

func resolveSelfMain(dim, minDim, maxDim style.Length, avail float32) float32 {
	var v float32
	if r, ok := dim.Resolve(avail); ok {
		v = r
	} else {
		v = avail
	}
	if mn, ok := minDim.Resolve(avail); ok && v < mn {
		v = mn
	}
	if mx, ok := maxDim.Resolve(avail); ok && v > mx {
		v = mx
	}
	if v < 0 {
		v = 0
	}
	return v
}

// flexLine holds the per-line state produced by the wrap pass. The
// items slice indexes into the parent's children, mirroring the
// orientation used by [itemState].
type flexLine struct {
	items     []int
	crossSize float32
}

// layoutChildren is the heart of the flex algorithm. It assumes
// parent.Layout has already been written with its absolute box.
func (e *Engine) layoutChildren(parent *Node) {
	n := len(parent.Children)
	if n == 0 {
		return
	}

	dir := parent.Style.FlexDirection
	pad := parent.Style.Padding

	contentX := parent.Layout.X + pad.Left
	contentY := parent.Layout.Y + pad.Top
	contentW := parent.Layout.Width - pad.Horizontal()
	contentH := parent.Layout.Height - pad.Vertical()
	if contentW < 0 {
		contentW = 0
	}
	if contentH < 0 {
		contentH = 0
	}

	mainAxis := contentW
	crossAxis := contentH
	if !dir.IsRow() {
		mainAxis, crossAxis = contentH, contentW
	}

	items := make([]itemState, n)
	flow := make([]int, 0, n)
	abs := make([]int, 0)
	for i, ch := range parent.Children {
		if ch.Style.Position == style.PositionAbsolute {
			abs = append(abs, i)
		} else {
			flow = append(flow, i)
		}
	}

	// Main/cross gaps. CSS distinguishes RowGap (vertical gap) from
	// ColumnGap (horizontal gap). The mapping to main/cross depends on
	// flex direction.
	var mainGap, crossGap float32
	if dir.IsRow() {
		mainGap = parent.Style.EffectiveColumnGap()
		crossGap = parent.Style.EffectiveRowGap()
	} else {
		mainGap = parent.Style.EffectiveRowGap()
		crossGap = parent.Style.EffectiveColumnGap()
	}
	if mainGap < 0 {
		mainGap = 0
	}
	if crossGap < 0 {
		crossGap = 0
	}

	for _, i := range flow {
		ch := parent.Children[i]
		items[i].marginMain = mainAxisMargin(ch.Style.Margin, dir)
		items[i].marginCross = crossAxisMargin(ch.Style.Margin, dir)
	}

	// Phase 1: compute base sizes and hypothetical main sizes for every
	// flow item independent of wrapping. These are inputs to the line
	// splitter and to the per-line flex resolver.
	for _, i := range flow {
		ch := parent.Children[i]
		items[i].base = baseSize(ch, dir, mainAxis, crossAxis)
		items[i].hypothetical = clampMain(ch.Style, dir, items[i].base, mainAxis)
		items[i].target = items[i].hypothetical
	}

	// Phase 2: distribute items into lines according to FlexWrap.
	lines := splitLines(parent.Style.FlexWrap, items, flow, mainAxis, mainGap)

	// Phase 3: per-line resolution. For each line: run grow/shrink,
	// compute each item's cross size, then determine the line cross size.
	for li := range lines {
		resolveFlexLine(parent, items, lines[li].items, dir, mainAxis, mainGap)

		var lineCross float32
		for _, i := range lines[li].items {
			ch := parent.Children[i]
			items[i].cross = crossSize(ch, dir, crossAxis, parent.Style.AlignItems, items[i].marginCross)
			outer := items[i].cross + items[i].marginCross
			if outer > lineCross {
				lineCross = outer
			}
		}
		lines[li].crossSize = lineCross
	}

	// Phase 4: distribute the cross-axis space among lines per
	// AlignContent. For a single-line container this is a no-op and the
	// line spans the full cross axis (semantics expected by callers that
	// never opt into wrapping).
	if len(lines) == 1 && parent.Style.FlexWrap == style.NoWrap {
		lines[0].crossSize = crossAxis
	}
	crossOffsets, crossSizes := distributeCross(lines, parent.Style.AlignContent, crossAxis, crossGap)

	// Phase 5: place items line by line. WrapReverse reverses the cross
	// stacking order.
	wrapReverse := parent.Style.FlexWrap == style.WrapReverse
	for li := range lines {
		visualLi := li
		if wrapReverse {
			visualLi = len(lines) - 1 - li
		}
		e.placeLine(parent, items, lines[li].items,
			dir, mainAxis, mainGap, crossSizes[visualLi], crossOffsets[visualLi],
			contentX, contentY, contentW, contentH)
	}

	// Phase 6: absolute children.
	for _, i := range abs {
		ch := parent.Children[i]
		w, h := absoluteSize(ch, contentW, contentH)
		x := contentX
		y := contentY
		if lv, ok := ch.Style.Left.Resolve(contentW); ok {
			x = contentX + lv
		} else if rv, ok := ch.Style.Right.Resolve(contentW); ok {
			x = contentX + contentW - rv - w
		}
		if tv, ok := ch.Style.Top.Resolve(contentH); ok {
			y = contentY + tv
		} else if bv, ok := ch.Style.Bottom.Resolve(contentH); ok {
			y = contentY + contentH - bv - h
		}
		ch.Layout = Box{X: x, Y: y, Width: w, Height: h}
		e.layoutChildren(ch)
	}
}

// splitLines partitions flow items into wrap lines. NoWrap returns a
// single line containing every flow item. Wrap and WrapReverse split
// greedily: an item joins the current line if its margin-box plus the
// preceding gap still fits inside mainAxis, otherwise it starts a new
// line. A single item larger than mainAxis occupies its own line.
func splitLines(wrap style.FlexWrap, items []itemState, flow []int, mainAxis, mainGap float32) []flexLine {
	if wrap == style.NoWrap || len(flow) == 0 {
		return []flexLine{{items: flow}}
	}

	var lines []flexLine
	var current []int
	var currentMain float32
	for _, i := range flow {
		itemMain := items[i].hypothetical + items[i].marginMain
		prospective := itemMain
		if len(current) > 0 {
			prospective += currentMain + mainGap
		}
		if len(current) > 0 && prospective > mainAxis {
			lines = append(lines, flexLine{items: current})
			current = []int{i}
			currentMain = itemMain
		} else {
			current = append(current, i)
			currentMain = prospective
		}
	}
	if len(current) > 0 {
		lines = append(lines, flexLine{items: current})
	}
	return lines
}

// resolveFlexLine runs the iterative grow/shrink resolution for a
// single line, writing items[].target. Available main is recomputed
// from the line's own item set so each line is independent.
func resolveFlexLine(parent *Node, items []itemState, line []int, dir style.FlexDirection, mainAxis, mainGap float32) {
	n := len(line)
	if n == 0 {
		return
	}
	totalGap := float32(0)
	if n > 1 {
		totalGap = mainGap * float32(n-1)
	}
	availableMain := mainAxis - totalGap
	for _, i := range line {
		availableMain -= items[i].marginMain
	}
	if availableMain < 0 {
		availableMain = 0
	}

	sumHypothetical := float32(0)
	for _, i := range line {
		sumHypothetical += items[i].hypothetical
	}
	flexSign := availableMain - sumHypothetical

	frozen := make(map[int]bool, n)
	for _, i := range line {
		ch := parent.Children[i]
		var factor float32
		if flexSign > 0 {
			factor = ch.Style.FlexGrow
		} else if flexSign < 0 {
			factor = ch.Style.EffectiveFlexShrink()
		}
		if factor == 0 {
			items[i].target = items[i].hypothetical
			frozen[i] = true
		}
	}

	for iter := 0; iter <= n; iter++ {
		anyUnfrozen := false
		for _, i := range line {
			if !frozen[i] {
				anyUnfrozen = true
				break
			}
		}
		if !anyUnfrozen {
			break
		}

		remaining := availableMain
		for _, i := range line {
			if frozen[i] {
				remaining -= items[i].target
			} else {
				remaining -= items[i].base
			}
		}

		sumFactor := float32(0)
		for _, i := range line {
			if frozen[i] {
				continue
			}
			ch := parent.Children[i]
			if flexSign > 0 {
				sumFactor += ch.Style.FlexGrow
			} else {
				sumFactor += ch.Style.EffectiveFlexShrink() * items[i].base
			}
		}
		if sumFactor <= 0 {
			for _, i := range line {
				if !frozen[i] {
					items[i].target = clampMain(parent.Children[i].Style, dir, items[i].base, mainAxis)
					frozen[i] = true
				}
			}
			break
		}

		anyClamped := false
		for _, i := range line {
			if frozen[i] {
				continue
			}
			ch := parent.Children[i]
			var share float32
			if flexSign > 0 {
				share = remaining * ch.Style.FlexGrow / sumFactor
			} else {
				share = remaining * ch.Style.EffectiveFlexShrink() * items[i].base / sumFactor
			}
			desired := items[i].base + share
			if desired < 0 {
				desired = 0
			}
			clamped := clampMain(ch.Style, dir, desired, mainAxis)
			items[i].target = clamped
			if clamped != desired {
				frozen[i] = true
				anyClamped = true
			}
		}

		if !anyClamped {
			for _, i := range line {
				frozen[i] = true
			}
			break
		}
	}
}

// distributeCross returns the cross-axis offset and size of each line
// according to AlignContent. Sizes default to the natural line cross
// (max of items) and are stretched when AlignContentStretch is in
// effect and crossAxis exceeds the sum of natural sizes.
func distributeCross(lines []flexLine, alignContent style.AlignContent, crossAxis, crossGap float32) (offsets, sizes []float32) {
	n := len(lines)
	offsets = make([]float32, n)
	sizes = make([]float32, n)
	if n == 0 {
		return
	}

	natural := float32(0)
	for i := range lines {
		sizes[i] = lines[i].crossSize
		natural += sizes[i]
	}
	totalGap := float32(0)
	if n > 1 {
		totalGap = crossGap * float32(n-1)
	}
	free := crossAxis - natural - totalGap

	switch alignContent {
	case style.AlignContentStretch:
		if free > 0 {
			extra := free / float32(n)
			for i := range sizes {
				sizes[i] += extra
			}
			free = 0
		}
		cursor := float32(0)
		for i := range lines {
			offsets[i] = cursor
			cursor += sizes[i] + crossGap
		}
	case style.AlignContentStart:
		cursor := float32(0)
		for i := range lines {
			offsets[i] = cursor
			cursor += sizes[i] + crossGap
		}
	case style.AlignContentEnd:
		cursor := free
		if cursor < 0 {
			cursor = 0
		}
		for i := range lines {
			offsets[i] = cursor
			cursor += sizes[i] + crossGap
		}
	case style.AlignContentCenter:
		cursor := free / 2
		if cursor < 0 {
			cursor = 0
		}
		for i := range lines {
			offsets[i] = cursor
			cursor += sizes[i] + crossGap
		}
	case style.AlignContentSpaceBetween:
		spacing := crossGap
		if n > 1 && free > 0 {
			spacing = crossGap + free/float32(n-1)
		}
		cursor := float32(0)
		for i := range lines {
			offsets[i] = cursor
			cursor += sizes[i] + spacing
		}
	case style.AlignContentSpaceAround:
		var pad, spacing float32
		if free > 0 {
			extra := free / float32(n)
			pad = extra / 2
			spacing = crossGap + extra
		} else {
			spacing = crossGap
		}
		cursor := pad
		for i := range lines {
			offsets[i] = cursor
			cursor += sizes[i] + spacing
		}
	case style.AlignContentSpaceEvenly:
		var pad, spacing float32
		if free > 0 {
			extra := free / float32(n+1)
			pad = extra
			spacing = crossGap + extra
		} else {
			spacing = crossGap
		}
		cursor := pad
		for i := range lines {
			offsets[i] = cursor
			cursor += sizes[i] + spacing
		}
	}
	return offsets, sizes
}

// placeLine assigns positions and dimensions to the items of a single
// line. It runs the main-axis justify-content distribution, then for
// each item computes its cross offset inside the line's cross slot
// using align-items / align-self, and finally writes ch.Layout and
// recurses to lay out the child's own children.
func (e *Engine) placeLine(parent *Node, items []itemState, line []int,
	dir style.FlexDirection, mainAxis, mainGap, lineCross, lineCrossOffset float32,
	contentX, contentY, contentW, contentH float32) {

	n := len(line)
	if n == 0 {
		return
	}

	finalSum := float32(0)
	for _, i := range line {
		finalSum += items[i].target + items[i].marginMain
	}
	if n > 1 {
		finalSum += mainGap * float32(n-1)
	}
	freeFinal := mainAxis - finalSum
	if freeFinal < 0 {
		freeFinal = 0
	}

	var mainStart, mainSpacing float32
	switch parent.Style.JustifyContent {
	case style.JustifyStart:
		mainStart, mainSpacing = 0, mainGap
	case style.JustifyEnd:
		mainStart, mainSpacing = freeFinal, mainGap
	case style.JustifyCenter:
		mainStart, mainSpacing = freeFinal/2, mainGap
	case style.JustifySpaceBetween:
		mainStart = 0
		if n > 1 {
			mainSpacing = mainGap + freeFinal/float32(n-1)
		}
	case style.JustifySpaceAround:
		extra := freeFinal / float32(n)
		mainSpacing = mainGap + extra
		mainStart = extra / 2
	case style.JustifySpaceEvenly:
		extra := freeFinal / float32(n+1)
		mainSpacing = mainGap + extra
		mainStart = extra
	}

	reverse := dir.IsReverse()
	cursor := mainStart
	for _, i := range line {
		ch := parent.Children[i]
		mar := ch.Style.Margin

		align := parent.Style.AlignItems
		if ch.Style.AlignSelf != style.AlignStretch {
			align = ch.Style.AlignSelf
		}

		// For a stretched line with auto cross size on the item the item
		// should fill the line's cross slot. Detect that case and update
		// items[i].cross in place so the placement uses the larger size.
		if align == style.AlignStretch && itemCrossIsAuto(ch, dir) {
			candidate := lineCross - items[i].marginCross
			if candidate < 0 {
				candidate = 0
			}
			items[i].cross = clampCross(ch.Style, dir, candidate, lineCross)
		}

		var crossOffset float32
		switch align {
		case style.AlignStart, style.AlignStretch:
			crossOffset = 0
		case style.AlignEnd:
			crossOffset = lineCross - items[i].cross - items[i].marginCross
		case style.AlignCenter:
			crossOffset = (lineCross - items[i].cross - items[i].marginCross) / 2
		case style.AlignBaseline:
			crossOffset = 0
		}

		var x, y, w, h float32
		if dir.IsRow() {
			if reverse {
				x = contentX + contentW - cursor - items[i].target - mar.Right
			} else {
				x = contentX + cursor + mar.Left
			}
			y = contentY + lineCrossOffset + crossOffset + mar.Top
			w = items[i].target
			h = items[i].cross
		} else {
			if reverse {
				y = contentY + contentH - cursor - items[i].target - mar.Bottom
			} else {
				y = contentY + cursor + mar.Top
			}
			x = contentX + lineCrossOffset + crossOffset + mar.Left
			w = items[i].cross
			h = items[i].target
		}
		ch.Layout = Box{X: x, Y: y, Width: w, Height: h}

		e.layoutChildren(ch)

		cursor += items[i].target + items[i].marginMain + mainSpacing
	}
}

// itemCrossIsAuto reports whether the item leaves the cross-axis
// dimension to be filled by the layout engine.
func itemCrossIsAuto(ch *Node, dir style.FlexDirection) bool {
	if dir.IsRow() {
		return ch.Style.Height.IsAuto()
	}
	return ch.Style.Width.IsAuto()
}

// baseSize computes the flex base size for a child along the parent's
// main axis. It consults FlexBasis first, then the explicit main-axis
// dimension (Width or Height), then Measure, defaulting to zero. The
// returned value is unclamped; callers apply min/max.
func baseSize(ch *Node, dir style.FlexDirection, parentMain, parentCross float32) float32 {
	if !ch.Style.FlexBasis.IsAuto() {
		if v, ok := ch.Style.FlexBasis.Resolve(parentMain); ok {
			return clampNonNegative(v)
		}
	}
	dim := ch.Style.Width
	if !dir.IsRow() {
		dim = ch.Style.Height
	}
	if v, ok := dim.Resolve(parentMain); ok {
		return clampNonNegative(v)
	}
	if ch.Measure != nil {
		c := constraintsForMeasure(dir, parentMain, parentCross)
		s := ch.Measure(c)
		if dir.IsRow() {
			return clampNonNegative(s.Width)
		}
		return clampNonNegative(s.Height)
	}
	if ch.Style.FlexGrow > 0 {
		return 0
	}
	s := intrinsicSize(ch, parentCrossForWidth(dir, parentMain, parentCross), parentCrossForHeight(dir, parentMain, parentCross))
	if dir.IsRow() {
		return clampNonNegative(s.Width)
	}
	return clampNonNegative(s.Height)
}

// crossSize determines the cross-axis size for a child. An explicit
// cross dimension wins; otherwise stretch fills the parent's cross
// extent and other alignments fall back to the measured intrinsic.
func crossSize(ch *Node, dir style.FlexDirection, parentCross float32, parentAlign style.AlignItems, marginCross float32) float32 {
	dim := ch.Style.Height
	if !dir.IsRow() {
		dim = ch.Style.Width
	}
	if v, ok := dim.Resolve(parentCross); ok {
		return clampCross(ch.Style, dir, v, parentCross)
	}
	align := parentAlign
	if ch.Style.AlignSelf != style.AlignStretch {
		align = ch.Style.AlignSelf
	}
	if align == style.AlignStretch {
		s := parentCross - marginCross
		if s < 0 {
			s = 0
		}
		return clampCross(ch.Style, dir, s, parentCross)
	}
	if ch.Measure != nil {
		c := constraintsForMeasure(dir, float32(math.Inf(1)), parentCross)
		s := ch.Measure(c)
		if dir.IsRow() {
			return clampCross(ch.Style, dir, s.Height, parentCross)
		}
		return clampCross(ch.Style, dir, s.Width, parentCross)
	}
	s := intrinsicSize(ch, parentCrossForWidth(dir, float32(math.Inf(1)), parentCross), parentCrossForHeight(dir, float32(math.Inf(1)), parentCross))
	if dir.IsRow() {
		return clampCross(ch.Style, dir, s.Height, parentCross)
	}
	return clampCross(ch.Style, dir, s.Width, parentCross)
}

func absoluteSize(ch *Node, availW, availH float32) (w, h float32) {
	if v, ok := ch.Style.Width.Resolve(availW); ok {
		w = v
	} else if ch.Measure != nil {
		s := ch.Measure(Constraints{MaxWidth: availW, MaxHeight: availH})
		w = s.Width
	}
	if v, ok := ch.Style.Height.Resolve(availH); ok {
		h = v
	} else if ch.Measure != nil {
		s := ch.Measure(Constraints{MaxWidth: availW, MaxHeight: availH})
		h = s.Height
	}
	if w < 0 {
		w = 0
	}
	if h < 0 {
		h = 0
	}
	return w, h
}

func clampMain(s style.Style, dir style.FlexDirection, v, parentMain float32) float32 {
	minL := s.MinWidth
	maxL := s.MaxWidth
	if !dir.IsRow() {
		minL = s.MinHeight
		maxL = s.MaxHeight
	}
	if mn, ok := minL.Resolve(parentMain); ok && v < mn {
		v = mn
	}
	if mx, ok := maxL.Resolve(parentMain); ok && v > mx {
		v = mx
	}
	if v < 0 {
		v = 0
	}
	return v
}

func clampCross(s style.Style, dir style.FlexDirection, v, parentCross float32) float32 {
	minL := s.MinHeight
	maxL := s.MaxHeight
	if !dir.IsRow() {
		minL = s.MinWidth
		maxL = s.MaxWidth
	}
	if mn, ok := minL.Resolve(parentCross); ok && v < mn {
		v = mn
	}
	if mx, ok := maxL.Resolve(parentCross); ok && v > mx {
		v = mx
	}
	if v < 0 {
		v = 0
	}
	return v
}

func mainAxisMargin(m style.EdgeInsets, dir style.FlexDirection) float32 {
	if dir.IsRow() {
		return m.Left + m.Right
	}
	return m.Top + m.Bottom
}

func crossAxisMargin(m style.EdgeInsets, dir style.FlexDirection) float32 {
	if dir.IsRow() {
		return m.Top + m.Bottom
	}
	return m.Left + m.Right
}

func constraintsForMeasure(dir style.FlexDirection, mainMax, crossMax float32) Constraints {
	if dir.IsRow() {
		return Constraints{MaxWidth: mainMax, MaxHeight: crossMax}
	}
	return Constraints{MaxWidth: crossMax, MaxHeight: mainMax}
}

func clampNonNegative(v float32) float32 {
	if v < 0 {
		return 0
	}
	return v
}
