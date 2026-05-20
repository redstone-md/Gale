// Package text supplies font loading, shaping, and measurement helpers
// for Gale's text leaves. It builds on golang.org/x/image/font so it
// has no cgo dependency and runs identically on every platform Go
// supports.
//
// A single [Font] instance caches one [font.Face] per (size, weight)
// pair. Faces are expensive to construct because they pre-rasterize
// hinted outlines, so the cache amortises that cost across frames.
// Font is safe for concurrent reads after construction; mutations
// (face cache growth) are serialised by an internal mutex.
package text

import (
	"errors"
	"fmt"
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

// Font wraps a parsed sfnt.Font with a cached face pool.
type Font struct {
	mu       sync.Mutex
	regular  *sfnt.Font
	bold     *sfnt.Font
	faces    map[faceKey]font.Face
	familyID string
}

type faceKey struct {
	size   uint32 // size in 1/64ths of a pixel (matches fixed.Int26_6)
	weight int32
}

// ErrFontParse wraps an underlying parse error from the sfnt or
// opentype packages.
var ErrFontParse = errors.New("text: failed to parse font")

// DefaultFont returns the Gale default font, which is the Go Regular
// typeface embedded by golang.org/x/image. It never fails because the
// font data is compiled in.
func DefaultFont() *Font {
	f, err := New(goregular.TTF, gobold.TTF)
	if err != nil {
		// goregular and gobold are statically embedded, so a parse error
		// would be a compile-time invariant violation.
		panic(fmt.Errorf("text: default font parse: %w", err))
	}
	f.familyID = "Go"
	return f
}

// New parses a regular and (optional) bold TTF blob. If boldTTF is
// nil the bold face falls back to the regular face. The returned
// Font is ready to use.
func New(regularTTF, boldTTF []byte) (*Font, error) {
	reg, err := sfnt.Parse(regularTTF)
	if err != nil {
		return nil, fmt.Errorf("%w: regular: %v", ErrFontParse, err)
	}
	f := &Font{regular: reg, faces: map[faceKey]font.Face{}}
	if len(boldTTF) > 0 {
		b, err := sfnt.Parse(boldTTF)
		if err != nil {
			return nil, fmt.Errorf("%w: bold: %v", ErrFontParse, err)
		}
		f.bold = b
	}
	return f, nil
}

// Face returns a cached font.Face for the given size and weight. Weight
// is the CSS weight (100–900); values >= 600 select the bold face when
// one is available, otherwise the regular face is used and the
// renderer is expected to synthesise emboldening.
func (f *Font) Face(size float32, weight int) font.Face {
	if size <= 0 {
		size = 14
	}
	key := faceKey{size: uint32(size * 64), weight: int32(weight)}

	f.mu.Lock()
	defer f.mu.Unlock()

	if face, ok := f.faces[key]; ok {
		return face
	}

	src := f.regular
	if weight >= 600 && f.bold != nil {
		src = f.bold
	}
	face, err := opentype.NewFace(src, &opentype.FaceOptions{
		Size:    float64(size),
		DPI:     72,
		Hinting: font.HintingFull,
	})
	if err != nil {
		// opentype.NewFace cannot fail for a valid sfnt.Font and
		// positive size; treat any error as a programmer bug.
		panic(fmt.Errorf("text: open face: %w", err))
	}
	f.faces[key] = face
	return face
}

// Family returns the font family identifier for use by renderer
// backends that key glyph atlases by family name.
func (f *Font) Family() string { return f.familyID }

// Px converts a fixed.Int26_6 to its float32 pixel equivalent.
func Px(v fixed.Int26_6) float32 { return float32(v) / 64 }
