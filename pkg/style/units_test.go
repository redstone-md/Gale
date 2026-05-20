package style

import (
	"math"
	"testing"
)

func TestPx(t *testing.T) {
	l := Px(42.5)
	if l.Unit != UnitPx {
		t.Errorf("Unit = %v, want UnitPx", l.Unit)
	}
	if l.Value != 42.5 {
		t.Errorf("Value = %v, want 42.5", l.Value)
	}
}

func TestPercent(t *testing.T) {
	l := Percent(75)
	if l.Unit != UnitPercent {
		t.Errorf("Unit = %v, want UnitPercent", l.Unit)
	}
	if l.Value != 75 {
		t.Errorf("Value = %v, want 75", l.Value)
	}
}

func TestAuto(t *testing.T) {
	if !Auto().IsAuto() {
		t.Error("Auto() should be auto")
	}
	var zero Length
	if !zero.IsAuto() {
		t.Error("zero Length should be auto (zero value semantics)")
	}
}

func TestLengthResolve(t *testing.T) {
	cases := []struct {
		name   string
		l      Length
		parent float32
		want   float32
		ok     bool
	}{
		{"px ignores parent", Px(100), 500, 100, true},
		{"px zero", Px(0), 500, 0, true},
		{"px negative passes through", Px(-10), 500, -10, true},
		{"percent half", Percent(50), 200, 100, true},
		{"percent over 100", Percent(150), 100, 150, true},
		{"percent of zero parent", Percent(50), 0, 0, true},
		{"auto returns not-definite", Auto(), 500, 0, false},
		{"zero value is auto", Length{}, 500, 0, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := tc.l.Resolve(tc.parent)
			if ok != tc.ok {
				t.Fatalf("ok = %v, want %v", ok, tc.ok)
			}
			if got != tc.want {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestLengthIsDefinite(t *testing.T) {
	if !Px(10).IsDefinite() {
		t.Error("Px should be definite")
	}
	if Percent(10).IsDefinite() {
		t.Error("Percent is not definite without parent")
	}
	if Auto().IsDefinite() {
		t.Error("Auto is not definite")
	}
}

func TestLengthIsFinite(t *testing.T) {
	if !Px(0).IsFinite() {
		t.Error("Px(0) should be finite")
	}
	if Px(float32(math.NaN())).IsFinite() {
		t.Error("Px(NaN) should not be finite")
	}
	if Px(float32(math.Inf(1))).IsFinite() {
		t.Error("Px(+Inf) should not be finite")
	}
	if Px(float32(math.Inf(-1))).IsFinite() {
		t.Error("Px(-Inf) should not be finite")
	}
	if !Auto().IsFinite() {
		t.Error("Auto should be considered finite")
	}
}

func TestLengthZeroValueIsAuto(t *testing.T) {
	// Documented invariant: an unset Length field behaves identically to Auto().
	var unset Length
	auto := Auto()
	if unset != auto {
		t.Errorf("unset Length %+v != Auto() %+v", unset, auto)
	}
}

func BenchmarkLengthResolvePx(b *testing.B) {
	l := Px(100)
	var sink float32
	for i := 0; i < b.N; i++ {
		v, _ := l.Resolve(500)
		sink = v
	}
	_ = sink
}

func BenchmarkLengthResolvePercent(b *testing.B) {
	l := Percent(50)
	var sink float32
	for i := 0; i < b.N; i++ {
		v, _ := l.Resolve(500)
		sink = v
	}
	_ = sink
}
