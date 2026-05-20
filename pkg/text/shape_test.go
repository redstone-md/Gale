package text

import (
	"strings"
	"testing"
)

func TestDefaultFontLoads(t *testing.T) {
	f := DefaultFont()
	if f == nil {
		t.Fatal("DefaultFont returned nil")
	}
	if f.Family() != "Go" {
		t.Errorf("family = %q, want Go", f.Family())
	}
}

func TestFaceCached(t *testing.T) {
	f := DefaultFont()
	a := f.Face(14, 400)
	b := f.Face(14, 400)
	if a != b {
		t.Errorf("face cache miss for identical key")
	}
	c := f.Face(16, 400)
	if c == a {
		t.Errorf("different size returned same face")
	}
}

func TestMeasureEmptyString(t *testing.T) {
	f := DefaultFont()
	m := f.Measure(ShapeRequest{Text: "", Size: 14})
	if m.Width != 0 {
		t.Errorf("empty text width = %v, want 0", m.Width)
	}
	if m.Height <= 0 {
		t.Errorf("empty text height should be one line: %v", m.Height)
	}
	if m.Lines != 1 {
		t.Errorf("empty text lines = %d, want 1", m.Lines)
	}
}

func TestMeasureSingleLine(t *testing.T) {
	f := DefaultFont()
	m := f.Measure(ShapeRequest{Text: "Hello", Size: 16, MaxWidth: 1000})
	if m.Width <= 0 {
		t.Errorf("width = %v", m.Width)
	}
	if m.Lines != 1 {
		t.Errorf("lines = %d, want 1", m.Lines)
	}
}

func TestMeasureWrapsAtWordBoundary(t *testing.T) {
	f := DefaultFont()
	wide := f.Measure(ShapeRequest{Text: "Hello world from Gale", Size: 14, MaxWidth: 1000})
	narrow := f.Measure(ShapeRequest{Text: "Hello world from Gale", Size: 14, MaxWidth: 60})
	if narrow.Lines <= wide.Lines {
		t.Errorf("expected more lines when narrow: wide=%d narrow=%d", wide.Lines, narrow.Lines)
	}
	if narrow.Height < wide.Height {
		t.Errorf("narrow height should be >= wide height: %v vs %v", narrow.Height, wide.Height)
	}
}

func TestShapeRespectsExplicitNewlines(t *testing.T) {
	f := DefaultFont()
	lines := f.Shape(ShapeRequest{Text: "alpha\nbeta\ngamma", Size: 14, MaxWidth: 1000})
	if len(lines) != 3 {
		t.Fatalf("expected 3 lines, got %d", len(lines))
	}
	for i, want := range []string{"alpha", "beta", "gamma"} {
		if lines[i].Text != want {
			t.Errorf("line %d = %q, want %q", i, lines[i].Text, want)
		}
	}
}

func TestShapeBreaksOnLastWhitespace(t *testing.T) {
	f := DefaultFont()
	lines := f.Shape(ShapeRequest{Text: "alpha beta gamma", Size: 14, MaxWidth: 60})
	if len(lines) < 2 {
		t.Fatalf("expected wrap to multiple lines, got %d", len(lines))
	}
	// Verify no line contains the entire input.
	for _, ln := range lines {
		if ln.Text == "alpha beta gamma" {
			t.Errorf("line not wrapped: %q", ln.Text)
		}
	}
}

func TestShapeKeepsLongWordOnOwnLine(t *testing.T) {
	f := DefaultFont()
	longWord := strings.Repeat("a", 50)
	lines := f.Shape(ShapeRequest{Text: longWord, Size: 14, MaxWidth: 50})
	if len(lines) != 1 {
		t.Errorf("long unbreakable word should stay on one line: %d", len(lines))
	}
	if lines[0].Text != longWord {
		t.Errorf("text mutated: %q", lines[0].Text)
	}
}

func TestMeasureScalesWithSize(t *testing.T) {
	f := DefaultFont()
	small := f.Measure(ShapeRequest{Text: "ABC", Size: 10, MaxWidth: 1000})
	large := f.Measure(ShapeRequest{Text: "ABC", Size: 20, MaxWidth: 1000})
	if large.Width <= small.Width {
		t.Errorf("larger size should produce larger width: %v vs %v", small.Width, large.Width)
	}
	if large.Height <= small.Height {
		t.Errorf("larger size should produce larger height: %v vs %v", small.Height, large.Height)
	}
}

func TestMeasureLineHeightOverride(t *testing.T) {
	f := DefaultFont()
	def := f.Measure(ShapeRequest{Text: "x", Size: 14})
	big := f.Measure(ShapeRequest{Text: "x", Size: 14, LineHeight: 40})
	if big.Height <= def.Height {
		t.Errorf("explicit line height should override default: def=%v big=%v", def.Height, big.Height)
	}
}

func TestNewRejectsGarbage(t *testing.T) {
	_, err := New([]byte{0xde, 0xad, 0xbe, 0xef}, nil)
	if err == nil {
		t.Errorf("expected error for invalid TTF")
	}
}

func BenchmarkMeasureShort(b *testing.B) {
	f := DefaultFont()
	req := ShapeRequest{Text: "Hello", Size: 14, MaxWidth: 1000}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = f.Measure(req)
	}
}

func BenchmarkMeasureWrap(b *testing.B) {
	f := DefaultFont()
	req := ShapeRequest{
		Text:     "The quick brown fox jumps over the lazy dog",
		Size:     14,
		MaxWidth: 80,
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = f.Measure(req)
	}
}
