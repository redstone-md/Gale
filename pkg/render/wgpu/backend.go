// Package wgpu implements a [render.Renderer] on top of the WebGPU API
// via the go-webgpu cgo bindings. It targets the desktop wgpu-native
// build of WebGPU so the same Go code runs on D3D12 on Windows, Metal
// on macOS, and Vulkan on Linux without further configuration.
package wgpu

import (
	"errors"
	"fmt"
	"os"
	"unsafe"

	wgpu "github.com/rajveermalviya/go-webgpu/wgpu"

	"github.com/redstone-md/Gale/pkg/layout"
	"github.com/redstone-md/Gale/pkg/render"
	"github.com/redstone-md/Gale/pkg/style"
	"github.com/redstone-md/Gale/pkg/text"
)

// SurfaceDescriptor carries the native window handles needed to attach
// a wgpu surface to a host window. Exactly one of the platform-
// specific field groups should be populated; callers typically obtain
// it from the windowing layer.
type SurfaceDescriptor struct {
	Win32HWND      unsafe.Pointer
	Win32HINSTANCE unsafe.Pointer
	X11Window      uintptr
	X11Display     unsafe.Pointer
	CocoaWindow    unsafe.Pointer
	WaylandSurface unsafe.Pointer
	WaylandDisplay unsafe.Pointer
}

// Pipeline types.
const (
	pipelineNone = iota
	pipelineSolid
	pipelineRounded
	pipelineText
)

// Backend is the wgpu-backed [render.Renderer].
type Backend struct {
	instance *wgpu.Instance
	adapter  *wgpu.Adapter
	device   *wgpu.Device
	queue    *wgpu.Queue
	surface  *wgpu.Surface

	swapChain   *wgpu.SwapChain
	swapDesc    wgpu.SwapChainDescriptor
	swapValid   bool
	format      wgpu.TextureFormat
	alphaMode   wgpu.CompositeAlphaMode
	presentMode wgpu.PresentMode

	solidPipeline   *wgpu.RenderPipeline
	roundedPipeline *wgpu.RenderPipeline
	textPipeline    *wgpu.RenderPipeline

	bindLayout          *wgpu.BindGroupLayout
	textBindGroupLayout *wgpu.BindGroupLayout

	uniformBuf    *wgpu.Buffer
	bindGroup     *wgpu.BindGroup
	textBindGroup *wgpu.BindGroup

	vertexBuf    *wgpu.Buffer
	vertexBufCap uint64
	vertexBufPos uint64

	roundedBuf    *wgpu.Buffer
	roundedBufCap uint64
	roundedBufPos uint64

	textBuf     *wgpu.Buffer
	textBufCap  uint64
	textBufPos  uint64
	retiredBufs []*wgpu.Buffer

	atlas *GlyphAtlas

	vertices        []solidVertex
	roundedVertices []roundedVertex
	textVertices    []textVertex

	currentView    *wgpu.TextureView
	encoder        *wgpu.CommandEncoder
	pass           *wgpu.RenderPassEncoder
	activePipeline int
}

// solidVertex is the per-vertex data uploaded for the solid rect
// pipeline. The layout mirrors the WGSL Vertex struct.
type solidVertex struct {
	x, y       float32
	r, g, b, a float32
}

const solidVertexSize = uint64(unsafe.Sizeof(solidVertex{}))

type roundedVertex struct {
	x, y        float32
	r, g, b, a  float32
	cx, cy      float32
	hw, hh      float32
	radius      float32
	strokeWidth float32
}

const roundedVertexSize = uint64(unsafe.Sizeof(roundedVertex{}))

type textVertex struct {
	x, y       float32
	u, v       float32
	r, g, b, a float32
}

const textVertexSize = uint64(unsafe.Sizeof(textVertex{}))

// ErrAlreadyClosed is returned by [Backend.Close] if it has already run.
var ErrAlreadyClosed = errors.New("wgpu: backend already closed")

