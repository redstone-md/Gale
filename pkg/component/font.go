package component

import (
	"sync"

	"github.com/redstone-md/Gale/pkg/text"
)

var (
	defaultFontOnce sync.Once
	defaultFont     *text.Font
)

// DefaultFont returns the framework's default font, lazily initialised
// to the embedded Go typeface. The first call pays the parse cost
// (~3–4 ms on a modern x86); subsequent calls are a single mutex-free
// pointer load thanks to [sync.Once].
//
// Tests and callers that supply their own font do not pay this cost
// because the function is never invoked.
func DefaultFont() *text.Font {
	defaultFontOnce.Do(func() {
		defaultFont = text.DefaultFont()
	})
	return defaultFont
}

// resolveFont returns the [text.Font] to use for a given TextStyle. An
// explicit Font wins; otherwise the package-level DefaultFont is used.
func resolveFont(ts TextStyle) *text.Font {
	if ts.Font != nil {
		return ts.Font
	}
	return DefaultFont()
}
