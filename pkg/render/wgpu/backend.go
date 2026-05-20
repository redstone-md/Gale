// Package wgpu implements a [render.Renderer] on top of the WebGPU API
// via the go-webgpu cgo bindings. It targets the desktop wgpu-native
// build of WebGPU so the same Go code runs on D3D12 on Windows, Metal
// on macOS, and Vulkan on Linux without further configuration.
//
// The backend is intentionally limited to solid and rounded rectangles
// in its first release; text rasterisation will land alongside the
// glyph-atlas integration in a follow-up package. Until that arrives,
// CmdText commands are silently dropped here — application code that
// needs text on the GPU path should also use the software renderer to
// composite the affected layer.
package wgpu

import (
	"errors"
	"fmt"
	"unsafe"

	wgpu "github.com/rajveermalviya/go-webgpu/wgpu"

	"github.com/gale-ui/gale/pkg/layout"
	"github.com/gale-ui/gale/pkg/render"
	"github.com/gale-ui/gale/pkg/style"
)

// SurfaceDescriptor carries the native window handles needed to attach
// a wgpu surface to a host window. Exactly one of the platform-
// specific field groups should be populated; callers typically obtain
// it from the windowing layer.
type SurfaceDescriptor struct {
	Win32HWND      uintptr
	Win32HINSTANCE uintptr
	X11Window      uintptr
	X11Display     uintptr
	CocoaWindow    uintptr
	WaylandSurface uintptr
	WaylandDisplay uintptr
}

// Backend is the wgpu-backed [render.Renderer].
type Backend struct {
	instance *wgpu.Instance
	adapter  *wgpu.Adapter
	device   *wgpu.Device
	queue    *wgpu.Queue
	surface  *wgpu.Surface

	swapChain     *wgpu.SwapChain
	swapDesc      wgpu.SwapChainDescriptor
	swapValid     bool
	format        wgpu.TextureFormat
	alphaMode     wgpu.CompositeAlphaMode

	solidPipeline *wgpu.RenderPipeline
	bindLayout    *wgpu.BindGroupLayout
	uniformBuf    *wgpu.Buffer
	bindGroup     *wgpu.BindGroup

	vertexBuf    *wgpu.Buffer
	vertexBufCap uint64

	vertices []solidVertex

	currentView *wgpu.TextureView
	encoder     *wgpu.CommandEncoder
	pass        *wgpu.RenderPassEncoder
}

// solidVertex is the per-vertex data uploaded for the solid rect
// pipeline. The layout mirrors the WGSL Vertex struct.
type solidVertex struct {
	x, y       float32
	r, g, b, a float32
}

const solidVertexSize = uint64(unsafe.Sizeof(solidVertex{}))

// ErrAlreadyClosed is returned by [Backend.Close] if it has already run.
var ErrAlreadyClosed = errors.New("wgpu: backend already closed")

// New constructs a wgpu backend bound to the given surface descriptor.
// The initial swap-chain size matches the supplied width and height in
// physical pixels.
func New(desc SurfaceDescriptor, width, height uint32) (*Backend, error) {
	if width == 0 || height == 0 {
		return nil, errors.New("wgpu: width and height must be > 0")
	}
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

	caps := surface.GetCapabilities(adapter)
	format := pickFormat(caps.Formats)
	alphaMode := pickAlphaMode(caps.AlphaModes)

	b := &Backend{
		instance:  inst,
		adapter:   adapter,
		device:    device,
		queue:     queue,
		surface:   surface,
		format:    format,
		alphaMode: alphaMode,
	}
	if err := b.buildSolidPipeline(); err != nil {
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
	if b.uniformBuf != nil {
		b.uniformBuf.Release()
	}
	if b.bindGroup != nil {
		b.bindGroup.Release()
	}
	if b.bindLayout != nil {
		b.bindLayout.Release()
	}
	if b.solidPipeline != nil {
		b.solidPipeline.Release()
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
		PresentMode: wgpu.PresentMode_Fifo,
		AlphaMode:   b.alphaMode,
	}
	chain, err := b.device.CreateSwapChain(b.surface, &b.swapDesc)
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
		// Acquire failed (e.g., outdated swap chain). Drop the frame
		// and rebuild on the next one.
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
	b.pass.SetPipeline(b.solidPipeline)
	b.pass.SetBindGroup(0, b.bindGroup, nil)

	b.vertices = b.vertices[:0]
}

// Submit translates a draw list into vertex data and queues a single
// draw call. Commands that the backend does not yet support
// (CmdText, CmdPushClip, CmdPopClip) are skipped.
func (b *Backend) Submit(list *render.DrawList) {
	for _, cmd := range list.Commands {
		switch cmd.Kind {
		case render.CmdRect:
			b.emitSolidQuad(cmd.Box, cmd.Fill)
		case render.CmdRoundedRect:
			// First pass: fall back to a sharp solid quad. The rounded
			// pipeline lives in shaders.go and will replace this once
			// the bind layout is generalised to per-instance uniforms.
			if !cmd.Fill.IsTransparent() {
				b.emitSolidQuad(cmd.Box, cmd.Fill)
			}
		}
	}
}

// End finishes the current frame and presents the swap-chain image.
func (b *Backend) End() {
	if b.pass == nil || b.encoder == nil {
		return
	}
	if len(b.vertices) > 0 {
		b.uploadVertices()
		b.pass.SetVertexBuffer(0, b.vertexBuf, 0, uint64(len(b.vertices))*solidVertexSize)
		b.pass.Draw(uint32(len(b.vertices)), 1, 0, 0)
	}
	b.pass.End()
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

func (b *Backend) uploadVertices() {
	size := uint64(len(b.vertices)) * solidVertexSize
	if b.vertexBuf == nil || size > b.vertexBufCap {
		if b.vertexBuf != nil {
			b.vertexBuf.Release()
		}
		// Allocate with headroom so we are not reallocating on every
		// frame in the steady state.
		cap := nextPow2(size * 2)
		buf, err := b.device.CreateBuffer(&wgpu.BufferDescriptor{
			Label: "gale-vertex",
			Size:  cap,
			Usage: wgpu.BufferUsage_Vertex | wgpu.BufferUsage_CopyDst,
		})
		if err != nil {
			return
		}
		b.vertexBuf = buf
		b.vertexBufCap = cap
	}
	bytes := unsafe.Slice(
		(*byte)(unsafe.Pointer(unsafe.SliceData(b.vertices))),
		size,
	)
	_ = b.queue.WriteBuffer(b.vertexBuf, 0, bytes)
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