// New constructs a wgpu backend bound to the given surface descriptor.
// The initial swap-chain size matches the supplied width and height in
// physical pixels.
func New(desc SurfaceDescriptor, width, height uint32) (*Backend, error) {
	if width == 0 || height == 0 {
		return nil, errors.New("wgpu: width and height must be > 0")
	}
	wgpu.SetLogLevel(wgpu.LogLevel_Error)
	inst := wgpu.CreateInstance(nil)
	if inst == nil {
		return nil, errors.New("wgpu: CreateInstance returned nil")
	}

	surface, err := makeSurface(inst, desc)
	if err != nil {
		inst.Release()
		return nil, err
	}

	adapter, err := inst.RequestAdapter(&wgpu.RequestAdapterOptions{
		CompatibleSurface: surface,
		PowerPreference:   wgpu.PowerPreference_HighPerformance,
	})
	if err != nil {
		surface.Release()
		inst.Release()
		return nil, fmt.Errorf("wgpu: request adapter: %w", err)
	}

	device, err := adapter.RequestDevice(nil)
	if err != nil {
		adapter.Release()
		surface.Release()
		inst.Release()
		return nil, fmt.Errorf("wgpu: request device: %w", err)
	}
	queue := device.GetQueue()

	format := surface.GetPreferredFormat(adapter)
	if format == wgpu.TextureFormat_Undefined {
		format = wgpu.TextureFormat_BGRA8Unorm
	}

	b := &Backend{
		instance:    inst,
		adapter:     adapter,
		device:      device,
		queue:       queue,
		surface:     surface,
		format:      format,
		alphaMode:   wgpu.CompositeAlphaMode_Opaque,
		presentMode: wgpu.PresentMode_Fifo,
	}

	atlas, err := NewGlyphAtlas(device, queue, 1024, 1024)
	if err != nil {
		b.Close()
		return nil, fmt.Errorf("wgpu: create glyph atlas: %w", err)
	}
	b.atlas = atlas

	if err := b.buildSolidPipeline(); err != nil {
		b.Close()
		return nil, err
	}
	if err := b.buildRoundedPipeline(); err != nil {
		b.Close()
		return nil, err
	}
	if err := b.buildTextPipeline(); err != nil {
		b.Close()
		return nil, err
	}
	if err := b.configureSwapChain(width, height); err != nil {
		b.Close()
		return nil, err
	}
	return b, nil
}

// Close releases every native resource owned by the backend. Subsequent
// method calls on the backend are undefined.
func (b *Backend) Close() error {
	if b.instance == nil {
		return ErrAlreadyClosed
	}
	if b.swapChain != nil {
		b.swapChain.Release()
	}
	if b.vertexBuf != nil {
		b.vertexBuf.Release()
	}
	if b.roundedBuf != nil {
		b.roundedBuf.Release()
	}
	if b.textBuf != nil {
		b.textBuf.Release()
	}
	for _, buf := range b.retiredBufs {
		buf.Release()
	}
	if b.uniformBuf != nil {
		b.uniformBuf.Release()
	}
	if b.bindGroup != nil {
		b.bindGroup.Release()
	}
	if b.textBindGroup != nil {
		b.textBindGroup.Release()
	}
	if b.bindLayout != nil {
		b.bindLayout.Release()
	}
	if b.textBindGroupLayout != nil {
		b.textBindGroupLayout.Release()
	}
	if b.solidPipeline != nil {
		b.solidPipeline.Release()
	}
	if b.roundedPipeline != nil {
		b.roundedPipeline.Release()
	}
	if b.textPipeline != nil {
		b.textPipeline.Release()
	}
	if b.atlas != nil {
		b.atlas.Close()
	}
	if b.surface != nil {
		b.surface.Release()
	}
	if b.queue != nil {
		b.queue.Release()
	}
	if b.device != nil {
		b.device.Release()
	}
	if b.adapter != nil {
		b.adapter.Release()
	}
	b.instance.Release()
	b.instance = nil
	return nil
}

// Resize reconfigures the swap chain for a new client area in physical
// pixels. It is cheap to call every frame; the underlying wgpu driver
// short-circuits no-op reconfigurations.
func (b *Backend) Resize(width, height uint32) error {
	if width == 0 || height == 0 {
		return nil
	}
	return b.configureSwapChain(width, height)
}

