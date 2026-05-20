package software

import (
	"image"
	"image/color"
	"image/draw"

	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
	"golang.org/x/image/vector"

	"github.com/redstone-md/Gale/pkg/layout"
	"github.com/redstone-md/Gale/pkg/render"
	"github.com/redstone-md/Gale/pkg/style"
)

// execute dispatches a single command to the appropriate rasteriser
// helper. Unknown command kinds are silently ignored so new kinds can
// be introduced upstream without forcing every backend to recompile in
// lockstep.
func (b *Backend) execute(cmd render.Command) {
	switch cmd.Kind {
	case render.CmdRect:
		b.fillRect(cmd.Box, cmd.Fill)
	case render.CmdRoundedRect:
		b.drawRoundedRect(cmd)
	case render.CmdText:
		b.drawText(cmd)
	case render.CmdPushClip:
		b.clips = append(b.clips, boxToRect(cmd.Box))
	case render.CmdPopClip:
		if len(b.clips) > 0 {
			b.clips = b.clips[:len(b.clips)-1]
		}
	}
}

func (b *Backend) fillRect(box layout.Box, c style.Color) {
	if c.IsTransparent() {
		return
	}
	rect := boxToRect(box).Intersect(b.currentClip())
	if rect.Empty() {
		return
	}
	draw.Draw(b.img, rect, &image.Uniform{C: styleToColor(c)}, image.Point{}, draw.Over)
}

func (b *Backend) drawRoundedRect(cmd render.Command) {
	if cmd.Radius <= 0 {
		// Fall back to a sharp rectangle; the rasteriser would do the
		// same work but at much higher cost.
		if !cmd.Fill.IsTransparent() {
			b.fillRect(cmd.Box, cmd.Fill)
		}
		if cmd.StrokeWidth > 0 && !cmd.Stroke.IsTransparent() {
			b.strokeRect(cmd.Box, cmd.StrokeWidth, cmd.Stroke)
		}
		return
	}

	if !cmd.Fill.IsTransparent() {
		b.fillRoundedPath(cmd.Box, cmd.Radius, cmd.Fill)
	}
	if cmd.StrokeWidth > 0 && !cmd.Stroke.IsTransparent() {
		b.strokeRoundedPath(cmd.Box, cmd.Radius, cmd.StrokeWidth, cmd.Stroke)
	}
}

// fillRoundedPath rasterises a rectangle with rounded corners using
// the vector package. The radius is clamped to half the shortest side
// so it cannot collapse into a pinched bow-tie shape.
func (b *Backend) fillRoundedPath(box layout.Box, radius float32, c style.Color) {
	r := clampRadius(box, radius)
	clip := b.currentClip()
	if clip.Empty() {
		return
	}

	rast := vector.NewRasterizer(b.img.Bounds().Dx(), b.img.Bounds().Dy())
	addRoundedPath(rast, box, r)
	src := &image.Uniform{C: styleToColor(c)}
	rast.Draw(b.img, clip, src, image.Point{})
}

// strokeRoundedPath rasterises the outline of a rounded rectangle as
// the difference of two rounded paths (outer fills the band, inner
// punches it out). This avoids depending on a generic path-stroke
// algorithm.
func (b *Backend) strokeRoundedPath(box layout.Box, radius, width float32, c style.Color) {
	if width <= 0 {
		return
	}
	outer := box
	outerR := clampRadius(outer, radius)

	inner := layout.Box{
		X:      box.X + width,
		Y:      box.Y + width,
		Width:  box.Width - 2*width,
		Height: box.Height - 2*width,
	}
	if inner.Width < 0 || inner.Height < 0 {
		// Border is thicker than the shape; treat as a filled rounded rect.
		b.fillRoundedPath(box, radius, c)
		return
	}
	innerR := radius - width
	if innerR < 0 {
		innerR = 0
	}

	clip := b.currentClip()
	if clip.Empty() {
		return
	}

	rast := vector.NewRasterizer(b.img.Bounds().Dx(), b.img.Bounds().Dy())
	addRoundedPath(rast, outer, outerR)
	// Inner subpath is reversed so the even-odd rule punches it out,
	// but the rasteriser uses non-zero by default; vector exposes only
	// non-zero. Trick: trace inner clockwise. We accomplish that by
	// passing a negative radius sentinel handled inside addRoundedPath.
	addRoundedPathReversed(rast, inner, innerR)

	src := &image.Uniform{C: styleToColor(c)}
	rast.Draw(b.img, clip, src, image.Point{})
}

// strokeRect draws four edge rectangles for a sharp-cornered border.
func (b *Backend) strokeRect(box layout.Box, width float32, c style.Color) {
	col := styleToColor(c)
	clip := b.currentClip()
	if clip.Empty() {
		return
	}
	fill := func(r image.Rectangle) {
		r = r.Intersect(clip)
		if !r.Empty() {
			draw.Draw(b.img, r, &image.Uniform{C: col}, image.Point{}, draw.Over)
		}
	}
	// Top
	fill(boxToRect(layout.Box{X: box.X, Y: box.Y, Width: box.Width, Height: width}))
	// Bottom
	fill(boxToRect(layout.Box{X: box.X, Y: box.Y + box.Height - width, Width: box.Width, Height: width}))
	// Left (skip the corners already painted by top/bottom)
	fill(boxToRect(layout.Box{X: box.X, Y: box.Y + width, Width: width, Height: box.Height - 2*width}))
	// Right
	fill(boxToRect(layout.Box{X: box.X + box.Width - width, Y: box.Y + width, Width: width, Height: box.Height - 2*width}))
}

