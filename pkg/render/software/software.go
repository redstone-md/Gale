// Package software implements a pure-Go pixel rasteriser for the
// [render.DrawList] format. It is the reference [render.Renderer] used
// by Gale's tests and any deployment that cannot host a GPU pipeline
// (CI, headless servers, embedded boards). The implementation depends
// only on golang.org/x/image, so it builds on every platform Go
// supports without cgo.
//
// The backend keeps a single [image.RGBA] buffer that is resized on
// demand when [Backend.Begin] is called with a viewport of different
// dimensions. Calling [Backend.Image] after [Backend.End] returns the
// most recent frame; the buffer is overwritten on the next Begin.
package software

import (
	"image"

	"github.com/redstone-md/Gale/pkg/layout"
	"github.com/redstone-md/Gale/pkg/render"
)

// Backend is a pure-Go implementation of [render.Renderer] that paints
// into an [image.RGBA] buffer. It is not safe for concurrent use; one
// Backend belongs to one frame producer.
type Backend struct {
	img   *image.RGBA
	clips []image.Rectangle
}

// New returns a fresh software backend. Its image buffer is allocated
// lazily on the first [Backend.Begin] call.
func New() *Backend { return &Backend{} }

// Image returns the most recently rendered frame. The pointer is
// stable across frames as long as the viewport size does not change;
// callers that capture the pointer for inspection should clone the
// buffer before the next [Backend.Begin] if they need the data to
// outlive the frame.
func (b *Backend) Image() *image.RGBA { return b.img }

// Begin starts a new frame. The viewport's width and height are
// rounded up to the nearest pixel and define the buffer size.
func (b *Backend) Begin(viewport layout.Box) {
	w := int(viewport.Width + 0.5)
	h := int(viewport.Height + 0.5)
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	if b.img == nil || b.img.Bounds().Dx() != w || b.img.Bounds().Dy() != h {
		b.img = image.NewRGBA(image.Rect(0, 0, w, h))
	} else {
		clear(b.img.Pix)
	}
	b.clips = b.clips[:0]
}

// Submit executes every command in the draw list in order.
func (b *Backend) Submit(list *render.DrawList) {
	for _, cmd := range list.Commands {
		b.execute(cmd)
	}
}

// End finalises the frame. The software backend has nothing to flush;
// the method exists to satisfy [render.Renderer].
func (b *Backend) End() {}

// currentClip returns the intersection of the image bounds and the
// outermost clip rectangle, used to scope every draw operation.
func (b *Backend) currentClip() image.Rectangle {
	bounds := b.img.Bounds()
	if len(b.clips) == 0 {
		return bounds
	}
	clip := b.clips[len(b.clips)-1]
	return clip.Intersect(bounds)
}
