package wgpu

import (
	"testing"

	wgpu "github.com/rajveermalviya/go-webgpu/wgpu"

	"github.com/redstone-md/Gale/pkg/render"
)

// Compile-time check: Backend satisfies render.Renderer.
var _ render.Renderer = (*Backend)(nil)

func TestPickFormatPrefersBGRA(t *testing.T) {
	got := pickFormat([]wgpu.TextureFormat{
		wgpu.TextureFormat_RGBA8Unorm,
		wgpu.TextureFormat_BGRA8Unorm,
		wgpu.TextureFormat_RGBA16Float,
	})
	if got != wgpu.TextureFormat_BGRA8Unorm {
		t.Errorf("got %v, want BGRA8Unorm", got)
	}
}

func TestPickFormatFallsBackToFirst(t *testing.T) {
	got := pickFormat([]wgpu.TextureFormat{wgpu.TextureFormat_RGBA8Unorm})
	if got != wgpu.TextureFormat_RGBA8Unorm {
		t.Errorf("got %v, want RGBA8Unorm fallback", got)
	}
}

func TestPickFormatEmptyDefault(t *testing.T) {
	got := pickFormat(nil)
	if got != wgpu.TextureFormat_BGRA8Unorm {
		t.Errorf("empty list default = %v", got)
	}
}

func TestPickAlphaModePrefersOpaque(t *testing.T) {
	got := pickAlphaMode([]wgpu.CompositeAlphaMode{
		wgpu.CompositeAlphaMode_PreMultiplied,
		wgpu.CompositeAlphaMode_Opaque,
	})
	if got != wgpu.CompositeAlphaMode_Opaque {
		t.Errorf("got %v, want Opaque", got)
	}
}

func TestNextPow2(t *testing.T) {
	cases := map[uint64]uint64{
		0:   1,
		1:   1,
		2:   2,
		3:   4,
		15:  16,
		16:  16,
		17:  32,
		129: 256,
	}
	for in, want := range cases {
		if got := nextPow2(in); got != want {
			t.Errorf("nextPow2(%d) = %d, want %d", in, got, want)
		}
	}
}

func TestAlignUp(t *testing.T) {
	cases := map[uint64]uint64{
		0:  0,
		1:  4,
		4:  4,
		5:  8,
		15: 16,
	}
	for in, want := range cases {
		if got := alignUp(in, 4); got != want {
			t.Errorf("alignUp(%d, 4) = %d, want %d", in, got, want)
		}
	}
}

func TestSolidVertexSizeMatchesShader(t *testing.T) {
	// WGSL vertex layout expects 24 bytes per vertex (vec2 + vec4 of f32).
	if solidVertexSize != 24 {
		t.Errorf("solid vertex size = %d, want 24", solidVertexSize)
	}
}

func TestNewRejectsZeroSize(t *testing.T) {
	_, err := New(SurfaceDescriptor{Win32HWND: 1}, 0, 100)
	if err == nil {
		t.Error("expected error for zero width")
	}
	_, err = New(SurfaceDescriptor{Win32HWND: 1}, 100, 0)
	if err == nil {
		t.Error("expected error for zero height")
	}
}
