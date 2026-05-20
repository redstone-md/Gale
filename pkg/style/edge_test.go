package style

import "testing"

func TestAll(t *testing.T) {
	e := All(8)
	want := EdgeInsets{8, 8, 8, 8}
	if e != want {
		t.Errorf("got %+v, want %+v", e, want)
	}
}

func TestSymmetric(t *testing.T) {
	e := Symmetric(4, 12)
	want := EdgeInsets{Top: 4, Right: 12, Bottom: 4, Left: 12}
	if e != want {
		t.Errorf("got %+v, want %+v", e, want)
	}
}

func TestOnly(t *testing.T) {
	e := Only(1, 2, 3, 4)
	want := EdgeInsets{Top: 1, Right: 2, Bottom: 3, Left: 4}
	if e != want {
		t.Errorf("got %+v, want %+v", e, want)
	}
}

func TestEdgeInsetsHorizontalVertical(t *testing.T) {
	e := EdgeInsets{Top: 1, Right: 2, Bottom: 3, Left: 4}
	if e.Horizontal() != 6 {
		t.Errorf("Horizontal = %v, want 6", e.Horizontal())
	}
	if e.Vertical() != 4 {
		t.Errorf("Vertical = %v, want 4", e.Vertical())
	}
}

func TestEdgeInsetsIsZero(t *testing.T) {
	if !(EdgeInsets{}).IsZero() {
		t.Error("zero value should be zero")
	}
	if All(0).IsZero() != true {
		t.Error("All(0) should be zero")
	}
	if (EdgeInsets{Top: 0.0001}).IsZero() {
		t.Error("non-zero top should not be zero")
	}
}

func TestEdgeInsetsNegative(t *testing.T) {
	// Negative insets are allowed (used for visual overlap). Stored verbatim.
	e := All(-5)
	if e.Horizontal() != -10 {
		t.Errorf("Horizontal of negative inset = %v, want -10", e.Horizontal())
	}
}
