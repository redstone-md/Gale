package main

import (
	"fmt"
	"math"
	"runtime"
	"time"

	"github.com/redstone-md/Gale"
	"github.com/redstone-md/Gale/pkg/layout"
	"github.com/redstone-md/Gale/pkg/render"
	"github.com/redstone-md/Gale/pkg/render/wgpu"
	"github.com/redstone-md/Gale/pkg/window"
	_ "github.com/redstone-md/Gale/pkg/window/glfw"
	glfwBackend "github.com/redstone-md/Gale/pkg/window/glfw"
)

func init() { runtime.LockOSThread() }

// ── palette ──────────────────────────────────────────────────────────
var (
	accent    = gale.Hex("#6C5CE7")
	accentAlt = gale.Hex("#00CEC9")
	rose      = gale.Hex("#FD79A8")
	amber     = gale.Hex("#FDCB6E")
	mint      = gale.Hex("#55EFC4")
	coral     = gale.Hex("#FF7675")
	sky       = gale.Hex("#74B9FF")
	slate     = gale.Hex("#636E72")
	dimText   = gale.Hex("#B2BEC3")
	white     = gale.Hex("#FFFFFF")
	darkBg    = gale.Hex("#0D1117")
	cardBg    = gale.Hex("#161B22")
	sectionBg = gale.Hex("#1C2128")
)

func main() {
	// ── Windows ──────────────────────────────────────────────────────
	win1, err := window.Open(window.Config{
		Title: "Gale — Feature Showcase", Width: 1160, Height: 720, Resizable: true,
	})
	must(err)

	// ── GPU backends ─────────────────────────────────────────────────
	gpu1 := initGPU(win1)

	win1.OnResize(func(w, h int) { _ = gpu1.Resize(uint32(w), uint32(h)) })

	// ── Reactive state ───────────────────────────────────────────────
	clicks := gale.NewSignal(0, gale.WithName[int]("clicks"))
	_ = gale.LoadState("state.json")
	fmt.Printf("Restored state: clicks=%d\n", clicks.Get())

	clicksX2 := gale.NewComputed(func() int { return clicks.Get() * 2 })

	animProgress := gale.NewSignal[float32](0.0)
	startTime := time.Now()

	// Subscribe to theme changes for console feedback
	gale.CurrentTheme.Subscribe(func() {
		th := gale.CurrentTheme.Get()
		if th.Background == gale.ThemeDark.Background {
			fmt.Println("Theme -> Dark")
		} else {
			fmt.Println("Theme -> Light")
		}
	})

	// ── Window 1 events ──────────────────────────────────────────────
	win1.OnEvent(func(e window.Event) {
		if e.Kind == window.EventPointerDown {
			w, _ := win1.Size()
			if e.PointerX > float32(w-340) {
				if gale.CurrentTheme.Get().Background == gale.ThemeDark.Background {
					gale.CurrentTheme.Set(gale.ThemeLight)
				} else {
					gale.CurrentTheme.Set(gale.ThemeDark)
				}
				return
			}

			clicks.Set(clicks.Get() + 1)
			_ = gale.SaveState("state.json")
			gale.Animate(animProgress, 1.0, 400*time.Millisecond, gale.EaseOut)
			go func() {
				time.Sleep(600 * time.Millisecond)
				gale.Animate(animProgress, 0.0, 600*time.Millisecond, gale.EaseInOut)
			}()
		}
	})

	// ── Render loop ──────────────────────────────────────────────────
	var dl1 render.DrawList
	var eng1 gale.LayoutEngine

	_ = win1.Run(func() {
		w, h := win1.Size()
		fw, fh := float32(w), float32(h)
		th := gale.CurrentTheme.Get()
		cl := clicks.Get()
		db := clicksX2.Get()
		ap := animProgress.Get()
		elapsed := float32(time.Since(startTime).Seconds())

		tree := appView(fw, fh, th, cl, db, ap, elapsed)
		lt := tree.ToLayout()
		eng1.Layout(lt, gale.LayoutSize{Width: fw, Height: fh})

		dl1.Reset()
		render.Build(lt, &dl1)
		gpu1.Begin(layout.Box{Width: fw, Height: fh})
		gpu1.Submit(&dl1)
		gpu1.End()
	})

	fmt.Println("Demo finished")
}

