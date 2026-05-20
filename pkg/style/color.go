package style

import (
	"errors"
	"fmt"
)

// Color is a straight (non-premultiplied) sRGB color with 8 bits per channel.
// The zero value is fully transparent black.
type Color struct {
	R, G, B, A uint8
}

// Transparent is the zero color: fully transparent black.
var Transparent = Color{}

// RGB returns an opaque color with the given red, green, and blue channels.
func RGB(r, g, b uint8) Color { return Color{R: r, G: g, B: b, A: 255} }

// RGBA returns a color with the given channels, alpha included.
func RGBA(r, g, b, a uint8) Color { return Color{R: r, G: g, B: b, A: a} }

// ErrInvalidHex is returned by [ParseHex] when the input does not match
// the supported CSS hex formats: #RGB, #RGBA, #RRGGBB, or #RRGGBBAA.
var ErrInvalidHex = errors.New("style: invalid hex color")

// Hex parses a CSS-style hex color literal and panics if the input is
// malformed. It is intended for color literals in source code; for any
// value derived from user input, configuration, or a network call use
// [ParseHex] and handle the error.
//
// Supported forms:
//
//	#RGB        -> each nibble doubled (#abc -> #aabbcc)
//	#RGBA       -> with alpha
//	#RRGGBB
//	#RRGGBBAA
func Hex(s string) Color {
	c, err := ParseHex(s)
	if err != nil {
		panic(fmt.Errorf("%w: %q", err, s))
	}
	return c
}

// ParseHex parses a CSS-style hex color literal. See [Hex] for the
// accepted formats. Whitespace is not trimmed; callers are expected to
// pass already-trimmed input.
func ParseHex(s string) (Color, error) {
	if len(s) < 4 || s[0] != '#' {
		return Color{}, ErrInvalidHex
	}
	body := s[1:]
	switch len(body) {
	case 3:
		r, ok1 := hexNibble(body[0])
		g, ok2 := hexNibble(body[1])
		b, ok3 := hexNibble(body[2])
		if !(ok1 && ok2 && ok3) {
			return Color{}, ErrInvalidHex
		}
		return Color{R: r*16 + r, G: g*16 + g, B: b*16 + b, A: 255}, nil
	case 4:
		r, ok1 := hexNibble(body[0])
		g, ok2 := hexNibble(body[1])
		b, ok3 := hexNibble(body[2])
		a, ok4 := hexNibble(body[3])
		if !(ok1 && ok2 && ok3 && ok4) {
			return Color{}, ErrInvalidHex
		}
		return Color{R: r*16 + r, G: g*16 + g, B: b*16 + b, A: a*16 + a}, nil
	case 6:
		r, ok1 := hexByte(body[0], body[1])
		g, ok2 := hexByte(body[2], body[3])
		b, ok3 := hexByte(body[4], body[5])
		if !(ok1 && ok2 && ok3) {
			return Color{}, ErrInvalidHex
		}
		return Color{R: r, G: g, B: b, A: 255}, nil
	case 8:
		r, ok1 := hexByte(body[0], body[1])
		g, ok2 := hexByte(body[2], body[3])
		b, ok3 := hexByte(body[4], body[5])
		a, ok4 := hexByte(body[6], body[7])
		if !(ok1 && ok2 && ok3 && ok4) {
			return Color{}, ErrInvalidHex
		}
		return Color{R: r, G: g, B: b, A: a}, nil
	default:
		return Color{}, ErrInvalidHex
	}
}

func hexNibble(c byte) (uint8, bool) {
	switch {
	case c >= '0' && c <= '9':
		return c - '0', true
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10, true
	case c >= 'A' && c <= 'F':
		return c - 'A' + 10, true
	default:
		return 0, false
	}
}

func hexByte(hi, lo byte) (uint8, bool) {
	h, ok1 := hexNibble(hi)
	l, ok2 := hexNibble(lo)
	if !(ok1 && ok2) {
		return 0, false
	}
	return h*16 + l, true
}

// RGBAFloat returns the color's channels as floats in [0, 1]. Useful for
// passing colors to GPU pipelines that expect float32 vertex attributes.
func (c Color) RGBAFloat() (r, g, b, a float32) {
	return float32(c.R) / 255, float32(c.G) / 255, float32(c.B) / 255, float32(c.A) / 255
}

// IsTransparent reports whether the alpha channel is zero. The renderer
// can skip transparent draws as an optimization.
func (c Color) IsTransparent() bool { return c.A == 0 }

// WithAlpha returns a copy of c with the alpha channel replaced.
func (c Color) WithAlpha(a uint8) Color {
	c.A = a
	return c
}
