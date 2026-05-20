package wgpu

import (
	"errors"
	"runtime"

	wgpu "github.com/rajveermalviya/go-webgpu/wgpu"
)

// makeSurface constructs a wgpu surface from the platform-specific
// handles in desc. The descriptor must populate the field group that
// matches the host OS; mixing groups (for example a Wayland surface on
// Windows) is not supported.
func makeSurface(inst *wgpu.Instance, desc SurfaceDescriptor) (*wgpu.Surface, error) {
	sd := &wgpu.SurfaceDescriptor{Label: "gale-surface"}

	switch runtime.GOOS {
	case "windows":
		if desc.Win32HWND == 0 {
			return nil, errors.New("wgpu: Win32HWND is required on windows")
		}
		sd.WindowsHWND = &wgpu.SurfaceDescriptorFromWindowsHWND{
			Hinstance: unsafePtr(desc.Win32HINSTANCE),
			Hwnd:      unsafePtr(desc.Win32HWND),
		}
	case "linux":
		switch {
		case desc.WaylandSurface != 0:
			sd.WaylandSurface = &wgpu.SurfaceDescriptorFromWaylandSurface{
				Display: unsafePtr(desc.WaylandDisplay),
				Surface: unsafePtr(desc.WaylandSurface),
			}
		case desc.X11Window != 0:
			sd.XlibWindow = &wgpu.SurfaceDescriptorFromXlibWindow{
				Display: unsafePtr(desc.X11Display),
				Window:  uint32(desc.X11Window),
			}
		default:
			return nil, errors.New("wgpu: linux requires X11Window or WaylandSurface")
		}
	case "darwin":
		if desc.CocoaWindow == 0 {
			return nil, errors.New("wgpu: CocoaWindow is required on darwin")
		}
		sd.MetalLayer = &wgpu.SurfaceDescriptorFromMetalLayer{
			Layer: unsafePtr(desc.CocoaWindow),
		}
	default:
		return nil, errors.New("wgpu: unsupported platform " + runtime.GOOS)
	}

	s := inst.CreateSurface(sd)
	if s == nil {
		return nil, errors.New("wgpu: CreateSurface returned nil")
	}
	return s, nil
}