func appView(fw, fh float32, th gale.Theme, clicks, clicksX2 int, animProg, elapsed float32) *gale.Node {
	sidebarW := float32(340)
	if fw < 900 {
		sidebarW = 300
	}
	contentW := fw - sidebarW
	if contentW < 520 {
		contentW = fw
		sidebarW = 0
	}

	children := []*gale.Node{showcase(contentW, fh, th, clicks, clicksX2, animProg, elapsed)}
	if sidebarW > 0 {
		children = append(children, controlPanel(sidebarW, fh, th, clicks, clicksX2))
	}
	return gale.Row(
		gale.Style{Width: gale.Px(fw), Height: gale.Px(fh), BackgroundColor: darkBg},
		gale.Children(children...),
	)
}

// ═════════════════════════════════════════════════════════════════════
// Window 1 — Feature Showcase
// ═════════════════════════════════════════════════════════════════════

func showcase(fw, fh float32, th gale.Theme, clicks, clicksX2 int, animProg, elapsed float32) *gale.Node {
	return gale.Column(
		gale.Style{
			Width: gale.Px(fw), Height: gale.Px(fh),
			BackgroundColor: darkBg,
		},
		gale.Children(
			// ── Header ───────────────────────────────────────────────
			header(),
			// ── Scrollable body ──────────────────────────────────────
			gale.Column(
				gale.Style{
					FlexGrow: 1, Padding: gale.All(16), Gap: 8,
				},
				gale.Children(
					sectionLayout(),
					sectionTypography(),
					sectionComponents(th),
					sectionReactive(clicks, clicksX2, animProg),
					sectionAnimation(animProg, elapsed),
				),
			),
		),
	)
}

func header() *gale.Node {
	return gale.Row(
		gale.Style{
			Width: gale.Percent(100), Height: gale.Px(64),
			BackgroundColor: accent, Padding: gale.Symmetric(0, 24),
			AlignItems: gale.AlignCenter, Gap: 12,
		},
		gale.Children(
			gale.Text("Gale UI", gale.TextStyle{Size: 22, Weight: gale.WeightBold, Color: white}),
			gale.Spacer(),
			gale.Text("Feature Showcase", gale.TextStyle{Size: 13, Color: gale.RGBA(255, 255, 255, 180)}),
		),
	)
}

// ── Section: Flexbox Layout ──────────────────────────────────────────

func sectionLayout() *gale.Node {
	return section("1. Flexbox Layout",
		"Row, column, spacing, stretch and distribution",
		108,
		gale.Column(gale.Style{Gap: 10}, gale.Children(
			// Row with JustifySpaceBetween
			gale.Row(gale.Style{
				Gap: 8, JustifyContent: gale.JustifySpaceBetween,
			}, gale.Children(
				colorCard("Start", accent, 80),
				colorCard("Center", accentAlt, 80),
				colorCard("End", rose, 80),
			)),
			// Row with FlexGrow
			gale.Row(gale.Style{Gap: 8}, gale.Children(
				gale.Container(gale.Style{
					Width: gale.Px(60), Height: gale.Px(32),
					BackgroundColor: amber, BorderRadius: 6,
				}),
				gale.Container(gale.Style{
					FlexGrow: 1, Height: gale.Px(32),
					BackgroundColor: mint, BorderRadius: 6,
				}),
				gale.Container(gale.Style{
					Width: gale.Px(60), Height: gale.Px(32),
					BackgroundColor: sky, BorderRadius: 6,
				}),
			)),
		)),
	)
}

