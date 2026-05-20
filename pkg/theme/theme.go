package theme

import (
	"github.com/redstone-md/Gale/pkg/signal"
	"github.com/redstone-md/Gale/pkg/style"
)

type Theme struct {
	Background     style.Color
	Foreground     style.Color
	Primary        style.Color
	Accent         style.Color
	Border         style.Color
	CardBackground style.Color
	ButtonNormal   style.Color
	ButtonHover    style.Color
	ButtonActive   style.Color
}

var Light = Theme{
	Background:     style.Hex("#f8f9fa"),
	Foreground:     style.Hex("#212529"),
	Primary:        style.Hex("#0d6efd"),
	Accent:         style.Hex("#6f42c1"),
	Border:         style.Hex("#dee2e6"),
	CardBackground: style.Hex("#ffffff"),
	ButtonNormal:   style.Hex("#e9ecef"),
	ButtonHover:    style.Hex("#dee2e6"),
	ButtonActive:   style.Hex("#ced4da"),
}

var Dark = Theme{
	Background:     style.Hex("#121212"),
	Foreground:     style.Hex("#e0e0e0"),
	Primary:        style.Hex("#bb86fc"),
	Accent:         style.Hex("#03dac6"),
	Border:         style.Hex("#2c2c2c"),
	CardBackground: style.Hex("#1e1e1e"),
	ButtonNormal:   style.Hex("#2d2d2d"),
	ButtonHover:    style.Hex("#3d3d3d"),
	ButtonActive:   style.Hex("#4d4d4d"),
}

// Current holds the active theme and can be read inside computed properties or effects.
var Current = signal.New(Dark)
