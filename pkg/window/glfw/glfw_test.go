package glfw_test

import (
	"testing"

	"github.com/redstone-md/Gale/pkg/window"
	// Import for side-effects: the init function must register the backend.
	_ "github.com/redstone-md/Gale/pkg/window/glfw"
)

func TestImportRegistersBackend(t *testing.T) {
	if !window.HasBackend() {
		t.Fatal("importing pkg/window/glfw did not register a backend")
	}
}

// Smoke test that uses the registered backend factory without actually
// calling glfw.Init — the framework already verified that path in the
// preceding test. Anything beyond construction would require a display
// server and is out of scope for unit tests.