func (b *Backend) configureSwapChain(width, height uint32) error {
	if b.swapChain != nil {
		b.swapChain.Release()
		b.swapChain = nil
	}
	b.swapDesc = wgpu.SwapChainDescriptor{
		Usage:       wgpu.TextureUsage_RenderAttachment,
		Format:      b.format,
		Width:       width,
		Height:      height,
		PresentMode: b.presentMode,
		AlphaMode:   b.alphaMode,
	}
	chain, err := b.device.CreateSwapChain(b.surface, &b.swapDesc)
	if err != nil && b.swapDesc.PresentMode != wgpu.PresentMode_Fifo {
		// Fifo is the WebGPU baseline mode and the safest final fallback.
		b.swapDesc.PresentMode = wgpu.PresentMode_Fifo
		chain, err = b.device.CreateSwapChain(b.surface, &b.swapDesc)
	}
	if err != nil {
		b.swapValid = false
		return fmt.Errorf("wgpu: create swap chain: %w", err)
	}
	b.swapChain = chain
	b.swapValid = true
	return nil
}

// Begin starts a new frame and acquires the next swap-chain texture.
// The viewport box updates the projection uniform.
func (b *Backend) Begin(viewport layout.Box) {
	w := uint32(viewport.Width + 0.5)
	h := uint32(viewport.Height + 0.5)
	if w == 0 || h == 0 {
		return
	}
	if !b.swapValid || w != b.swapDesc.Width || h != b.swapDesc.Height {
		if err := b.configureSwapChain(w, h); err != nil {
			return
		}
	}

	b.writeUniforms(float32(b.swapDesc.Width), float32(b.swapDesc.Height))

	view, err := b.swapChain.GetCurrentTextureView()
	if err != nil {
		b.swapValid = false
		return
	}
	b.currentView = view

	enc, err := b.device.CreateCommandEncoder(&wgpu.CommandEncoderDescriptor{
		Label: "gale-frame",
	})
	if err != nil {
		view.Release()
		b.currentView = nil
		return
	}
	b.encoder = enc
	b.pass = enc.BeginRenderPass(&wgpu.RenderPassDescriptor{
		Label: "gale-pass",
		ColorAttachments: []wgpu.RenderPassColorAttachment{
			{
				View:       view,
				LoadOp:     wgpu.LoadOp_Clear,
				StoreOp:    wgpu.StoreOp_Store,
				ClearValue: wgpu.Color{R: 0, G: 0, B: 0, A: 0},
			},
		},
	})

	b.activePipeline = pipelineNone
	b.vertexBufPos = 0
	b.roundedBufPos = 0
	b.textBufPos = 0
	b.vertices = b.vertices[:0]
	b.roundedVertices = b.roundedVertices[:0]
	b.textVertices = b.textVertices[:0]
}

// Submit translates a draw list into vertex data and queues draws.
func (b *Backend) Submit(list *render.DrawList) {
	for _, cmd := range list.Commands {
		switch cmd.Kind {
		case render.CmdRect:
			b.setPipeline(pipelineSolid)
			b.emitSolidQuad(cmd.Box, cmd.Fill)
		case render.CmdRoundedRect:
			if !cmd.Fill.IsTransparent() {
				b.setPipeline(pipelineSolid)
				b.emitSolidQuad(cmd.Box, cmd.Fill)
			}
			if cmd.StrokeWidth > 0 && !cmd.Stroke.IsTransparent() {
				b.setPipeline(pipelineSolid)
				b.emitRectStroke(cmd.Box, cmd.Stroke, cmd.StrokeWidth)
			}
		case render.CmdText:
			if cmd.Text == "" || cmd.TextFont == nil {
				continue
			}
			b.setPipeline(pipelineText)
			b.emitText(cmd)
		}
	}
}

// End finishes the current frame and presents the swap-chain image.
func (b *Backend) End() {
	if b.pass == nil || b.encoder == nil {
		return
	}
	b.flush()
	if err := b.pass.End(); err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
	}
	b.pass.Release()
	b.pass = nil

	cmds, err := b.encoder.Finish(nil)
	if err == nil {
		b.queue.Submit(cmds)
		cmds.Release()
	}
	b.encoder.Release()
	b.encoder = nil

	if b.swapChain != nil {
		b.swapChain.Present()
	}
	if b.currentView != nil {
		b.currentView.Release()
		b.currentView = nil
	}
	b.releaseRetiredBuffers()
}