func (b *Backend) drawText(cmd render.Command) {
	if cmd.Text == "" || cmd.TextFont == nil {
		return
	}
	face := cmd.TextFont.Face(cmd.TextSize, int(cmd.TextWeight))
	metrics := face.Metrics()
	// Baseline = top of the box + font ascent. This matches what the
	// measure pass returned, so the baseline sits inside the layout box.
	baseline := fixed.P(0, 0)
	baseline.X = fixed.I(int(cmd.Box.X))
	baseline.Y = fixed.I(int(cmd.Box.Y)) + metrics.Ascent

	clip := b.currentClip()
	// font.Drawer draws into the destination directly; we constrain via
	// a sub-image rather than clipping after the fact.
	dst := b.img.SubImage(clip).(*image.RGBA)

	d := &font.Drawer{
		Dst:  dst,
		Src:  image.NewUniform(styleToColor(cmd.TextColor)),
		Face: face,
		Dot:  baseline,
	}
	d.DrawString(cmd.Text)
}

func boxToRect(box layout.Box) image.Rectangle {
	x0 := int(box.X)
	y0 := int(box.Y)
	x1 := int(box.X + box.Width + 0.5)
	y1 := int(box.Y + box.Height + 0.5)
	return image.Rect(x0, y0, x1, y1)
}

func styleToColor(c style.Color) color.Color {
	return color.NRGBA{R: c.R, G: c.G, B: c.B, A: c.A}
}

func clampRadius(box layout.Box, r float32) float32 {
	half := box.Width / 2
	if box.Height/2 < half {
		half = box.Height / 2
	}
	if r > half {
		r = half
	}
	if r < 0 {
		r = 0
	}
	return r
}

// addRoundedPath appends a closed rounded-rect subpath to rast in the
// counter-clockwise direction (the rasteriser fills non-zero, so CCW
// adds coverage). Corners are approximated with cubic Bezier
// quarter-circles using the classic 0.5523 magic constant.
func addRoundedPath(rast *vector.Rasterizer, box layout.Box, r float32) {
	const k = 0.5522847498 // 4/3 * (sqrt(2)-1), the cubic Bezier circle approximation factor.
	x0, y0 := box.X, box.Y
	x1, y1 := box.X+box.Width, box.Y+box.Height
	if r <= 0 {
		rast.MoveTo(x0, y0)
		rast.LineTo(x1, y0)
		rast.LineTo(x1, y1)
		rast.LineTo(x0, y1)
		rast.ClosePath()
		return
	}
	c := r * k
	rast.MoveTo(x0+r, y0)
	rast.LineTo(x1-r, y0)
	rast.CubeTo(x1-r+c, y0, x1, y0+r-c, x1, y0+r)
	rast.LineTo(x1, y1-r)
	rast.CubeTo(x1, y1-r+c, x1-r+c, y1, x1-r, y1)
	rast.LineTo(x0+r, y1)
	rast.CubeTo(x0+r-c, y1, x0, y1-r+c, x0, y1-r)
	rast.LineTo(x0, y0+r)
	rast.CubeTo(x0, y0+r-c, x0+r-c, y0, x0+r, y0)
	rast.ClosePath()
}

// addRoundedPathReversed appends the same subpath as [addRoundedPath]
// but in clockwise order, which subtracts coverage under the non-zero
// fill rule. This is used to punch the inner hole when drawing a
// stroked rounded rectangle as a single filled path.
func addRoundedPathReversed(rast *vector.Rasterizer, box layout.Box, r float32) {
	const k = 0.5522847498
	x0, y0 := box.X, box.Y
	x1, y1 := box.X+box.Width, box.Y+box.Height
	if r <= 0 {
		rast.MoveTo(x0, y0)
		rast.LineTo(x0, y1)
		rast.LineTo(x1, y1)
		rast.LineTo(x1, y0)
		rast.ClosePath()
		return
	}
	c := r * k
	rast.MoveTo(x0+r, y0)
	rast.CubeTo(x0+r-c, y0, x0, y0+r-c, x0, y0+r)
	rast.LineTo(x0, y1-r)
	rast.CubeTo(x0, y1-r+c, x0+r-c, y1, x0+r, y1)
	rast.LineTo(x1-r, y1)
	rast.CubeTo(x1-r+c, y1, x1, y1-r+c, x1, y1-r)
	rast.LineTo(x1, y0+r)
	rast.CubeTo(x1, y0+r-c, x1-r+c, y0, x1-r, y0)
	rast.ClosePath()
}

// Silence unused-import lint for xdraw on platforms where the package
// is referenced only by name. It is used by future scaler integration.
var _ = xdraw.NearestNeighbor
