package wgpu

import (
	"image"
	"image/draw"
	"sync"

	wgpu "github.com/rajveermalviya/go-webgpu/wgpu"
	"golang.org/x/image/math/fixed"

	"github.com/redstone-md/Gale/pkg/text"
)

type glyphKey struct {
	family string
	size   uint32 // size in 1/64ths of a pixel (fixed.Int26_6 representation)
	weight int
	r      rune
}

type GlyphInfo struct {
	U0, V0, U1, V1 float32 // Texture coordinates
	Width, Height  int     // Dimension in pixels
	OffsetX        int     // Offset X from baseline
	OffsetY        int     // Offset Y from baseline
	Advance        float32 // Advance width in pixels
}

type GlyphAtlas struct {
	device *wgpu.Device
	queue  *wgpu.Queue

	width   int
	height  int
	texture *wgpu.Texture
	view    *wgpu.TextureView
	sampler *wgpu.Sampler

	mu        sync.Mutex
	rowX      int
	rowY      int
	rowHeight int
	glyphs    map[glyphKey]GlyphInfo
}

func NewGlyphAtlas(device *wgpu.Device, queue *wgpu.Queue, width, height int) (*GlyphAtlas, error) {
	tex, err := device.CreateTexture(&wgpu.TextureDescriptor{
		Label: "gale-glyph-atlas",
		Size: wgpu.Extent3D{
			Width:              uint32(width),
			Height:             uint32(height),
			DepthOrArrayLayers: 1,
		},
		MipLevelCount: 1,
		SampleCount:   1,
		Dimension:     wgpu.TextureDimension_2D,
		Format:        wgpu.TextureFormat_R8Unorm,
		Usage:         wgpu.TextureUsage_TextureBinding | wgpu.TextureUsage_CopyDst,
	})
	if err != nil {
		return nil, err
	}

	view, err := tex.CreateView(nil)
	if err != nil {
		tex.Release()
		return nil, err
	}

	sampler, err := device.CreateSampler(&wgpu.SamplerDescriptor{
		Label:          "gale-glyph-sampler",
		AddressModeU:   wgpu.AddressMode_ClampToEdge,
		AddressModeV:   wgpu.AddressMode_ClampToEdge,
		AddressModeW:   wgpu.AddressMode_ClampToEdge,
		MagFilter:      wgpu.FilterMode_Linear,
		MinFilter:      wgpu.FilterMode_Linear,
		MipmapFilter:   wgpu.MipmapFilterMode_Linear,
		MaxAnisotrophy: 1,
	})
	if err != nil {
		view.Release()
		tex.Release()
		return nil, err
	}

	return &GlyphAtlas{
		device:  device,
		queue:   queue,
		width:   width,
		height:  height,
		texture: tex,
		view:    view,
		sampler: sampler,
		glyphs:  make(map[glyphKey]GlyphInfo),
	}, nil
}

func (a *GlyphAtlas) Close() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.sampler != nil {
		a.sampler.Release()
		a.sampler = nil
	}
	if a.view != nil {
		a.view.Release()
		a.view = nil
	}
	if a.texture != nil {
		a.texture.Release()
		a.texture = nil
	}
}

// Get retrieves a glyph from the atlas, rendering and uploading it if not present.
func (a *GlyphAtlas) Get(fontObj *text.Font, size float32, weight int, r rune) GlyphInfo {
	a.mu.Lock()
	defer a.mu.Unlock()

	sizeKey := uint32(size * 64)
	key := glyphKey{
		family: fontObj.Family(),
		size:   sizeKey,
		weight: weight,
		r:      r,
	}

	if info, ok := a.glyphs[key]; ok {
		return info
	}

	face := fontObj.Face(size, weight)
	dr, mask, maskp, advance, ok := face.Glyph(fixed.Point26_6{}, r)
	if !ok || dr.Empty() {
		// Just store the advance metric for whitespace/empty glyphs
		info := GlyphInfo{
			Advance: text.Px(advance),
		}
		a.glyphs[key] = info
		return info
	}

	w := dr.Dx()
	h := dr.Dy()

	// Shelf allocator
	if a.rowX+w > a.width {
		a.rowX = 0
		a.rowY += a.rowHeight
		a.rowHeight = 0
	}

	if a.rowY+h > a.height {
		// Atlas full! Clear and reset.
		a.clearLocked()
		a.rowX = 0
		a.rowY = 0
		a.rowHeight = 0
	}

	x := a.rowX
	y := a.rowY

	a.rowX += w
	if h > a.rowHeight {
		a.rowHeight = h
	}

	// Render the glyph to an alpha buffer
	img := image.NewAlpha(image.Rect(0, 0, w, h))
	draw.Draw(img, img.Bounds(), mask, maskp, draw.Src)

	// Upload to GPU texture
	dest := &wgpu.ImageCopyTexture{
		Texture:  a.texture,
		MipLevel: 0,
		Origin:   wgpu.Origin3D{X: uint32(x), Y: uint32(y), Z: 0},
		Aspect:   wgpu.TextureAspect_All,
	}
	dataLayout := &wgpu.TextureDataLayout{
		Offset:       0,
		BytesPerRow:  uint32(w),
		RowsPerImage: uint32(h),
	}
	writeSize := &wgpu.Extent3D{
		Width:              uint32(w),
		Height:             uint32(h),
		DepthOrArrayLayers: 1,
	}
	_ = a.queue.WriteTexture(dest, img.Pix, dataLayout, writeSize)

	info := GlyphInfo{
		U0:      float32(x) / float32(a.width),
		V0:      float32(y) / float32(a.height),
		U1:      float32(x+w) / float32(a.width),
		V1:      float32(y+h) / float32(a.height),
		Width:   w,
		Height:  h,
		OffsetX: dr.Min.X,
		OffsetY: dr.Min.Y,
		Advance: text.Px(advance),
	}
	a.glyphs[key] = info
	return info
}

func (a *GlyphAtlas) clearLocked() {
	clear(a.glyphs)
	// Fill texture with zeros
	zeros := make([]byte, a.width*a.height)
	dest := &wgpu.ImageCopyTexture{
		Texture:  a.texture,
		MipLevel: 0,
		Origin:   wgpu.Origin3D{X: 0, Y: 0, Z: 0},
		Aspect:   wgpu.TextureAspect_All,
	}
	dataLayout := &wgpu.TextureDataLayout{
		Offset:       0,
		BytesPerRow:  uint32(a.width),
		RowsPerImage: uint32(a.height),
	}
	writeSize := &wgpu.Extent3D{
		Width:              uint32(a.width),
		Height:             uint32(a.height),
		DepthOrArrayLayers: 1,
	}
	_ = a.queue.WriteTexture(dest, zeros, dataLayout, writeSize)
}