func (b *Backend) setPipeline(p int) {
	if b.activePipeline == p {
		return
	}
	b.flush()
	b.activePipeline = p
	if b.pass == nil {
		return
	}
	switch p {
	case pipelineSolid:
		b.pass.SetPipeline(b.solidPipeline)
		b.pass.SetBindGroup(0, b.bindGroup, nil)
	case pipelineRounded:
		b.pass.SetPipeline(b.roundedPipeline)
		b.pass.SetBindGroup(0, b.bindGroup, nil)
	case pipelineText:
		b.pass.SetPipeline(b.textPipeline)
		b.pass.SetBindGroup(0, b.bindGroup, nil)
		b.pass.SetBindGroup(1, b.textBindGroup, nil)
	}
}

func (b *Backend) flush() {
	if b.pass == nil {
		return
	}
	switch b.activePipeline {
	case pipelineSolid:
		if len(b.vertices) > 0 {
			buf, offset, size, ok := b.uploadSolidBatch()
			if !ok {
				b.vertices = b.vertices[:0]
				return
			}
			b.pass.SetVertexBuffer(0, buf, offset, size)
			b.pass.Draw(uint32(len(b.vertices)), 1, 0, 0)
			b.vertices = b.vertices[:0]
		}
	case pipelineRounded:
		if len(b.roundedVertices) > 0 {
			buf, offset, size, ok := b.uploadRoundedBatch()
			if !ok {
				b.roundedVertices = b.roundedVertices[:0]
				return
			}
			b.pass.SetVertexBuffer(0, buf, offset, size)
			b.pass.Draw(uint32(len(b.roundedVertices)), 1, 0, 0)
			b.roundedVertices = b.roundedVertices[:0]
		}
	case pipelineText:
		if len(b.textVertices) > 0 {
			buf, offset, size, ok := b.uploadTextBatch()
			if !ok {
				b.textVertices = b.textVertices[:0]
				return
			}
			b.pass.SetVertexBuffer(0, buf, offset, size)
			b.pass.Draw(uint32(len(b.textVertices)), 1, 0, 0)
			b.textVertices = b.textVertices[:0]
		}
	}
}

func (b *Backend) emitSolidQuad(box layout.Box, c style.Color) {
	if c.IsTransparent() {
		return
	}
	r, g, bb, a := c.RGBAFloat()
	x0, y0 := box.X, box.Y
	x1, y1 := box.X+box.Width, box.Y+box.Height
	b.vertices = append(b.vertices,
		solidVertex{x: x0, y: y0, r: r, g: g, b: bb, a: a},
		solidVertex{x: x1, y: y0, r: r, g: g, b: bb, a: a},
		solidVertex{x: x0, y: y1, r: r, g: g, b: bb, a: a},
		solidVertex{x: x1, y: y0, r: r, g: g, b: bb, a: a},
		solidVertex{x: x1, y: y1, r: r, g: g, b: bb, a: a},
		solidVertex{x: x0, y: y1, r: r, g: g, b: bb, a: a},
	)
}

func (b *Backend) emitRectStroke(box layout.Box, c style.Color, width float32) {
	if c.IsTransparent() || width <= 0 || box.Width <= 0 || box.Height <= 0 {
		return
	}
	if width > box.Width/2 {
		width = box.Width / 2
	}
	if width > box.Height/2 {
		width = box.Height / 2
	}
	b.emitSolidQuad(layout.Box{X: box.X, Y: box.Y, Width: box.Width, Height: width}, c)
	b.emitSolidQuad(layout.Box{X: box.X, Y: box.Y + box.Height - width, Width: box.Width, Height: width}, c)
	b.emitSolidQuad(layout.Box{X: box.X, Y: box.Y + width, Width: width, Height: box.Height - width*2}, c)
	b.emitSolidQuad(layout.Box{X: box.X + box.Width - width, Y: box.Y + width, Width: width, Height: box.Height - width*2}, c)
}

