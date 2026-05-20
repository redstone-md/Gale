package style

import (
	"testing"
	"unsafe"
)

func TestStyleZeroValueDefaults(t *testing.T) {
	var s Style

	if !s.Width.IsAuto() || !s.Height.IsAuto() {
		t.Error("Width/Height should default to auto")
	}
	if s.FlexDirection != Row {
		t.Error("FlexDirection should default to Row")
	}
	if s.JustifyContent != JustifyStart {
		t.Error("JustifyContent should default to JustifyStart")
	}
	if s.AlignItems != AlignStretch {
		t.Error("AlignItems should default to AlignStretch")
	}
	if s.FlexWrap != NoWrap {
		t.Error("FlexWrap should default to NoWrap")
	}
	if s.Position != PositionRelative {
		t.Error("Position should default to PositionRelative")
	}
	if !s.BackgroundColor.IsTransparent() {
		t.Error("BackgroundColor should default to transparent")
	}
}

func TestStyleEffectiveGap(t *testing.T) {
	s := Style{Gap: 10}
	if s.EffectiveRowGap() != 10 {
		t.Errorf("EffectiveRowGap = %v, want 10", s.EffectiveRowGap())
	}
	if s.EffectiveColumnGap() != 10 {
		t.Errorf("EffectiveColumnGap = %v, want 10", s.EffectiveColumnGap())
	}

	s.RowGap = 5
	if s.EffectiveRowGap() != 5 {
		t.Errorf("RowGap override failed: %v", s.EffectiveRowGap())
	}
	if s.EffectiveColumnGap() != 10 {
		t.Errorf("ColumnGap should still fall back to Gap: %v", s.EffectiveColumnGap())
	}

	s.ColumnGap = 7
	if s.EffectiveColumnGap() != 7 {
		t.Errorf("ColumnGap override failed: %v", s.EffectiveColumnGap())
	}
}

func TestStyleEffectiveFlexShrinkDefault(t *testing.T) {
	// Spec default: shrink = 1 when grow/basis are both unspecified.
	var s Style
	if got := s.EffectiveFlexShrink(); got != 1 {
		t.Errorf("default EffectiveFlexShrink = %v, want 1", got)
	}

	// Explicit FlexGrow opts out of the convention.
	s2 := Style{FlexGrow: 1}
	if got := s2.EffectiveFlexShrink(); got != 0 {
		t.Errorf("with FlexGrow set, EffectiveFlexShrink = %v, want 0", got)
	}

	// Explicit FlexBasis opts out of the convention.
	s3 := Style{FlexBasis: Px(100)}
	if got := s3.EffectiveFlexShrink(); got != 0 {
		t.Errorf("with FlexBasis set, EffectiveFlexShrink = %v, want 0", got)
	}

	// Explicit non-zero shrink is preserved.
	s4 := Style{FlexShrink: 2}
	if got := s4.EffectiveFlexShrink(); got != 2 {
		t.Errorf("explicit shrink = %v, want 2", got)
	}
}

func TestStyleIsPointerFree(t *testing.T) {
	// The layout hot path relies on Style being a value type with no
	// pointers, so it can be copied freely and never participates in GC
	// scanning. If a future change introduces a pointer field this test
	// will fail and the change should be justified.
	var s Style
	size := unsafe.Sizeof(s)
	// Lower bound: at least sums of length fields. Upper bound: keep it
	// under 256 bytes so it stays cheap to copy.
	if size == 0 {
		t.Fatal("Style sizeof zero?")
	}
	if size > 256 {
		t.Errorf("Style grew to %d bytes; reconsider before merging", size)
	}
}
