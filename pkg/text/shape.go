package text

import (
	"unicode"

	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
)

// Metrics describes the measured size of a text block.
type Metrics struct {
	Width   float32
	Height  float32
	Ascent  float32
	Descent float32
	Lines   int
}

// Line is one shaped logical line.
type Line struct {
	Text  string
	Width float32
}

// ShapeRequest is the input for shaping or measuring a paragraph.
type ShapeRequest struct {
	Text       string
	Size       float32
	Weight     int
	LineHeight float32
	MaxWidth   float32 // <= 0 means unconstrained
}

// Measure returns the bounding-box size of the request without
// producing per-line glyph data. It is the fast path used by the
// layout engine.
func (f *Font) Measure(req ShapeRequest) Metrics {
	lines := f.Shape(req)
	if len(lines) == 0 {
		// An empty string still has a line height; the box just has no width.
		face := f.Face(req.Size, req.Weight)
		fm := face.Metrics()
		return Metrics{
			Height:  effectiveLineHeight(req, fm),
			Ascent:  Px(fm.Ascent),
			Descent: Px(fm.Descent),
			Lines:   1,
		}
	}
	face := f.Face(req.Size, req.Weight)
	fm := face.Metrics()
	lh := effectiveLineHeight(req, fm)

	maxW := float32(0)
	for _, ln := range lines {
		if ln.Width > maxW {
			maxW = ln.Width
		}
	}
	return Metrics{
		Width:   maxW,
		Height:  lh * float32(len(lines)),
		Ascent:  Px(fm.Ascent),
		Descent: Px(fm.Descent),
		Lines:   len(lines),
	}
}

// Shape breaks the request into lines. Word wrapping is greedy: lines
// fill up to MaxWidth and break at the last whitespace before the
// overflow; words that exceed MaxWidth on their own are kept on a
// single line that overflows the box, matching the CSS "overflow-wrap:
// normal" behaviour.
//
// Explicit '\n' characters always introduce a new line.
func (f *Font) Shape(req ShapeRequest) []Line {
	if req.Text == "" {
		return nil
	}
	face := f.Face(req.Size, req.Weight)
	maxW := fixed.I(int(req.MaxWidth))
	if req.MaxWidth <= 0 {
		// Use a very large bound so the wrap branch never fires.
		maxW = fixed.I(1 << 23)
	}

	var lines []Line
	for _, paragraph := range splitNewlines(req.Text) {
		lines = append(lines, wrapParagraph(face, paragraph, maxW)...)
	}
	return lines
}

func splitNewlines(s string) []string {
	if s == "" {
		return []string{""}
	}
	var out []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			out = append(out, s[start:i])
			start = i + 1
		}
	}
	out = append(out, s[start:])
	return out
}

// wrapParagraph wraps a paragraph (no newline characters) into lines
// not exceeding maxW. The algorithm scans runes once, tracking the
// last whitespace position as a potential break point.
func wrapParagraph(face font.Face, paragraph string, maxW fixed.Int26_6) []Line {
	if paragraph == "" {
		return []Line{{}}
	}
	var lines []Line
	var lineStart int
	var lineWidth fixed.Int26_6
	var lastBreak int = -1
	var lineWidthAtBreak fixed.Int26_6

	runes := []rune(paragraph)
	advances := make([]fixed.Int26_6, len(runes))
	for i, r := range runes {
		adv, _ := face.GlyphAdvance(r)
		advances[i] = adv
	}

	// Convert character index -> byte index for slicing the original string.
	byteIdx := make([]int, len(runes)+1)
	b := 0
	for i, r := range runes {
		byteIdx[i] = b
		b += runeLen(r)
	}
	byteIdx[len(runes)] = b

	for i, r := range runes {
		adv := advances[i]
		if lineWidth+adv > maxW && i > lineStart && lastBreak >= 0 {
			lines = append(lines, Line{
				Text:  paragraph[byteIdx[lineStart]:byteIdx[lastBreak]],
				Width: Px(lineWidthAtBreak),
			})
			lineStart = lastBreak + 1
			// Reset accumulators starting from after the break.
			lineWidth = 0
			for j := lineStart; j <= i; j++ {
				lineWidth += advances[j]
			}
			lastBreak = -1
		} else {
			lineWidth += adv
		}
		if unicode.IsSpace(r) {
			lastBreak = i
			lineWidthAtBreak = lineWidth - adv
		}
	}
	if lineStart < len(runes) {
		lines = append(lines, Line{
			Text:  paragraph[byteIdx[lineStart]:],
			Width: Px(lineWidth),
		})
	} else if len(lines) == 0 {
		lines = append(lines, Line{})
	}
	return lines
}

func effectiveLineHeight(req ShapeRequest, fm font.Metrics) float32 {
	if req.LineHeight > 0 {
		return req.LineHeight
	}
	// CSS default leading is around 1.2 of font size; we follow the
	// font's own height when available, falling back to size * 1.2.
	h := Px(fm.Height)
	if h > 0 {
		return h
	}
	if req.Size > 0 {
		return req.Size * 1.2
	}
	return 17 // ~14px * 1.2
}

func runeLen(r rune) int {
	switch {
	case r < 0x80:
		return 1
	case r < 0x800:
		return 2
	case r < 0x10000:
		return 3
	default:
		return 4
	}
}
