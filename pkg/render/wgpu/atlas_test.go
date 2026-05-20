package wgpu

import "testing"

func TestGlyphKeyEquality(t *testing.T) {
	k1 := glyphKey{family: "Inter", size: 14 * 64, weight: 400, r: 'A'}
	k2 := glyphKey{family: "Inter", size: 14 * 64, weight: 400, r: 'A'}
	if k1 != k2 {
		t.Errorf("expected keys to be equal")
	}
}