func (b *Backend) emitRoundedQuad(box layout.Box, c style.Color, radius, stroke float32) {
	if c.IsTransparent() {
		return
	}
	r, g, bb, a := c.RGBAFloat()
	x0, y0 := box.X, box.Y
	x1, y1 := box.X+box.Width, box.Y+box.Height

	hw := box.Width / 2
	hh := box.Height / 2
	cx := box.X + hw
	cy := box.Y + hh

	clampedRadius := clampRadius(box, radius)

	b.roundedVertices = append(b.roundedVertices,
		roundedVertex{x: x0, y: y0, r: r, g: g, b: bb, a: a, cx: cx, cy: cy, hw: hw, hh: hh, radius: clampedRadius, strokeWidth: stroke},
		roundedVertex{x: x1, y: y0, r: r, g: g, b: bb, a: a, cx: cx, cy: cy, hw: hw, hh: hh, radius: clampedRadius, strokeWidth: stroke},
		roundedVertex{x: x0, y: y1, r: r, g: g, b: bb, a: a, cx: cx, cy: cy, hw: hw, hh: hh, radius: clampedRadius, strokeWidth: stroke},
		roundedVertex{x: x1, y: y0, r: r, g: g, b: bb, a: a, cx: cx, cy: cy, hw: hw, hh: hh, radius: clampedRadius, strokeWidth: stroke},
		roundedVertex{x: x1, y: y1, r: r, g: g, b: bb, a: a, cx: cx, cy: cy, hw: hw, hh: hh, radius: clampedRadius, strokeWidth: stroke},
		roundedVertex{x: x0, y: y1, r: r, g: g, b: bb, a: a, cx: cx, cy: cy, hw: hw, hh: hh, radius: clampedRadius, strokeWidth: stroke},
	)
}

func (b *Backend) emitText(cmd render.Command) {
	face := cmd.TextFont.Face(cmd.TextSize, int(cmd.TextWeight))
	metrics := face.Metrics()

	curX := cmd.Box.X
	curY := cmd.Box.Y + text.Px(metrics.Ascent)

	r, g, bb, a := cmd.TextColor.RGBAFloat()

	var prevRune rune
	hasPrev := false

	for _, ch := range cmd.Text {
		if hasPrev {
			kern := face.Kern(prevRune, ch)
			curX += text.Px(kern)
		}

		gInfo := b.atlas.Get(cmd.TextFont, cmd.TextSize, int(cmd.TextWeight), ch)
		if gInfo.Width > 0 && gInfo.Height > 0 {
			x0 := curX + float32(gInfo.OffsetX)
			y0 := curY + float32(gInfo.OffsetY)
			x1 := x0 + float32(gInfo.Width)
			y1 := y0 + float32(gInfo.Height)

			b.textVertices = append(b.textVertices,
				textVertex{x: x0, y: y0, u: gInfo.U0, v: gInfo.V0, r: r, g: g, b: bb, a: a},
				textVertex{x: x1, y: y0, u: gInfo.U1, v: gInfo.V0, r: r, g: g, b: bb, a: a},
				textVertex{x: x0, y: y1, u: gInfo.U0, v: gInfo.V1, r: r, g: g, b: bb, a: a},
				textVertex{x: x1, y: y0, u: gInfo.U1, v: gInfo.V0, r: r, g: g, b: bb, a: a},
				textVertex{x: x1, y: y1, u: gInfo.U1, v: gInfo.V1, r: r, g: g, b: bb, a: a},
				textVertex{x: x0, y: y1, u: gInfo.U0, v: gInfo.V1, r: r, g: g, b: bb, a: a},
			)
		}
		curX += gInfo.Advance
		prevRune = ch
		hasPrev = true
	}
}

func (b *Backend) uploadSolidBatch() (*wgpu.Buffer, uint64, uint64, bool) {
	size := uint64(len(b.vertices)) * solidVertexSize
	if size == 0 {
		return nil, 0, 0, false
	}
	bytes := unsafe.Slice((*byte)(unsafe.Pointer(unsafe.SliceData(b.vertices))), size)
	buf, offset, ok := b.uploadVertexRange(&b.vertexBuf, &b.vertexBufCap, &b.vertexBufPos, "gale-vertex", size, bytes)
	return buf, offset, size, ok
}