func colorCard(label string, bg gale.Color, w float32) *gale.Node {
	return gale.Column(gale.Style{
		Width: gale.Px(w), Height: gale.Px(42),
		BackgroundColor: bg, BorderRadius: 8,
		JustifyContent: gale.JustifyCenter, AlignItems: gale.AlignCenter,
	}, gale.Children(
		gale.Text(label, gale.TextStyle{Size: 11, Weight: gale.WeightSemiBold, Color: white}),
	))
}

// ── Section: Typography ──────────────────────────────────────────────

func sectionTypography() *gale.Node {
	return section("2. Typography",
		"Font size, weight and color tokens",
		132,
		gale.Column(gale.Style{Gap: 6}, gale.Children(
			gale.Text("Heading 1 · Bold 24px", gale.TextStyle{Size: 24, Weight: gale.WeightBold, Color: white}),
			gale.Text("Heading 2 · SemiBold 18px", gale.TextStyle{Size: 18, Weight: gale.WeightSemiBold, Color: gale.Hex("#DFE6E9")}),
			gale.Text("Body · Regular 14px", gale.TextStyle{Size: 14, Weight: gale.WeightRegular, Color: dimText}),
			gale.Text("Caption · Light 12px", gale.TextStyle{Size: 12, Weight: gale.WeightLight, Color: slate}),
			gale.Row(gale.Style{Gap: 12, AlignItems: gale.AlignBaseline}, gale.Children(
				gale.Text("Colored:", gale.TextStyle{Size: 13, Color: dimText}),
				gale.Text("Accent", gale.TextStyle{Size: 13, Weight: gale.WeightMedium, Color: accent}),
				gale.Text("Rose", gale.TextStyle{Size: 13, Weight: gale.WeightMedium, Color: rose}),
				gale.Text("Mint", gale.TextStyle{Size: 13, Weight: gale.WeightMedium, Color: mint}),
				gale.Text("Amber", gale.TextStyle{Size: 13, Weight: gale.WeightMedium, Color: amber}),
			)),
		)),
	)
}

// ── Section: Components ──────────────────────────────────────────────

func sectionComponents(th gale.Theme) *gale.Node {
	return section("3. Components & Styling",
		"Buttons, borders and color primitives",
		84,
		gale.Row(gale.Style{Gap: 10, FlexWrap: gale.Wrap, AlignItems: gale.AlignCenter}, gale.Children(
			styledButton("Primary", accent, white),
			styledButton("Success", mint, darkBg),
			styledButton("Warning", amber, darkBg),
			styledButton("Danger", coral, white),
			outlineButton("Outlined", accentAlt),
			// Border showcase
			gale.Container(gale.Style{
				Width: gale.Px(60), Height: gale.Px(36),
				BorderRadius: 18, BorderWidth: 2, BorderColor: rose,
				JustifyContent: gale.JustifyCenter, AlignItems: gale.AlignCenter,
			}, gale.Children(
				gale.Text("Pill", gale.TextStyle{Size: 11, Color: rose}),
			)),
		)),
	)
}

func styledButton(label string, bg, fg gale.Color) *gale.Node {
	return gale.Button(label,
		gale.WithStyle(gale.Style{
			Padding: gale.Symmetric(8, 18), BackgroundColor: bg,
			BorderRadius: 8, JustifyContent: gale.JustifyCenter, AlignItems: gale.AlignCenter,
		}),
		gale.WithA11yRole(gale.RoleButton),
		gale.WithA11yLabel(label+" button"),
		gale.WithA11yHint("Demonstrates styled button"),
	)
}

func outlineButton(label string, border gale.Color) *gale.Node {
	return gale.Container(gale.Style{
		Padding:      gale.Symmetric(8, 18),
		BorderRadius: 8, BorderWidth: 2, BorderColor: border,
		JustifyContent: gale.JustifyCenter, AlignItems: gale.AlignCenter,
	}, gale.Children(
		gale.Text(label, gale.TextStyle{Size: 14, Weight: gale.WeightMedium, Color: border}),
	))
}

// ── Section: Reactive Signals ────────────────────────────────────────

