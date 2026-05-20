// Package style defines the value types used by Gale to describe visual
// appearance: lengths, colors, edge insets, and the [Style] aggregate
// consumed by the layout engine and renderer.
//
// Types in this package are immutable by convention and safe to copy.
// They contain no pointers and allocate nothing, which keeps the per-frame
// layout pass allocation-free.
package style

import "math"

// Unit identifies how a [Length] value should be interpreted.
type Unit uint8

const (
	// UnitAuto sizes the element from its content. It is the zero value
	// so an unset [Length] field behaves as auto.
	UnitAuto Unit = iota
	// UnitPx treats the value as device-independent pixels.
	UnitPx
	// UnitPercent treats the value as a percentage of the containing
	// block's resolved size on the relevant axis.
	UnitPercent
)

// Length is a CSS-like dimension value. Construct with [Px], [Percent],
// or [Auto]. The zero value is auto.
type Length struct {
	Value float32
	Unit  Unit
}

// Px returns a [Length] expressed in device-independent pixels.
func Px(v float32) Length { return Length{Value: v, Unit: UnitPx} }

// Percent returns a [Length] expressed as a percentage of the containing
// block. The value is in percent units, so Percent(50) means 50%.
func Percent(v float32) Length { return Length{Value: v, Unit: UnitPercent} }

// Auto returns a [Length] that the layout engine sizes from content.
// It is equivalent to the zero value of [Length] but reads better at call sites.
func Auto() Length { return Length{Unit: UnitAuto} }

// Resolve converts the length to absolute pixels given the parent's size
// on the relevant axis. The second return value reports whether the
// length is definite; auto lengths return (0, false) so the caller can
// fall back to content-based sizing.
//
// A negative percent or pixel value is preserved as-is; the layout engine
// is responsible for clamping where appropriate.
func (l Length) Resolve(parent float32) (float32, bool) {
	switch l.Unit {
	case UnitPx:
		return l.Value, true
	case UnitPercent:
		return parent * l.Value / 100, true
	default:
		return 0, false
	}
}

// IsAuto reports whether the length will be computed from content.
func (l Length) IsAuto() bool { return l.Unit == UnitAuto }

// IsDefinite reports whether the length resolves to a fixed pixel value
// without needing to know the parent size. Percent lengths return false.
func (l Length) IsDefinite() bool { return l.Unit == UnitPx }

// IsFinite reports whether the length contains a usable numeric value.
// NaN and infinity are rejected; auto is treated as finite because its
// numeric component is unused.
func (l Length) IsFinite() bool {
	if l.Unit == UnitAuto {
		return true
	}
	v := float64(l.Value)
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}