func (b *Backend) uploadRoundedBatch() (*wgpu.Buffer, uint64, uint64, bool) {
	size := uint64(len(b.roundedVertices)) * roundedVertexSize
	if size == 0 {
		return nil, 0, 0, false
	}
	bytes := unsafe.Slice((*byte)(unsafe.Pointer(unsafe.SliceData(b.roundedVertices))), size)
	buf, offset, ok := b.uploadVertexRange(&b.roundedBuf, &b.roundedBufCap, &b.roundedBufPos, "gale-rounded-vertex", size, bytes)
	return buf, offset, size, ok
}

func (b *Backend) uploadTextBatch() (*wgpu.Buffer, uint64, uint64, bool) {
	size := uint64(len(b.textVertices)) * textVertexSize
	if size == 0 {
		return nil, 0, 0, false
	}
	bytes := unsafe.Slice((*byte)(unsafe.Pointer(unsafe.SliceData(b.textVertices))), size)
	buf, offset, ok := b.uploadVertexRange(&b.textBuf, &b.textBufCap, &b.textBufPos, "gale-text-vertex", size, bytes)
	return buf, offset, size, ok
}

func (b *Backend) uploadVertexRange(buf **wgpu.Buffer, cap, pos *uint64, label string, size uint64, bytes []byte) (*wgpu.Buffer, uint64, bool) {
	needed := alignUp(*pos, 4) + size
	if *buf == nil || needed > *cap {
		if *buf != nil {
			b.retireBuffer(*buf)
		}
		newCap := nextPow2(size * 2)
		if *cap*2 > newCap {
			newCap = *cap * 2
		}
		created, err := b.device.CreateBuffer(&wgpu.BufferDescriptor{
			Label: label,
			Size:  newCap,
			Usage: wgpu.BufferUsage_Vertex | wgpu.BufferUsage_CopyDst,
		})
		if err != nil {
			return nil, 0, false
		}
		*buf = created
		*cap = newCap
		*pos = 0
	}

	offset := alignUp(*pos, 4)
	if offset+size > *cap {
		return nil, 0, false
	}
	if err := b.queue.WriteBuffer(*buf, offset, bytes); err != nil {
		return nil, 0, false
	}
	*pos = offset + size
	return *buf, offset, true
}

func (b *Backend) retireBuffer(buf *wgpu.Buffer) {
	if buf != nil {
		b.retiredBufs = append(b.retiredBufs, buf)
	}
}

func (b *Backend) releaseRetiredBuffers() {
	for _, buf := range b.retiredBufs {
		buf.Release()
	}
	b.retiredBufs = b.retiredBufs[:0]
}

func (b *Backend) writeUniforms(w, h float32) {
	data := [2]float32{w, h}
	bytes := unsafe.Slice((*byte)(unsafe.Pointer(&data[0])), 8)
	_ = b.queue.WriteBuffer(b.uniformBuf, 0, bytes)
}

func pickFormat(formats []wgpu.TextureFormat) wgpu.TextureFormat {
	for _, f := range formats {
		if f == wgpu.TextureFormat_BGRA8Unorm {
			return f
		}
	}
	if len(formats) > 0 {
		return formats[0]
	}
	return wgpu.TextureFormat_BGRA8Unorm
}

func pickAlphaMode(modes []wgpu.CompositeAlphaMode) wgpu.CompositeAlphaMode {
	for _, m := range modes {
		if m == wgpu.CompositeAlphaMode_Opaque {
			return m
		}
	}
	if len(modes) > 0 {
		return modes[0]
	}
	return wgpu.CompositeAlphaMode_Auto
}

func nextPow2(n uint64) uint64 {
	if n == 0 {
		return 1
	}
	p := uint64(1)
	for p < n {
		p <<= 1
	}
	return p
}

func alignUp(v, alignment uint64) uint64 {
	if alignment == 0 {
		return v
	}
	rem := v % alignment
	if rem == 0 {
		return v
	}
	return v + alignment - rem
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