func sectionReactive(clicks, clicksX2 int, animProg float32) *gale.Node {
	barWidth := 40 + animProg*200
	return section("4. Reactive Signals",
		"Click left pane to increment",
		132,
		gale.Column(gale.Style{Gap: 10}, gale.Children(
			gale.Row(gale.Style{Height: gale.Px(48), Gap: 12, AlignItems: gale.AlignCenter}, gale.Children(
				statBadge("Clicks", fmt.Sprintf("%d", clicks), accent),
				statBadge("Clicks x2", fmt.Sprintf("%d", clicksX2), accentAlt),
				statBadge("Anim", fmt.Sprintf("%.0f%%", animProg*100), rose),
			)),
			// Animated bar
			gale.Container(gale.Style{
				Width: gale.Percent(100), Height: gale.Px(6),
				BackgroundColor: sectionBg, BorderRadius: 4,
			}, gale.Children(
				gale.Container(gale.Style{
					Width: gale.Px(barWidth), Height: gale.Px(6),
					BackgroundColor: accent, BorderRadius: 4,
				}),
			)),
		)),
	)
}

func statBadge(label, value string, color gale.Color) *gale.Node {
	return gale.Column(gale.Style{
		Width: gale.Px(82), Height: gale.Px(48), Padding: gale.Symmetric(5, 10), BackgroundColor: sectionBg,
		BorderRadius: 10, AlignItems: gale.AlignCenter, Gap: 2,
		BorderWidth: 1, BorderColor: color,
	}, gale.Children(
		gale.Text(value, gale.TextStyle{Size: 20, Weight: gale.WeightBold, Color: color}),
		gale.Text(label, gale.TextStyle{Size: 9, Color: dimText}),
	))
}

// ── Section: Animation ───────────────────────────────────────────────

func sectionAnimation(prog, elapsed float32) *gale.Node {
	// Bouncing dots using sin wave
	offsets := [4]float32{}
	for i := range offsets {
		offsets[i] = float32(math.Sin(float64(elapsed*3)+float64(i)*0.8)) * 6
	}
	colors := [4]gale.Color{accent, rose, mint, amber}

	dots := make([]*gale.Node, 4)
	for i := 0; i < 4; i++ {
		yOff := 6 + offsets[i]
		dots[i] = gale.Container(gale.Style{
			Width: gale.Px(16), Height: gale.Px(16),
			BackgroundColor: colors[i], BorderRadius: 8,
			Margin: gale.Only(yOff, 0, 0, 0),
		})
	}

	return section("5. Animations & Easing",
		"Progress and elapsed time",
		126,
		gale.Column(gale.Style{Gap: 6}, gale.Children(
			gale.Row(gale.Style{Gap: 8, AlignItems: gale.AlignEnd, Height: gale.Px(32)}, gale.Children(dots[0], dots[1], dots[2], dots[3])),
			gale.Row(gale.Style{Gap: 18, Height: gale.Px(16)}, gale.Children(
				gale.Text(fmt.Sprintf("progress %.0f%%", prog*100), gale.TextStyle{Size: 12, Color: dimText}),
				gale.Text(fmt.Sprintf("elapsed %.1fs", elapsed), gale.TextStyle{Size: 12, Color: slate}),
			)),
		)),
	)
}

// ═════════════════════════════════════════════════════════════════════
// Window 2 — Control Panel
// ═════════════════════════════════════════════════════════════════════

