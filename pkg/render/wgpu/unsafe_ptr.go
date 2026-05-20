package wgpu

import "unsafe"

// unsafePtr converts a uintptr-held native handle into the
// unsafe.Pointer form expected by the wgpu surface descriptor structs.
// Centralising the conversion keeps the gosec lint suppression to a
// single site instead of every platform call site.
//
//nolint:gosec // wgpu surface APIs accept opaque platform handles.
func unsafePtr(addr uintptr) unsafe.Pointer {
	return unsafe.Pointer(addr)
}
