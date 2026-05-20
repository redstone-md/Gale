// Package render defines the backend-agnostic draw command stream that
// sits between Gale's layout engine and the GPU. A laid-out tree is
// flattened by [Build] into a [DrawList], which any [Renderer]
// implementation can submit to the underlying graphics API.
//
// The package intentionally has no hard dependency on wgpu-go, OpenGL,
// or any other GPU binding. The reference Renderer for tests is a noop;
// the production wgpu backend lives behind a build tag in a separate
// file so this package compiles on any platform.
package render

import (
	"github.com/redstone-md/Gale/pkg/layout"
	"github.com/redstone-md/Gale/pkg/style"
	"github.com/redstone-md/Gale/pkg/text"
)

// CommandKind enumerates the draw operations a [Renderer] must support.
type CommandKind uint8

const (
	// CmdRect paints a filled rectangle.
	CmdRect CommandKind = iota + 1
	// CmdRoundedRect paints a rectangle with corner radius and optional border.
	CmdRoundedRect
	// CmdText paints a string at a baseline position.
	CmdText
	// CmdPushClip pushes a clipping rectangle onto the stack.
	CmdPushClip
	// CmdPopClip pops the top clipping rectangle.
	CmdPopClip
)

// Command is a single draw operation. The fields used by each kind are
// documented in the constants above; unused fields contain their zero
// value and a [Renderer] must ignore them.
type Command struct {
	Kind        CommandKind
	Box         layout.Box
	Fill        style.Color
	Stroke      style.Color
	StrokeWidth float32
	Radius      float32

	Text       string
	TextSize   float32
	TextWeight uint16
	TextColor  style.Color
	TextFamily string
	// TextFont is the resolved font used for shaping and rasterisation.
	// Backends that prefer family-based lookup may consult TextFamily
	// instead; pure-Go backends use TextFont directly to avoid a second
	// lookup. TextFont is never nil for CmdText commands emitted by
	// [Build].
	TextFont *text.Font
}

// DrawList is the ordered stream of draw commands produced for a single
// frame. Render backends may apply additional grouping or batching but
// must not reorder commands across clip boundaries: visual correctness
// depends on stable z-order.
type DrawList struct {
	Commands []Command
}

// Reset clears the command buffer while preserving its underlying
// capacity. Reusing a DrawList across frames keeps allocations to zero
// once the buffer has grown to the steady-state size.
func (d *DrawList) Reset() {
	d.Commands = d.Commands[:0]
}

// Append adds c to the command stream.
func (d *DrawList) Append(c Command) {
	d.Commands = append(d.Commands, c)
}

// Len reports the number of queued commands.
func (d *DrawList) Len() int { return len(d.Commands) }

// Renderer consumes [DrawList]s and produces pixels. Implementations
// are not required to be goroutine safe; callers are expected to invoke
// [Renderer.Begin], [Renderer.Submit], and [Renderer.End] from a single
// goroutine, typically the OS UI thread.
type Renderer interface {
	// Begin starts a new frame. Viewport is the full window area in
	// device-independent pixels.
	Begin(viewport layout.Box)

	// Submit hands a draw list to the renderer. Implementations are
	// allowed to retain the list pointer until [Renderer.End].
	Submit(list *DrawList)

	// End finalises the frame and presents it. After End returns, the
	// caller may safely mutate or recycle the submitted draw list.
	End()
}

// NoopRenderer implements [Renderer] without producing any output. It
// is useful for headless tests and benchmarks that exercise the layout
// and draw-list build path without standing up a GPU context.
type NoopRenderer struct {
	FrameCount   int
	CommandCount int
}

// Begin starts a new frame and resets per-frame counters that are scoped
// to the lifetime of the frame.
func (r *NoopRenderer) Begin(layout.Box) {}

// Submit records the size of the submitted draw list for tests to inspect.
func (r *NoopRenderer) Submit(list *DrawList) {
	r.CommandCount += list.Len()
}

// End finalises the no-op frame.
func (r *NoopRenderer) End() {
	r.FrameCount++
}