func controlPanel(fw, fh float32, th gale.Theme, clicks, clicksX2 int) *gale.Node {
	isDark := th.Background == gale.ThemeDark.Background
	modeName := "Dark"
	if !isDark {
		modeName = "Light"
	}

	return gale.Column(
		gale.Style{
			Width: gale.Px(fw), Height: gale.Px(fh),
			BackgroundColor: th.Background, Padding: gale.All(0),
		},
		gale.Children(
			// Header
			gale.Row(gale.Style{
				Width: gale.Percent(100), Height: gale.Px(48),
				BackgroundColor: th.Primary, Padding: gale.Symmetric(0, 16),
				AlignItems: gale.AlignCenter,
			}, gale.Children(
				gale.Text("Control Panel", gale.TextStyle{Size: 16, Weight: gale.WeightBold, Color: white}),
			)),

			gale.Column(gale.Style{Padding: gale.All(16), Gap: 14, FlexGrow: 1}, gale.Children(
				// ── Theme ────────────────────────────────────────
				cpSection("Theme", []string{fmt.Sprintf("Mode: %s", modeName), "Click this pane to toggle"}, th),
				gale.Row(gale.Style{Gap: 8}, gale.Children(
					colorSwatch("BG", th.Background),
					colorSwatch("FG", th.Foreground),
					colorSwatch("Primary", th.Primary),
					colorSwatch("Accent", th.Accent),
				)),

				// ── State Persistence ────────────────────────────
				cpSection("State Persistence", []string{fmt.Sprintf("clicks=%d", clicks), fmt.Sprintf("derived=%d (clicks*2)", clicksX2)}, th),

				// ── Accessibility ────────────────────────────────
				cpSection("Accessibility",
					[]string{"Roles: button, text, heading", "Labels and hints on nodes"}, th),

				// ── Multi-Window ─────────────────────────────────
				cpSection("Multi-Window",
					[]string{"Single backend in this demo", "Window API supports more"}, th),

				gale.Spacer(),
				gale.Text("gale dev · hot-reload ready", gale.TextStyle{Size: 11, Color: slate}),
			)),
		),
	)
}

func cpSection(title string, lines []string, th gale.Theme) *gale.Node {
	children := []*gale.Node{
		gale.Text(title, gale.TextStyle{Size: 14, Weight: gale.WeightBold, Color: th.Foreground}),
	}
	for _, line := range lines {
		children = append(children, gale.Text(line, gale.TextStyle{Size: 12, Color: slate}))
	}
	return gale.Column(gale.Style{
		Height: gale.Px(62), Padding: gale.All(12), BackgroundColor: th.CardBackground,
		BorderRadius: 6, Gap: 2,
	}, gale.Children(children...))
}

func colorSwatch(label string, c gale.Color) *gale.Node {
	return gale.Column(gale.Style{AlignItems: gale.AlignCenter, Gap: 4}, gale.Children(
		gale.Container(gale.Style{
			Width: gale.Px(28), Height: gale.Px(28),
			BackgroundColor: c, BorderRadius: 6,
			BorderWidth: 1, BorderColor: dimText,
		}),
		gale.Text(label, gale.TextStyle{Size: 9, Color: dimText}),
	))
}

// ═════════════════════════════════════════════════════════════════════
// Helpers
// ═════════════════════════════════════════════════════════════════════

func section(title, subtitle string, height float32, content *gale.Node) *gale.Node {
	return gale.Column(gale.Style{
		Height: gale.Px(height), Padding: gale.All(14), BackgroundColor: cardBg,
		BorderRadius: 6, Gap: 7,
	}, gale.Children(
		gale.Text(title, gale.TextStyle{Size: 15, Weight: gale.WeightBold, Color: white}),
		gale.Text(subtitle, gale.TextStyle{Size: 11, Color: slate}),
		content,
	))
}

func initGPU(win window.Window) *wgpu.Backend {
	h, err := win.(interface {
		NativeHandles() (glfwBackend.NativeHandles, error)
	}).NativeHandles()
	must(err)

	w, ht := win.Size()
	gpu, err := wgpu.New(wgpu.SurfaceDescriptor{
		Win32HWND: h.Win32HWND, Win32HINSTANCE: h.Win32HINSTANCE,
		X11Window: h.X11Window, X11Display: h.X11Display,
		CocoaWindow:    h.CocoaWindow,
		WaylandSurface: h.WaylandSurface, WaylandDisplay: h.WaylandDisplay,
	}, uint32(w), uint32(ht))
	must(err)
	return gpu
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}
