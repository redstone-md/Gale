package style

import (
	"errors"
	"testing"
)

func TestRGBOpaque(t *testing.T) {
	c := RGB(10, 20, 30)
	want := Color{R: 10, G: 20, B: 30, A: 255}
	if c != want {
		t.Errorf("RGB = %+v, want %+v", c, want)
	}
}

func TestRGBA(t *testing.T) {
	c := RGBA(1, 2, 3, 4)
	want := Color{R: 1, G: 2, B: 3, A: 4}
	if c != want {
		t.Errorf("RGBA = %+v, want %+v", c, want)
	}
}

func TestParseHex(t *testing.T) {
	cases := []struct {
		in   string
		want Color
	}{
		{"#000", Color{0, 0, 0, 255}},
		{"#fff", Color{255, 255, 255, 255}},
		{"#FFF", Color{255, 255, 255, 255}},
		{"#abc", Color{0xaa, 0xbb, 0xcc, 255}},
		{"#abcd", Color{0xaa, 0xbb, 0xcc, 0xdd}},
		{"#1a1a1a", Color{0x1a, 0x1a, 0x1a, 255}},
		{"#ff8800", Color{0xff, 0x88, 0x00, 255}},
		{"#FF880080", Color{0xff, 0x88, 0x00, 0x80}},
		{"#00000000", Color{0, 0, 0, 0}},
	}
	for _, tc := range cases {
		t.Run(tc.in, func(t *testing.T) {
			got, err := ParseHex(tc.in)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Errorf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestParseHexInvalid(t *testing.T) {
	bad := []string{
		"",
		"#",
		"#0",
		"#00",
		"#00000",
		"#0000000",
		"#000000000",
		"000000",         // missing leading hash
		"#gggggg",        // non-hex digits
		"#zzz",           // non-hex digits short form
		"#12 456",        // space inside
		"##ffffff",       // double hash
	}
	for _, s := range bad {
		t.Run(s, func(t *testing.T) {
			if _, err := ParseHex(s); !errors.Is(err, ErrInvalidHex) {
				t.Errorf("ParseHex(%q) expected ErrInvalidHex, got %v", s, err)
			}
		})
	}
}

func TestHexPanicsOnInvalid(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("expected panic on invalid hex")
		}
	}()
	Hex("#zz")
}

func TestHexOkOnValid(t *testing.T) {
	// Should not panic.
	c := Hex("#112233")
	if c != (Color{0x11, 0x22, 0x33, 255}) {
		t.Errorf("got %+v", c)
	}
}

func TestColorRGBAFloat(t *testing.T) {
	c := Color{255, 128, 0, 255}
	r, g, b, a := c.RGBAFloat()
	if r != 1 {
		t.Errorf("r = %v, want 1", r)
	}
	if g < 0.5 || g > 0.502 {
		t.Errorf("g = %v, want ~0.5", g)
	}
	if b != 0 {
		t.Errorf("b = %v, want 0", b)
	}
	if a != 1 {
		t.Errorf("a = %v, want 1", a)
	}
}

func TestColorIsTransparent(t *testing.T) {
	if !Transparent.IsTransparent() {
		t.Error("Transparent should be transparent")
	}
	if RGB(0, 0, 0).IsTransparent() {
		t.Error("opaque black should not be transparent")
	}
}

func TestColorWithAlpha(t *testing.T) {
	c := RGB(10, 20, 30).WithAlpha(128)
	if c.A != 128 || c.R != 10 || c.G != 20 || c.B != 30 {
		t.Errorf("WithAlpha returned %+v", c)
	}
}

func BenchmarkParseHexLong(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_, _ = ParseHex("#1a2b3c4d")
	}
}

func BenchmarkParseHexShort(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_, _ = ParseHex("#abc")
	}
}
